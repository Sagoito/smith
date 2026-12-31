package orchestrator

import (
	"testing"

	"smith/internal/runtime"
	"smith/internal/session"
)

func TestRegressionReview(t *testing.T) {
	const hash = "candidate"
	const criterion = "Add a regression test."
	const failure = "TestShort fail\ndemo/TestShort: want one line"
	for _, tc := range []struct {
		name   string
		change func(*run, *runtime.TestReview)
	}{
		{"confirmed", nil},
		{"unavailable", func(r *run, _ *runtime.TestReview) { r.Regression.Status = "unavailable" }},
		{"wrong base", func(r *run, _ *runtime.TestReview) { r.Regression.Base = "other" }},
		{"stale reviewer", func(_ *run, review *runtime.TestReview) { review.Fingerprint = "old" }},
		{"stale candidate", func(r *run, _ *runtime.TestReview) { r.Checks[4].Fingerprint = "old" }},
		{"missing required check", func(r *run, _ *runtime.TestReview) { r.Checks = r.Checks[1:] }},
		{"missing original", func(r *run, _ *runtime.TestReview) { r.Checks[2].Exit = 1 }},
		{"stale reversal", func(r *run, _ *runtime.TestReview) {
			r.Regression.Edited, r.Regression.Added = r.Regression.Added, nil
			r.Regression.OriginalFailure = "demo/TestShort: want old output"
			r.Checks[2].Exit = 1
		}},
		{"invented failure", func(_ *run, review *runtime.TestReview) { review.Failure = "different" }},
		{"unknown check", func(_ *run, review *runtime.TestReview) { review.CheckIDs[2] = "unknown" }},
		{"duplicate criterion", func(_ *run, review *runtime.TestReview) { review.Criteria = []string{"AC1", "AC1"} }},
		{"wrong command", func(r *run, _ *runtime.TestReview) { r.Checks[3].Command = "go test ./..." }},
		{"wrong attempt", func(r *run, _ *runtime.TestReview) { r.Checks[3].Attempt = 2 }},
		{"failed candidate", func(r *run, _ *runtime.TestReview) { r.Checks[4].Exit = 1 }},
		{"weakened", func(_ *run, review *runtime.TestReview) { review.Verdict = "weakened" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reg := &session.Regression{Base: "base", Fingerprint: hash, Status: "compared", Package: ".", Added: []string{"TestShort"}}
			r := localRun(&session.Report{
				BaseCommit: "base", Regression: reg,
				Coverage: missingCoverage([]string{criterion}, hash),
				Evidence: []session.Evidence{{CriterionID: "AC1", Criterion: criterion, Observed: "no trusted assertion"}},
				Checks:   []session.Check{{ID: "1-verify-1", Command: "make verify", Attempt: 1, Fingerprint: hash}},
			})
			r.verifyCommands = [][]string{{"make", "verify"}}
			for _, run := range replayRuns {
				c := run.check(1, hash, run.command(".", reg.Added))
				c.Exit, c.Diagnostic = 0, "1 named outcomes"
				if run.selected && !run.production {
					c.Exit, c.Diagnostic = 1, failure
				}
				reg.CheckIDs = append(reg.CheckIDs, c.ID)
				r.Checks = append(r.Checks, c)
			}
			review := &runtime.TestReview{Verdict: "confirmed", Fingerprint: hash, CheckIDs: append([]string(nil), reg.CheckIDs...), Failure: failure, Criteria: []string{"AC1"}}
			if tc.change != nil {
				tc.change(r, review)
			}
			err := r.reviewRegression(1, hash, review)
			if tc.change == nil {
				if err != nil || reg.Verdict != "confirmed" || r.Coverage[0].Outcome != "supported" {
					t.Fatalf("got %+v, %+v, %v, want confirmed and supported", reg, r.Coverage, err)
				}
			} else if err == nil || reg.Verdict == "confirmed" || r.Coverage[0].Outcome != "missing" {
				t.Fatalf("got %+v, %+v, %v, want rejected proof and missing coverage", reg, r.Coverage, err)
			}
		})
	}
}
