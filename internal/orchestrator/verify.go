package orchestrator

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"smith/internal/session"
)

func (r *run) check(ctx context.Context, scratch string, n int, hash, label, name string, args ...string) (session.Check, error) {
	c := session.Check{ID: fmt.Sprintf("%d-%s", n, label), Attempt: n, Command: strings.Join(append([]string{name}, args...), " "), Fingerprint: hash}
	if err := r.Record("intent", c); err != nil {
		return c, err
	}
	result, err := r.Sandbox.Execute(ctx, scratch, name, args...)
	if err != nil {
		c.Exit = -1
		c.Diagnostic = bounded(err.Error())
		if logErr := r.Record("output", c); logErr != nil {
			return c, logErr
		}
		return c, err
	}
	c.Exit = result.Exit
	out := result.Stdout
	// Probe mismatches reserve stdout for the failure observation.
	if label != "probe" || c.Exit != probeMismatch {
		out = append(out, result.Stderr...)
	}
	c.Diagnostic = bounded(string(out))
	r.Checks = append(r.Checks, c)
	return c, r.Record("output", c)
}

func bounded(s string) string {
	if len(s) > 2048 {
		return "…" + s[len(s)-2048:]
	}
	return s
}

func (r *run) review(reason string) {
	r.Outcome = "needs_review"
	r.Reason = reason
	r.NextAction = "Inspect the reported blocker and the evidence in the saved report."
}

func (r *run) verify(ctx context.Context, s Story, checks []assertion, n int) error {
	r.LastStage = "verification"
	r.Evidence = nil
	paths, hash, err := r.Sandbox.Diff(ctx)
	if err != nil {
		return err
	}
	r.ChangedPaths = paths
	if r.Dir() != "" {
		if err := r.Save(); err != nil {
			return err
		}
	}
	if err := r.checkCandidate(ctx, s, checks, n, hash); err != nil {
		return err
	}
	return r.independentReview(ctx, n, hash)
}

