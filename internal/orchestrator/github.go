package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"smith/internal/session"
)

const (
	repositoryAPI = "repos/" + repo
	originURL     = "https://github.com/" + repo + ".git"
)

// api uses the host's gh login. Never copy CLI stderr, headers or raw
// responses to the run report or an agent prompt.
func (r *run) api(ctx context.Context, method, path string, body, into any) error {
	// Recheck after CI waits and before each public GitHub write.
	if method != "GET" {
		if err := r.target(ctx); err != nil {
			return err
		}
	}
	args := []string{"api", "--hostname", "github.com", "--method", method, path}
	var input string
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		input = string(data)
		args = append(args, "--input", "-")
	}
	if err := r.Record("intent", method+" "+path); err != nil {
		return err
	}
	data, err := r.Host.GitHub(ctx, input, args...)
	if err != nil {
		return fmt.Errorf("GitHub %s %s failed, check gh login and permissions: %w", method, path, err)
	}
	if into != nil && json.Unmarshal(data, into) != nil {
		return fmt.Errorf("invalid GitHub response for %s", path)
	}
	return nil
}

func (r *run) target(ctx context.Context) error {
	if r.Branch != "main" {
		return fmt.Errorf("delivery requires a current main checkout")
	}
	for _, push := range []bool{false, true} {
		url, err := r.Sandbox.Origin(ctx, push)
		if err != nil || url != originURL {
			return fmt.Errorf("expected a single origin at %s", originURL)
		}
	}
	var metadata struct {
		Name       string `json:"full_name"`
		Visibility string
		Fork       *bool
	}
	if err := r.api(ctx, "GET", repositoryAPI, nil, &metadata); err != nil {
		return err
	}
	if metadata.Name != repo || metadata.Visibility != "public" || metadata.Fork == nil || *metadata.Fork {
		return fmt.Errorf("expected public, non-fork repository %s", repo)
	}
	var ref struct{ Object struct{ SHA string } }
	if err := r.api(ctx, "GET", repositoryAPI+"/git/ref/heads/main", nil, &ref); err != nil {
		return err
	}
	if ref.Object.SHA != r.BaseCommit {
		return fmt.Errorf("main moved since intake")
	}
	return nil
}

type pull struct {
	Number     int
	NodeID     string `json:"node_id"`
	State      string
	Draft      bool
	Head, Base struct {
		Ref, SHA string
		Repo     struct {
			Name string `json:"full_name"`
		}
	}
}

func (r *run) endpoint() string {
	d := r.Delivery
	return fmt.Sprintf("%s/pulls/%d", repositoryAPI, d.Number)
}

func (r *run) draft(ctx context.Context, sha string) (string, error) {
	d := r.Delivery
	var p pull
	if d.Number == 0 {
		description := "Draft pending Verify and review of the evidence for the proposed revision."
		if gap := r.gapNotice(sha); gap != "" {
			description = gap
		}
		body := map[string]any{
			"title": "Smith story " + r.ID,
			"base":  "main",
			"head":  d.Branch,
			"draft": true,
			"body":  description,
		}
		if err := r.api(ctx, "POST", repositoryAPI+"/pulls", body, &p); err != nil {
			return "", err
		}
		d.Number = p.Number
	} else if err := r.api(ctx, "GET", r.endpoint(), nil, &p); err != nil {
		return "", err
	}
	if p.Number <= 0 || p.Number != d.Number || p.NodeID == "" || p.State != "open" || !p.Draft ||
		p.Head.Ref != d.Branch || p.Head.SHA != sha || p.Head.Repo.Name != repo ||
		p.Base.Ref != "main" || p.Base.SHA != r.BaseCommit || p.Base.Repo.Name != repo {
		return "", fmt.Errorf("draft, head or base changed, inspect the pull request")
	}
	return p.NodeID, nil
}

func (r *run) missingCriteria() []string {
	var gaps []string
	for _, row := range r.Coverage {
		if row.Outcome == "missing" {
			gaps = append(gaps, row.CriterionID)
		}
	}
	return gaps
}

func (r *run) gapNotice(sha string) string {
	gaps := r.missingCriteria()
	if len(gaps) == 0 {
		return ""
	}
	return fmt.Sprintf("Blocked draft for `%s`. Missing evidence for %s.", sha, strings.Join(gaps, ", "))
}

