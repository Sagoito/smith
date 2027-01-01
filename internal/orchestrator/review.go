package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"smith/agents"
	"smith/internal/sandbox"
	"smith/internal/session"
)

type reviewInput struct {
	Story       string
	Fingerprint string
	Paths       []string
	Checks      []session.Check
	Evidence    []session.Evidence
	Regression  *session.Regression
	Blocker     string
}

func (r *run) currentReview(attempt int, hash string) bool {
	p := r.Progress
	return p.Reviewer != nil && p.ReviewHash == hash && p.ReviewAttempt == attempt
}

// independentReview maps observations to criteria and can veto a candidate.
func (r *run) independentReview(ctx context.Context, attempt int, hash string) error {
	if (r.Unattended || slices.Contains(r.ChangedPaths, sandbox.ConfigFile)) && r.blockPolicy(hash) {
		return nil
	}
	input := reviewInput{Story: r.resolvedStory(), Fingerprint: hash, Paths: r.ChangedPaths, Evidence: r.Evidence, Regression: r.Regression}
	for _, check := range r.Checks {
		if check.Attempt == attempt {
			input.Checks = append(input.Checks, check)
		}
	}
	if r.Progress.Reviewer != nil {
		if !r.currentReview(attempt, hash) {
			return fmt.Errorf("stale independent review, inspect the retained candidate")
		}
		input.Blocker = r.Progress.Blocker
	} else if r.Outcome == "needs_review" {
		input.Blocker = r.Reason
	}
	if input.Blocker == "" && (len(input.Checks) == 0 || len(input.Evidence) == 0) {
		return fmt.Errorf("missing candidate checks or evidence")
	}
	if input.Blocker == "" || !slices.ContainsFunc(r.ChangedPaths, policyFile) {
		if err := r.requireChecks(attempt, hash); err != nil {
			return err
		}
	}
	for _, c := range input.Checks {
		if c.Fingerprint != hash {
			return fmt.Errorf("review check does not match candidate")
		}
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return err
	}
	// call persists the in-flight attempt. Never expose a premature success.
	r.Outcome, r.Reason, r.NextAction = "running", "", ""
	prompt := agents.Review(string(payload))
	if r.Unattended {
		prompt, err = agents.ReviewFromBase(string(payload), func(path string) ([]byte, error) { return r.Sandbox.Blob(ctx, r.BaseCommit+":"+path) })
		if err != nil {
			return err
		}
	}
	if r.Progress.Reviewer == nil {
		r.Progress.ReviewAttempt = attempt
		r.Progress.ReviewHash, r.Progress.Blocker = hash, input.Blocker
		if _, err := r.call(ctx, "review", r.Models.Review, "read-only", prompt); err != nil {
			return err
		}
	}
	res := r.Progress.Reviewer
	_, after, err := r.Sandbox.Diff(ctx)
	if err != nil {
		return err
	}
	head, err := r.Sandbox.Resolve(ctx, "HEAD")
	if err != nil {
		return err
	}
	if head != r.BaseCommit || hash != after || !r.Sandbox.Intact() {
		return fmt.Errorf("candidate or verification inputs changed during review")
	}
	r.Review = &session.Review{Decision: res.Decision, Reason: bounded(res.Reason), Fingerprint: hash}
	if r.blockPolicy(hash) {
		return nil
	}
	if err := r.reviewedCoverage(attempt, hash); err != nil {
		r.review("invalid independent review evidence: " + err.Error())
		return nil
	}
	if r.Regression != nil && (r.Delivery == nil || r.Regression.Verdict != "confirmed") {
		if input.Blocker == "" {
			input.Blocker = "test change requires human review"
		}
		r.review(input.Blocker + ". Regression evidence: " + r.Regression.Verdict)
		return nil
	}
	switch {
	case input.Blocker != "":
		r.review(input.Blocker)
	case res.Decision != "approve":
		r.review("independent review: " + res.Decision)
	default:
		for _, row := range r.Coverage {
			if row.Outcome != "supported" {
				r.review(row.CriterionID + ": " + row.Outcome + " evidence")
				return nil
			}
		}
		r.Outcome = "completed"
		r.Reason = "all criteria verified and independently reviewed"
	}
	return nil
}

func (r *run) reviewedCoverage(attempt int, hash string) error {
	story, err := parse(r.Story)
	if err != nil {
		return err
	}
	res := r.Progress.Reviewer
	rows, err := r.coverage(story.Criteria, attempt, hash, res.Claims)
	if rows != nil {
		r.Coverage = rows
	}
	if err != nil {
		return err
	}
	return r.reviewRegression(attempt, hash, res.Tests)
}

func (r *run) blockPolicy(hash string) bool {
	for _, file := range r.ChangedPaths {
		if policyFile(file) {
			const decision = "REQUIRES_HUMAN_REVIEW"
			r.review(decision + " — verification or policy change: " + file)
			if r.Unattended {
				r.Review = &session.Review{Decision: decision, Reason: r.Reason, Fingerprint: hash}
			}
			return true
		}
	}
	return false
}