func (r *run) checkCandidate(ctx context.Context, s Story, checks []assertion, n int, hash string) error {
	paths := r.ChangedPaths
	head, err := r.Sandbox.Resolve(ctx, "HEAD")
	if err != nil {
		return err
	}
	if head != r.BaseCommit {
		return fmt.Errorf("HEAD changed during run")
	}
	var changedTests []string
	for _, p := range paths {
		if policyFile(p) {
			for i, c := range s.Criteria {
				r.Evidence = append(r.Evidence, session.Evidence{CriterionID: fmt.Sprintf("AC%d", i+1), Criterion: c, Outcome: "needs_review", Observed: "verification change requires human review"})
			}
			r.review("verification or policy change: " + p)
			return nil
		}
		if protected(p) {
			changedTests = append(changedTests, p)
		}
	}
	if !r.Sandbox.Intact() {
		r.review("verification tools changed")
		return nil
	}
	if len(paths) == 0 {
		return fmt.Errorf("no changes to verify")
	}
	scratch, err := r.Sandbox.Scratch()
	if err != nil {
		return err
	}
	if err := r.probe(ctx, scratch, n, hash); err != nil {
		return err
	}
	args, err := r.Sandbox.VerifyArgs(ctx, hash)
	if err != nil {
		return err
	}
	gate, err := r.check(ctx, scratch, n, hash, "verify", "make", args...)
	if err != nil {
		return err
	}
	if gate.Exit != 0 {
		return checkFailure("make verify", gate.Diagnostic)
	}
	type flagCheck struct {
		flag string
		session.Check
	}
	var flags []flagCheck
	relevant := false
	observations := r.probeObservations(n, hash)
	counts := make(map[string]int)
	for _, criterion := range s.Criteria {
		counts[criterion]++
	}
	for i, a := range checks {
		e := session.Evidence{Kind: a.kind, CriterionID: fmt.Sprintf("AC%d", i+1), Criterion: s.Criteria[i], Expected: a.want, Outcome: "verified"}
		switch a.kind {
		case "file":
			e.Reference = a.path
			e.CheckID = fmt.Sprintf("%d-file-%d", n, i)

			changed := slices.Contains(paths, a.path)
			relevant = relevant || changed
			data, err := r.Sandbox.ReadFile(a.path)
			e.Before, e.After = a.before, strings.Count(string(data), a.want)
			if err != nil || !a.matches(string(data)) {
				e.Outcome = "failed"
				e.Observed = "literal missing"
			} else if e.After <= e.Before {
				e.Outcome = "needs_review"
				e.Observed = "literal already present before the run, no additional occurrence"
			} else if !changed {
				e.Outcome = "needs_review"
				e.Observed = "file is outside the Git change set"
			} else {
				e.Observed = "found " + a.want
				e.PublicSummary = fmt.Sprintf("Literal matches in `%s` increased from %d to %d", a.path, e.Before, e.After)
			}
			c := session.Check{ID: e.CheckID, Command: "read " + a.path, Attempt: n, Fingerprint: hash, Diagnostic: e.Observed}
			if e.Outcome == "failed" {
				c.Exit = 1
			}
			r.Checks = append(r.Checks, c)
		case "count", "usage":
			for _, p := range paths {
				if strings.HasSuffix(p, ".go") {
					relevant = true
				}
			}
			if flags == nil {
				bin := path.Join(scratch, "candidate")
				build, err := r.check(ctx, scratch, n, hash, "build", "go", "build", "-o", bin, ".")
				if err != nil {
					return err
				}
				if build.Exit != 0 {
					return checkFailure("build", build.Diagnostic)
				}
				for _, flag := range []string{"-h", "--help"} {
					c, err := r.check(ctx, scratch, n, hash, flag, bin, flag)
					if err != nil {
						return err
					}
					flags = append(flags, flagCheck{flag, c})
				}
			}
			for _, c := range flags {
				obs := e
				obs.CheckID = c.ID
				obs.Reference = c.Command
				obs.Observed = fmt.Sprintf("exit %d: %s", c.Exit, c.Diagnostic)
				if c.Exit != 0 || !a.matches(c.Diagnostic) {
					obs.Outcome = "failed"
				}
				if strings.HasPrefix(c.Diagnostic, "…") {
					obs.Outcome = "needs_review"
				}
				if obs.Outcome == "verified" {
					result := "printed usage"
					if a.kind == "count" {
						result = "printed the requested example once"
					}
					obs.PublicSummary = fmt.Sprintf("`smith %s` exited 0 and %s", c.flag, result)
				}
				r.Evidence = append(r.Evidence, obs)
			}
			continue
		default:
			if observed := observations[e.Criterion]; r.probeName != "" && observed != "" && counts[e.Criterion] == 1 {
				e.Kind = "probe"
				e.Reference = probeDir + r.probeName
				e.CheckID = fmt.Sprintf("%d-probe", n)
				e.Observed = observed
				e.PublicSummary = fmt.Sprintf("Base-owned check %s failed on the base and passed on the candidate", r.probeName)
				relevant = true
			} else {
				e.Outcome = "needs_review"
				e.Observed = "no trusted assertion"
			}
		}
		r.Evidence = append(r.Evidence, e)
	}
	_, after, err := r.Sandbox.Diff(ctx)
	if err != nil {
		return err
	}
	head, err = r.Sandbox.Resolve(ctx, "HEAD")
	if err != nil {
		return err
	}
	if after != hash || head != r.BaseCommit || !r.Sandbox.Intact() {
		return fmt.Errorf("tested contents changed")
	}
	for _, e := range r.Evidence {
		if e.Outcome == "needs_review" {
			r.review(e.CriterionID + ": " + e.Observed)
			return nil
		}
	}
	for _, e := range r.Evidence {
		if e.Outcome == "failed" {
			return checkFailure(e.Criterion, e.Observed)
		}
	}
	if len(changedTests) > 0 {
		reason, names := r.testBlocker(ctx, r.BaseCommit, changedTests)
		if len(names) > 0 {
			detail, err := r.replayTests(ctx, n, hash, path.Dir(changedTests[0]), names)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				detail = "execution inconclusive: " + bounded(err.Error())
			}
			reason += ". " + detail
		}
		r.review(reason)
		return nil
	}
	if !relevant {
		r.review("no relevant change")
		return nil
	}
	return nil
}
