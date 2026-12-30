package orchestrator

import (
	"fmt"
	"slices"
	"strings"

	"smith/internal/runtime"
	"smith/internal/session"
)

// reviewRegression binds the reviewer's interpretation to the host's
// comparison. The review cannot supply a missing result or replace a check.
func (r *run) reviewRegression(attempt int, hash string, review *runtime.TestReview) error {
	reg := r.Regression
	if reg == nil {
		if review != nil {
			return fmt.Errorf("unexpected test review")
		}
		return nil
	}
	reg.Verdict = "inconclusive"
	if review == nil || review.Fingerprint != hash || reg.Fingerprint != hash || reg.Base != r.BaseCommit ||
		!slices.Equal(review.CheckIDs, reg.CheckIDs) {
		return fmt.Errorf("missing or stale test review")
	}
	switch review.Verdict {
	case "weakened", "unrelated", "inconclusive":
		if review.Failure != "" || len(review.Criteria) != 0 {
			return fmt.Errorf("unsupported test evidence")
		}
		reg.Verdict = review.Verdict
		return nil
	case "confirmed":
	default:
		return fmt.Errorf("unknown test review verdict")
	}
	if reg.Status != "compared" || len(reg.CheckIDs) != len(replayRuns) || review.Failure == "" {
		return fmt.Errorf("incomplete regression comparison")
	}
	if err := r.requireChecks(attempt, hash); err != nil {
		return err
	}
	names := testChanges{added: reg.Added, edited: reg.Edited}.names()
	if len(names) == 0 {
		return fmt.Errorf("missing selected tests")
	}
	for i, run := range replayRuns {
		want := run.check(attempt, hash, run.command(reg.Package, names))
		index := slices.IndexFunc(r.Checks, func(c session.Check) bool { return c.ID == want.ID })
		if index < 0 || reg.CheckIDs[i] != want.ID {
			return fmt.Errorf("missing regression check %s", want.ID)
		}
		c := r.Checks[index]
		if c.Attempt != attempt || c.Fingerprint != hash || c.Command != want.Command ||
			c.Diagnostic == "" || strings.HasPrefix(c.Diagnostic, "…") {
			return fmt.Errorf("invalid regression check %s", want.ID)
		}
		switch {
		case run.selected && !run.production:
			if c.Exit != 1 || review.Failure != c.Diagnostic || infrastructureFailure(c.Diagnostic) != "" {
				return fmt.Errorf("unverified base failure")
			}
		case !run.selected && run.production:
			if reg.OriginalFailure == "" && c.Exit != 0 ||
				reg.OriginalFailure != "" && (c.Exit != 1 || len(reg.Edited) == 0 || c.Diagnostic != reg.OriginalFailure) {
				return fmt.Errorf("unverified original suite")
			}
		default:
			if c.Exit != 0 {
				return fmt.Errorf("failed regression check %s", want.ID)
			}
		}
	}
	seen := map[string]bool{}
	for _, id := range review.Criteria {
		index := slices.IndexFunc(r.Coverage, func(row session.Coverage) bool { return row.CriterionID == id })
		if index < 0 || seen[id] || !testRequirement.MatchString(r.Coverage[index].Criterion) ||
			r.Coverage[index].Outcome != "missing" || len(r.Coverage[index].CheckIDs) != 0 {
			return fmt.Errorf("invalid test criterion %s", id)
		}
		seen[id] = true
		if !slices.ContainsFunc(r.Evidence, func(e session.Evidence) bool {
			return e.CriterionID == id && e.Observed == "no trusted assertion"
		}) {
			return fmt.Errorf("test criterion %s is already bound", id)
		}
		for _, other := range r.Coverage {
			if other.CriterionID != id && other.Criterion == r.Coverage[index].Criterion {
				return fmt.Errorf("ambiguous test criterion %s", id)
			}
		}
	}
	for i := range r.Coverage {
		row := &r.Coverage[i]
		if seen[row.CriterionID] {
			row.Outcome, row.Reviewed = "supported", true
			row.CheckIDs = slices.Clone(reg.CheckIDs)
			row.PublicSummary = "Reviewed regression failed on base and passed on candidate"
		}
	}
	reg.Verdict = "confirmed"
	return nil
}
