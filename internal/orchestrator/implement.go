package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"smith/agents"
)

func (r *run) implement(ctx context.Context, s Story, raw, probe string) error {
	candidate, err := r.Sandbox.Provision(ctx, r.Dir(), r.BaseCommit)
	r.Candidate = candidate
	if err != nil {
		return err
	}
	if err := r.clean(ctx); err != nil {
		return err
	}
	if probe != "" {
		r.probeName = probe
		scratch, err := r.Sandbox.Scratch()
		if err != nil {
			return err
		}
		r.LastStage = "verification"
		if err := r.probe(ctx, scratch, 0, r.BaseCommit); err != nil {
			return err
		}
		if err := r.clean(ctx); err != nil {
			return err
		}
	}
	checks := make([]assertion, len(s.Criteria))
	for i, c := range s.Criteria {
		a := bind(c)
		// Compare every correction against the original story baseline.
		if a.kind == "file" {
			data, err := r.Sandbox.ReadFile(a.path)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("read baseline %s: %w", a.path, err)
			}
			a.before = strings.Count(string(data), a.want)
		}
		checks[i] = a
	}
	var diagnostic string
	for n := 1; n <= 4; n++ {
		r.Outcome, r.Reason = "running", ""
		r.Review = nil
		r.Evidence = nil
		res, err := r.call(ctx, "implementation", r.Models.Implement, "workspace-write", agents.Implement(raw, diagnostic))
		if err != nil {
			return err
		}
		if res.Decision == "clarify" && strings.TrimSpace(res.Question) != "" {
			paths, _, err := r.Sandbox.Diff(ctx)
			if err != nil {
				return err
			}
			r.ChangedPaths = paths
			r.review("implementation needs a decision: " + bounded(res.Question))
			r.NextAction = "Inspect the retained work and start a new run with the decision."
			return nil
		}
		if res.Decision != "actionable" {
			return fmt.Errorf("implementation stopped: %s", res.Reason)
		}
		r.Summary = bounded(res.Summary)
		r.Verification = bounded(res.Verification)
		err = r.verify(ctx, s, checks, n)
		if err == nil && r.Outcome == "completed" && r.Delivery != nil {
			diagnostic, err = r.deliver(ctx, n < 4)
			if err != nil || diagnostic == "" {
				return err
			}
			continue
		}
		if _, ok := err.(defect); !ok || n == 4 {
			return err
		}
		diagnostic = bounded(err.Error())
	}
	return fmt.Errorf("exhausted corrections")
}
