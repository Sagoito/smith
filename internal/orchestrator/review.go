package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"

	"smith/agents"
	"smith/internal/session"
)

type reviewInput struct {
	Story    string
	Paths    []string
	Checks   []session.Check
	Evidence []session.Evidence
	Blocker  string
}

// independentReview can veto a candidate. Only deterministic verification
// can establish evidence for the criteria.
func (r *run) independentReview(ctx context.Context, attempt int, hash string) error {
	input := reviewInput{Story: r.resolvedStory(), Paths: r.ChangedPaths, Evidence: r.Evidence}
	for _, check := range r.Checks {
		if check.Attempt == attempt {
			input.Checks = append(input.Checks, check)
		}
	}
	if r.Outcome == "needs_review" {
		input.Blocker = r.Reason
	} else if len(input.Checks) == 0 || len(input.Evidence) == 0 {
		return fmt.Errorf("missing candidate checks or evidence")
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
	res, err := r.call(ctx, "review", r.Models.Review, "read-only", agents.Review(string(payload)))
	if err != nil {
		return err
	}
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
	switch {
	case input.Blocker != "":
		r.review(input.Blocker)
	case res.Decision != "approve":
		r.review("independent review: " + res.Decision)
	default:
		r.Outcome = "completed"
		r.Reason = "all criteria verified and independently reviewed"
	}
	return nil
}