func (r *run) receipt() string {
	var b strings.Builder
	checks := "`make verify`"
	if len(r.verifyCommands) == 2 {
		checks = "`make test` and " + checks
	}
	fmt.Fprintf(&b, "## Smith %s\n\nBase `%s`. Local %s passed. %d clarification(s) recorded privately.\n\n", r.ID, r.BaseCommit, checks, len(r.Clarifications))
	var sha string
	if cycles := r.Delivery.Cycles; len(cycles) != 0 {
		sha = cycles[len(cycles)-1].Commit
		fmt.Fprintf(&b, "Proposed revision `%s`.\n\n", sha)
	}
	if gap := r.gapNotice(sha); gap != "" {
		fmt.Fprintf(&b, "%s\n\n", gap)
	} else {
		b.WriteString("Independent review approved.\n\n")
	}
	b.WriteString("| Criterion | Result | Checks | Evidence |\n| --- | --- | --- | --- |\n")
	for _, row := range r.Coverage {
		summary := row.PublicSummary
		for _, e := range r.Evidence {
			if e.CriterionID == row.CriterionID && e.Kind == "file" && e.Outcome == "verified" {
				summary = fmt.Sprintf("Literal matches increased from %d to %d", e.Before, e.After)
			}
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", row.CriterionID, row.Outcome, strings.Join(row.CheckIDs, ", "), summary)
	}
	for i, c := range r.Delivery.Cycles {
		fmt.Fprintf(&b, "\nCycle %d for `%s` · %s", i+1, c.Commit, c.Result)
		if c.RunID > 0 {
			fmt.Fprintf(&b, " · [Verify attempt %d](https://github.com/%s/actions/runs/%d/attempts/%d)", c.Attempt, repo, c.RunID, c.Attempt)
		}
		b.WriteString("\n")
	}
	b.WriteString("\nReview scope and behavior beyond these assertions before merging. Story text and diagnostics remain local.\n")
	return b.String()
}

func (r *run) postEvidence(ctx context.Context, body string) error {
	comments := fmt.Sprintf("%s/issues/%d/comments", repositoryAPI, r.Delivery.Number)
	var comment struct{ ID int64 }
	if err := r.api(ctx, "POST", comments, map[string]string{"body": body}, &comment); err != nil {
		return err
	}
	if comment.ID <= 0 {
		return fmt.Errorf("cannot confirm evidence comment, inspect the draft")
	}
	return nil
}

func (r *run) ready(ctx context.Context, c session.Cycle) error {
	d := r.Delivery
	if d == nil || len(d.Cycles) == 0 || c != d.Cycles[len(d.Cycles)-1] || c.Result != "success" {
		return fmt.Errorf("missing successful CI for the proposed revision")
	}
	if err := r.verifyPublication(ctx, c.Commit); err != nil {
		return err
	}
	if _, err := r.draft(ctx, c.Commit); err != nil {
		return err
	}
	// The PR description belongs to its editors, including during CI.
	if r.Unattended {
		r.LastStage = "posting_evidence"
		if err := r.Save(); err != nil {
			return err
		}
	}
	if err := r.postEvidence(ctx, r.receipt()); err != nil {
		return err
	}
	if r.Unattended {
		if err := r.target(ctx); err != nil {
			return err
		}
	}
	if status, err := r.status(ctx, &c); err != nil || status != "success" {
		return fmt.Errorf("cannot reconfirm successful CI")
	}
	node, err := r.draft(ctx, c.Commit)
	if err != nil {
		return err
	}
	if err := r.verifyPublication(ctx, c.Commit); err != nil {
		return err
	}
	if gap := r.gapNotice(c.Commit); gap != "" {
		r.review(gap)
		r.NextAction = "Review the draft and provide the missing proof before requesting readiness."
		return nil
	}
	if r.Unattended {
		r.Outcome, r.Reason = "completed", "verified draft awaiting human review"
		return nil
	}
	const query = "mutation($id:ID!){markPullRequestReadyForReview(input:{pullRequestId:$id}){pullRequest{id isDraft headRefOid baseRefOid}}}"
	var result struct {
		Data struct {
			MarkPullRequestReadyForReview struct {
				PullRequest struct {
					ID, HeadRefOID, BaseRefOID string
					IsDraft                    *bool
				}
			}
		}
	}
	if err := r.api(ctx, "POST", "graphql", map[string]any{"query": query, "variables": map[string]string{"id": node}}, &result); err != nil {
		return err
	}
	p := result.Data.MarkPullRequestReadyForReview.PullRequest
	if p.ID != node || p.IsDraft == nil || *p.IsDraft || p.HeadRefOID != c.Commit || p.BaseRefOID != r.BaseCommit {
		return fmt.Errorf("readiness uncertain, inspect pull request")
	}
	r.Outcome, r.Reason = "completed", "verified and ready for human review"
	return nil
}
