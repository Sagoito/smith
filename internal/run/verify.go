package run

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"smith/internal/process"
)

func (r *Report) check(ctx context.Context, goRoot, scratch string, n int, hash, label, name string, args ...string) (Check, error) {
	c := Check{ID: fmt.Sprintf("%d-%s", n, label), Attempt: n, Command: strings.Join(append([]string{name}, args...), " "), Fingerprint: hash}
	out, err := process.Sandbox(ctx, goRoot, scratch, name, args...)
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return c, err
		}
		c.Exit = exit.ExitCode()
		// Exit 10 reserves stdout for the probe's failure observation.
		// Launcher warnings on stderr are neither evidence nor repair advice.
		if label != "probe" || c.Exit != probeMismatch {
			out = append(out, exit.Stderr...)
		}
	}
	c.Diagnostic = bounded(string(out))
	r.Checks = append(r.Checks, c)
	return c, nil
}
func bounded(s string) string {
	if len(s) > 2048 {
		return "…" + s[len(s)-2048:]
	}
	return s
}

func (r *Report) review(reason string) {
	r.Outcome = "needs_review"
	r.Reason = reason
	r.NextAction = "Inspect the reported blocker and the evidence in the saved report."
}
func (r *Report) verify(ctx context.Context, b baseline, s Story, checks []assertion, n int) error {
	r.LastStage = "verification"
	r.Evidence = nil
	paths, hash, err := changes(ctx)
	if err != nil {
		return err
	}
	r.ChangedPaths = paths
	if err := r.checkCandidate(ctx, b, s, checks, n, hash); err != nil {
		return err
	}
	return r.independentReview(ctx, b, n, hash)
}

func (r *Report) checkCandidate(ctx context.Context, b baseline, s Story, checks []assertion, n int, hash string) error {
	paths := r.ChangedPaths
	head, err := git(ctx, "rev-parse", "HEAD")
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
				r.Evidence = append(r.Evidence, Evidence{CriterionID: fmt.Sprintf("AC%d", i+1), Criterion: c, Outcome: "needs_review", Observed: "verification change requires human review"})
			}
			r.review("verification or policy change: " + p)
			return nil
		}
		if protected(p) {
			changedTests = append(changedTests, p)
		}
	}
	if !b.intact() {
		r.review("verification tools changed")
		return nil
	}
	if len(paths) == 0 {
		return fmt.Errorf("no changes to verify")
	}
	scratch, err := os.MkdirTemp(b.dir, "scratch-")
	if err != nil {
		return err
	}
	if err := r.probe(ctx, b, scratch, n, hash); err != nil {
		return err
	}
	args, err := b.verifyArgs(ctx)
	if err != nil {
		return err
	}
	gate, err := r.check(ctx, b.goRoot, scratch, n, hash, "verify", "make", args...)
	if err != nil {
		return err
	}
	if gate.Exit != 0 {
		return checkFailure("make verify", gate.Diagnostic)
	}
	type flagCheck struct {
		flag string
		Check
	}
	var flags []flagCheck
	relevant := false
	observations := r.probeObservations(n, hash)
	counts := make(map[string]int)
	for _, criterion := range s.Criteria {
		counts[criterion]++
	}
	for i, a := range checks {
		e := Evidence{Kind: a.kind, CriterionID: fmt.Sprintf("AC%d", i+1), Criterion: s.Criteria[i], Expected: a.want, Outcome: "verified"}
		switch a.kind {
		case "file":
			e.Reference = a.path
			e.CheckID = fmt.Sprintf("%d-file-%d", n, i)

			changed := slices.Contains(paths, a.path)
			relevant = relevant || changed
			data, err := readLocal(a.path)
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
			c := Check{ID: e.CheckID, Command: "read " + a.path, Attempt: n, Fingerprint: hash, Diagnostic: e.Observed}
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
				bin := filepath.Join(scratch, "candidate")
				build, err := r.check(ctx, b.goRoot, scratch, n, hash, "build", "go", "build", "-o", bin, ".")
				if err != nil {
					return err
				}
				if build.Exit != 0 {
					return checkFailure("build", build.Diagnostic)
				}
				for _, flag := range []string{"-h", "--help"} {
					c, err := r.check(ctx, b.goRoot, scratch, n, hash, flag, bin, flag)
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
			if observed := observations[e.Criterion]; b.probe != "" && observed != "" && counts[e.Criterion] == 1 {
				e.Kind = "probe"
				e.Reference = probeDir + b.probe
				e.CheckID = fmt.Sprintf("%d-probe", n)
				e.Observed = observed
				e.PublicSummary = fmt.Sprintf("Base-owned check %s failed on the base and passed on the candidate", b.probe)
				relevant = true
			} else {
				e.Outcome = "needs_review"
				e.Observed = "no trusted assertion"
			}
		}
		r.Evidence = append(r.Evidence, e)
	}
	_, after, err := changes(ctx)
	if err != nil {
		return err
	}
	head, err = git(ctx, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if after != hash || head != r.BaseCommit || !b.intact() {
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
		reason, names := testBlocker(ctx, r.BaseCommit, changedTests)
		if len(names) > 0 {
			detail, err := r.replayTests(ctx, b, n, hash, filepath.Dir(changedTests[0]), names)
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
func readLocal(path string) ([]byte, error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(path)
}
