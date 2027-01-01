package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"smith/agents"
	"smith/internal/runtime"
	"smith/internal/session"
)

func (r *run) implement(ctx context.Context, s Story, probe string) error {
	plan, err := json.Marshal(r.Progress.Assessment.Plan)
	if err != nil {
		return err
	}
	if err := r.Record("intent", "provision"); err != nil {
		return err
	}
	candidate, err := r.Sandbox.Provision(ctx, r.Dir(), r.BaseCommit, r.Progress.Pause != nil)
	if err != nil {
		return err
	}
	r.Candidate = candidate
	r.provisioned = true
	p := &r.Progress
	r.probeName = probe
	if p.Iteration == 0 {
		if err := r.clean(ctx); err != nil {
			return err
		}
		if probe != "" {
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
		p.Before = make([]int, len(s.Criteria))
		for i, c := range s.Criteria {
			a := bind(c)
			// Compare every correction against the original story baseline.
			if a.kind == "file" {
				data, err := r.Sandbox.ReadFile(a.path)
				if err != nil && !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("read baseline %s: %w", a.path, err)
				}
				p.Before[i] = strings.Count(string(data), a.want)
			}
		}
		p.Iteration = 1
	} else {
		hash, err := r.inspectPartial(ctx)
		if err != nil || r.Outcome == "needs_review" {
			return err
		}
		if len(p.Before) != len(s.Criteria) {
			return fmt.Errorf("invalid assertion checkpoint")
		}
		if p.Iteration < 1 || p.Iteration > session.MaxImplementations {
			return fmt.Errorf("invalid implementation attempt, inspect the saved correction budget")
		}
		if r.LastStage == "review" && p.Reviewer != nil && (!r.currentReview(p.Iteration, hash) || !r.Sandbox.Intact()) {
			return fmt.Errorf("stale independent review, inspect the retained candidate")
		}
		if r.LastStage == "delivery" && r.Delivery != nil && len(r.Delivery.Cycles) > 0 {
			if r.Review == nil || r.Review.Fingerprint != hash {
				return fmt.Errorf("retained candidate changed during delivery")
			}
			c := r.Delivery.Cycles[len(r.Delivery.Cycles)-1]
			if err := r.verifyPublication(ctx, c.Commit); err != nil {
				return err
			}
			if _, err := r.draft(ctx, c.Commit); err != nil {
				return err
			}
			p.Diagnostic, err = r.cycle(ctx, c, "", p.Iteration < session.MaxImplementations)
			if err != nil || p.Diagnostic == "" {
				return err
			}
			p.Iteration++
			p.Implementation = nil
		}
		if p.Pause != nil {
			if err := r.continueImplementation(ctx, hash); err != nil {
				return err
			}
		} else if r.LastStage == "implementation" && p.Implementation == nil {
			// A crash cannot grant a new implementation attempt.
			p.Iteration++
			p.Diagnostic = "Interrupted implementation. Inspect the retained edits and finish the original task."
		}
	}
	checks := make([]assertion, len(s.Criteria))
	for i, c := range s.Criteria {
		checks[i] = bind(c)
		checks[i].before = p.Before[i]
	}
	for ; p.Iteration <= session.MaxImplementations; p.Iteration++ {
		n := p.Iteration
		r.Outcome, r.Reason = "running", ""
		r.Review = nil
		resumeReview := r.LastStage == "review" && p.Implementation != nil && p.Reviewer != nil
		if !resumeReview {
			r.Evidence = nil
			r.Coverage = nil
			r.Regression = nil
			p.Reviewer = nil
			p.ReviewHash, p.Blocker, p.ReviewAttempt = "", "", 0
		}
		var res runtime.Result
		if p.Implementation != nil {
			res = *p.Implementation
			// Recheck the retained diff, discarding partial evidence for this iteration.
			for !resumeReview && len(r.Checks) > 0 && r.Checks[len(r.Checks)-1].Attempt == n {
				r.Checks = r.Checks[:len(r.Checks)-1]
			}
		} else {
			res, err = r.call(ctx, "implementation", r.Models.Implement, "workspace-write", agents.Implement(r.resolvedStory(), string(plan), p.Diagnostic))
		}
		if err != nil {
			return err
		}
		if res.Decision == "clarify" && strings.TrimSpace(res.Question) != "" {
			return r.implementationQuestion(ctx, res)
		}
		if res.Decision != "actionable" {
			return fmt.Errorf("implementation stopped: %s", res.Reason)
		}
		r.Summary = bounded(res.Summary)
		r.Verification = bounded(res.Verification)
		if resumeReview {
			err = r.independentReview(ctx, n, p.ReviewHash)
		} else {
			err = r.verify(ctx, s, checks, n)
		}
		if err == nil && r.Review != nil {
			if logErr := r.Record("review", r.Review); logErr != nil {
				return logErr
			}
		}
		if err == nil && r.Delivery != nil && r.Review != nil && (r.Outcome == "completed" || r.Outcome == "needs_review") {
			complete, decisionErr := r.publication(n, r.Review.Fingerprint)
			if decisionErr != nil {
				if r.Outcome != "needs_review" {
					r.review(decisionErr.Error())
				}
				r.NextAction = "Inspect the retained candidate and private evidence before a new delivery."
				return nil
			}
			p.Diagnostic, err = r.deliver(ctx, n < session.MaxImplementations && complete)
			if err != nil || p.Diagnostic == "" {
				return err
			}
			p.Implementation = nil
			continue
		}
		if _, ok := err.(defect); !ok {
			return err
		}
		if n == session.MaxImplementations {
			r.NextAction = "Inspect the last failed check and retained edits before starting a new run."
			return fmt.Errorf("three corrections exhausted: %w", err)
		}
		p.Implementation = nil
		p.Diagnostic = bounded(redact(err.Error()))
		if err := r.Record("correction", p.Diagnostic); err != nil {
			return err
		}
	}
	return fmt.Errorf("exhausted corrections")
}

