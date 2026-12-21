package run

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"smith/internal/process"
)

const (
	repositoryAPI = "repos/" + repo
	originURL     = "https://github.com/" + repo + ".git"
)

// api uses the host's gh login. Never copy CLI stderr, headers or raw
// responses to the run report or an agent prompt.
func api(ctx context.Context, method, path string, body, into any) error {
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
	data, err := process.Exec(ctx, input, "gh", args...)
	if err != nil {
		return fmt.Errorf("GitHub %s %s failed, check gh login and permissions: %w", method, path, err)
	}
	if into != nil && json.Unmarshal(data, into) != nil {
		return fmt.Errorf("invalid GitHub response for %s", path)
	}
	return nil
}

func (r *Report) target(ctx context.Context) error {
	if r.Branch != "main" {
		return fmt.Errorf("delivery requires a current main checkout")
	}
	for _, args := range [][]string{{"remote", "get-url", "--all", "origin"}, {"remote", "get-url", "--push", "--all", "origin"}} {
		url, err := git(ctx, args...)
		if err != nil || url != originURL {
			return fmt.Errorf("expected a single origin at %s", originURL)
		}
	}
	var metadata struct {
		Name    string `json:"full_name"`
		Private bool
	}
	if err := api(ctx, "GET", repositoryAPI, nil, &metadata); err != nil {
		return err
	}
	if metadata.Name != repo || !metadata.Private {
		return fmt.Errorf("expected private repository %s", repo)
	}
	var ref struct{ Object struct{ SHA string } }
	if err := api(ctx, "GET", repositoryAPI+"/git/ref/heads/main", nil, &ref); err != nil {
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

func (d *Delivery) endpoint() string { return fmt.Sprintf("%s/pulls/%d", repositoryAPI, d.Number) }

func (r *Report) draft(ctx context.Context, sha string) (string, error) {
	d := r.Delivery
	var p pull
	if d.Number == 0 {
		body := map[string]any{"title": "Smith story " + r.ID, "base": "main", "head": d.Branch, "draft": true, "body": r.receipt()}
		if err := api(ctx, "POST", repositoryAPI+"/pulls", body, &p); err != nil {
			return "", err
		}
		d.Number = p.Number
	} else if err := api(ctx, "GET", d.endpoint(), nil, &p); err != nil {
		return "", err
	}
	if p.Number <= 0 || p.Number != d.Number || p.NodeID == "" || p.State != "open" || !p.Draft ||
		p.Head.Ref != d.Branch || p.Head.SHA != sha || p.Head.Repo.Name != repo ||
		p.Base.Ref != "main" || p.Base.SHA != r.BaseCommit || p.Base.Repo.Name != repo {
		return "", fmt.Errorf("draft, head or base changed, inspect the pull request")
	}
	return p.NodeID, nil
}

func (r *Report) receipt() string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Smith %s\n\nBase `%s`. Local `make verify` passed and independent review approved. %d clarification(s) recorded privately.\n\n", r.ID, r.BaseCommit, len(r.Clarifications))
	for _, e := range r.Evidence {
		var action string
		kind := bind(e.Criterion).kind
		switch kind {
		case "file":
			action = fmt.Sprintf("Literal matches in `%s` increased from %d to %d", e.Reference, e.Before, e.After)
		case "usage", "count":
			flag := "--help"
			if strings.HasSuffix(e.CheckID, "--h") {
				flag = "-h"
			}
			action = fmt.Sprintf("`smith %s` exited 0 and printed usage", flag)
			if kind == "count" {
				action = fmt.Sprintf("`smith %s` exited 0 and printed the requested example once", flag)
			}
		}
		fmt.Fprintf(&b, "- %s verified (`%s`). %s.\n", e.CriterionID, e.CheckID, action)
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

func (r *Report) ready(ctx context.Context, c Cycle) error {
	d := r.Delivery
	if _, err := r.draft(ctx, c.Commit); err != nil {
		return err
	}
	if err := api(ctx, "PATCH", d.endpoint(), map[string]string{"body": r.receipt()}, nil); err != nil {
		return err
	}
	if err := r.target(ctx); err != nil {
		return err
	}
	if status, err := d.status(ctx, &c); err != nil || status != "success" {
		return fmt.Errorf("cannot reconfirm successful CI")
	}
	node, err := r.draft(ctx, c.Commit)
	if err != nil {
		return err
	}
	const query = "mutation($id:ID!){markPullRequestReadyForReview(input:{pullRequestId:$id}){pullRequest{id isDraft headRefOid baseRefOid}}}"
	var result struct {
		Data struct {
			MarkPullRequestReadyForReview struct {
				PullRequest struct {
					ID, HeadRefOid, BaseRefOid string
					IsDraft                    *bool
				}
			}
		}
	}
	if err := api(ctx, "POST", "graphql", map[string]any{"query": query, "variables": map[string]string{"id": node}}, &result); err != nil {
		return err
	}
	p := result.Data.MarkPullRequestReadyForReview.PullRequest
	if p.ID != node || p.IsDraft == nil || *p.IsDraft || p.HeadRefOid != c.Commit || p.BaseRefOid != r.BaseCommit {
		return fmt.Errorf("readiness uncertain, inspect pull request")
	}
	r.Outcome, r.Reason = "completed", "verified and ready for human review"
	return nil
}
