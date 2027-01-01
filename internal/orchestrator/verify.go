package orchestrator

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"smith/internal/sandbox"
	"smith/internal/session"
)

func combinedOutput(result sandbox.Output) string {
	out := string(result.Stdout)
	if len(result.Stderr) > 0 && out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out + string(result.Stderr)
}

func (r *run) check(ctx context.Context, scratch string, n int, hash, label, name string, args ...string) (session.Check, error) {
	c := session.Check{ID: fmt.Sprintf("%d-%s", n, label), Attempt: n, Command: strings.Join(append([]string{name}, args...), " "), Fingerprint: hash}
	if err := r.Record("intent", c); err != nil {
		return c, err
	}
	result, err := r.Sandbox.Execute(ctx, scratch, name, args...)
	if err != nil {
		c.Exit = -1
		c.Diagnostic = "runner or sandbox failure, inspect the verification environment"
		if logErr := r.Record("output", c); logErr != nil {
			return c, logErr
		}
		return c, fmt.Errorf("%s: %s", c.Command, c.Diagnostic)
	}
	c.Exit = result.Exit
	out := combinedOutput(result)
	// Probe mismatches reserve stdout for the failure observation.
	if label == "probe" && c.Exit == probeMismatch {
		out = string(result.Stdout)
	}
	if c.Exit != 0 {
		if cause := infrastructureFailure(combinedOutput(result)); cause != "" {
			c.Diagnostic = cause
			err = fmt.Errorf("%s failed: %s", c.Command, cause)
		} else {
			c.Diagnostic = diagnostic(out)
			failure, classifyErr := classify(out, r.ChangedPaths)
			if classifyErr == nil && failure != "" {
				c.Diagnostic = failure
			} else if name == "go" && n > 0 {
				err = fmt.Errorf("%s failed outside the changed files or without a location, inspect the build", c.Command)
			}
		}
	} else if private.MatchString(out) {
		// Redacted text must never satisfy a literal or probe assertion.
		c.Diagnostic = "…redacted output"
	} else {
		c.Diagnostic = bounded(out)
	}
	r.Checks = append(r.Checks, c)
	if logErr := r.Record("output", c); logErr != nil {
		return c, logErr
	}
	return c, err
}