// inspectPartial records the diff and sets needs_review for policy changes.
// Callers must check the outcome before continuing with the fingerprint.
func (r *run) inspectPartial(ctx context.Context) (string, error) {
	paths, hash, err := r.Sandbox.Diff(ctx)
	if err != nil {
		return "", err
	}
	r.ChangedPaths = paths
	r.blockPolicy(hash)
	return hash, nil
}

func (r *run) implementationQuestion(ctx context.Context, res runtime.Result) error {
	hash, err := r.inspectPartial(ctx)
	if err != nil || r.Outcome == "needs_review" {
		return err
	}
	if r.Unattended || r.Progress.Iteration == session.MaxImplementations {
		r.review("implementation needs a decision: " + bounded(res.Question))
		r.NextAction = "Inspect the retained work and start a new run with the decision."
		return nil
	}
	head, err := r.Sandbox.Resolve(ctx, "HEAD")
	if err != nil || head != r.BaseCommit {
		return fmt.Errorf("candidate base changed, inspect the worktree")
	}
	inputs, err := r.Sandbox.PauseInputs(ctx)
	if err != nil {
		return err
	}
	if err := r.pause(res.Question, res.Reason); err != nil {
		return err
	}
	if r.Outcome == "needs_clarification" {
		r.Progress.Pause = &session.ImplementationPause{Fingerprint: hash, Inputs: inputs}
	}
	return nil
}

func (r *run) continueImplementation(ctx context.Context, hash string) error {
	p := &r.Progress
	if hash != p.Pause.Fingerprint {
		return fmt.Errorf("retained candidate changed, inspect the worktree")
	}
	inputs, err := r.Sandbox.PauseInputs(ctx)
	if err != nil {
		return err
	}
	if inputs != p.Pause.Inputs {
		return fmt.Errorf("candidate index or trusted inputs changed, inspect the run")
	}
	r.accept(r.answer)
	p.Pause, p.Implementation = nil, nil
	p.Iteration++
	return nil
}