func (r *run) verifyConfigured(ctx context.Context, attempt int, hash string) error {
	if len(r.verifyCommands) == 0 {
		return fmt.Errorf("missing candidate verification commands")
	}
	for i, command := range r.verifyCommands {
		c := session.Check{
			ID: fmt.Sprintf("%d-verify-%d", attempt, i+1), Attempt: attempt,
			Command: strings.Join(command, " "), Fingerprint: hash, Exit: -1,
		}
		if err := r.Record("intent", c); err != nil {
			return err
		}
		start := time.Now()
		err := r.runCandidateCommand(ctx, &c, command, i+1)
		c.Elapsed = time.Since(start)
		r.Checks = append(r.Checks, c)
		if logErr := r.Record("output", c); logErr != nil {
			return logErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *run) runCandidateCommand(ctx context.Context, c *session.Check, command []string, index int) error {
	label := fmt.Sprintf("verify[%d] %s", index, c.Command)
	result, err := r.Sandbox.ExecuteCandidate(ctx, c.Fingerprint, command)
	if err != nil {
		c.Diagnostic = "runner or sandbox failure"
		return fmt.Errorf("%s: %s", label, c.Diagnostic)
	}
	_, after, err := r.Sandbox.Diff(ctx)
	if err != nil || after != c.Fingerprint || !r.Sandbox.Intact() {
		c.Diagnostic = "tested contents changed"
		return fmt.Errorf("%s: %s", label, c.Diagnostic)
	}
	c.Exit = result.Exit
	detail := combinedOutput(result)
	c.Diagnostic = bounded(redact(detail))
	if c.Exit == 0 {
		return nil
	}
	if c.Exit == 126 || c.Exit == 127 || c.Exit < 0 || c.Exit > 128 {
		return fmt.Errorf("%s: check the runner, tool availability and permissions", label)
	}
	if cause := infrastructureFailure(detail); cause != "" {
		return fmt.Errorf("%s: %s", label, cause)
	}
	// A correction requires a diagnostic tied to a changed path.
	failure, err := classify(detail, r.ChangedPaths)
	if err != nil || failure == "" {
		return fmt.Errorf("%s: failure could not be attributed to the candidate, inspect the runner and checks", label)
	}
	c.Diagnostic = failure
	return checkFailure(label, failure)
}

// requireChecks enforces the ordered, successful checks for this exact
// attempt at review and publication, including after a worker restarts.
func (r *run) requireChecks(attempt int, hash string) error {
	if attempt < 1 || hash == "" || len(r.verifyCommands) == 0 {
		return fmt.Errorf("missing candidate verification evidence")
	}
	index := 0
	for _, c := range r.Checks {
		if c.Attempt != attempt || !strings.HasPrefix(c.ID, fmt.Sprintf("%d-verify-", attempt)) {
			continue
		}
		if index >= len(r.verifyCommands) || c.ID != fmt.Sprintf("%d-verify-%d", attempt, index+1) ||
			c.Command != strings.Join(r.verifyCommands[index], " ") || c.Exit != 0 || c.Fingerprint != hash {
			return fmt.Errorf("invalid candidate verification evidence for verify[%d]", index+1)
		}
		index++
	}
	if index != len(r.verifyCommands) {
		return fmt.Errorf("missing candidate verification evidence for verify[%d]", index+1)
	}
	return nil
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
	r.Regression = nil
	paths, hash, err := r.Sandbox.Diff(ctx)
	if err != nil {
		return err
	}
	r.ChangedPaths = paths
	r.Coverage = missingCoverage(s.Criteria, hash)
	if r.Dir() != "" {
		if err := r.Save(); err != nil {
			return err
		}
	}
	err = r.checkCandidate(ctx, s, checks, n, hash)
	if len(r.Evidence) > 0 {
		rows, coverageErr := r.coverage(s.Criteria, n, hash, nil)
		if coverageErr != nil {
			return coverageErr
		}
		r.Coverage = rows
	}
	if err != nil {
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
	if err := r.verifyConfigured(ctx, n, hash); err != nil {
		return err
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
				e.PublicSummary = fmt.Sprintf("Literal matches increased from %d to %d", e.Before, e.After)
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
					return checkFailure(build.Command, build.Diagnostic)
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
				e.PublicSummary = "Base-owned check failed on the base and passed on the candidate"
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
	observe := false
	for _, e := range r.Evidence {
		if e.Outcome == "needs_review" {
			if e.Observed == "no trusted assertion" {
				if r.probeName == "" && (slices.Contains(paths, "main.go") || slices.Contains(paths, "cli.go")) {
					observe = true
					continue
				}
				if r.Delivery != nil {
					continue
				}
			}
			r.review(e.CriterionID + ": " + e.Observed)
			continue
		}
	}
	for _, e := range r.Evidence {
		if e.Outcome == "failed" && r.Outcome != "needs_review" {
			check := e.Reference
			if e.Kind == "file" {
				check = "read " + e.Reference
				return checkFailure(check, e.Observed+" for "+e.CriterionID+" ("+e.Criterion+")")
			}
			return checkFailure(check, e.Observed)
		}
	}
	if observe {
		if err := r.observeCLI(ctx, n, hash); err != nil {
			return fmt.Errorf("cannot observe candidate CLI: %w", err)
		}
		relevant = true
	}
	if len(changedTests) > 0 {
		reason, changes := r.testBlocker(ctx, r.BaseCommit, changedTests)
		reg := &session.Regression{
			Base: r.BaseCommit, Fingerprint: hash, Package: path.Dir(changedTests[0]),
			Added: changes.added, Edited: changes.edited, Status: "unavailable", Explanation: reason,
		}
		r.Regression = reg
		for _, c := range r.Checks {
			if c.Attempt == n && c.Fingerprint == hash && c.Observation != nil {
				reg.Alternatives = append(reg.Alternatives, c.ID)
			}
		}
		for _, e := range r.Evidence {
			if e.Outcome == "verified" {
				reg.Alternatives = append(reg.Alternatives, e.CheckID)
			}
		}
		if len(changes.names()) > 0 {
			detail, err := r.replayTests(ctx, n, hash, reg.Package, changes)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				return err
			}
			reg.Explanation = detail
			reason += ". " + detail
		}
		if r.Delivery == nil || reg.Status != "compared" {
			if r.Outcome == "needs_review" {
				reason = r.Reason + ". " + reason
			}
			r.review(reason)
		}
		return nil
	}
	if r.Outcome == "needs_review" {
		return nil
	}
	if !relevant && r.Delivery == nil {
		r.review("no relevant change")
		return nil
	}
	return nil
}
