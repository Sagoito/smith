package orchestrator

import (
	"strings"
	"testing"

	"smith/internal/runtime"
	"smith/internal/session"
)

func TestAssertions(t *testing.T) {
	a := bind("Help shows the example “go run . doctor” exactly once.")
	for _, v := range []string{"Usage:", "go run . doctor go run . doctor"} {
		if a.matches(v) {
			t.Fatal(v)
		}
	}
	if !a.matches("Usage: go run . doctor") {
		t.Fatal("rejected example")
	}
	for _, v := range []string{"Improve wording", "../outside contains \"x\"", "README.md contains \"x\" and deletes y"} {
		if bind(v).kind != "" {
			t.Fatal(v)
		}
	}
}

func TestCoverage(t *testing.T) {
	const text = "Print just the release identifier."
	const hash = "candidate"
	obs := runtime.Observation{CheckID: "1-cli-1", Stdout: "PRIVATE\n"}
	claim := runtime.Claim{CriterionID: "AC1", Fingerprint: hash, Outcome: "supported", Observations: []runtime.Observation{obs}}
	r := localRun(&session.Report{
		Story:    "Update the CLI.\n## Acceptance criteria\n- " + text,
		Evidence: []session.Evidence{{CriterionID: "AC1", Criterion: text, Outcome: "needs_review", Observed: "no trusted assertion"}},
		Checks: []session.Check{
			{ID: "1-verify-1", Command: "make verify", Attempt: 1, Fingerprint: hash},
			{ID: obs.CheckID, Command: "smith version --short", Attempt: 1, Fingerprint: hash, Observation: &obs},
		},
	})
	r.verifyCommands = [][]string{{"make", "verify"}}
	r.Delivery = &session.Delivery{}
	r.Review = &session.Review{Decision: "approve", Fingerprint: hash}
	r.Progress.ReviewHash = hash
	r.Progress.ReviewAttempt = 1
	r.Progress.Reviewer = &runtime.Result{Decision: "approve", Claims: []runtime.Claim{claim}}
	rows, err := r.coverage([]string{text}, 1, hash, nil)
	if err != nil || len(rows) != 1 || rows[0].Outcome != "missing" {
		t.Fatalf("no claim got %+v, %v, want missing", rows, err)
	}
	rows, err = r.coverage([]string{text}, 1, hash, []runtime.Claim{claim})
	if err != nil || len(rows) != 1 || rows[0].Outcome != "supported" || rows[0].Fingerprint != hash || rows[0].Criterion != text {
		t.Fatalf("matching claim got %+v, %v, want supported for %q at %q", rows, err, text, hash)
	}
	r.Coverage = rows
	if ready, err := r.publication(1, hash); err != nil || !ready {
		t.Fatalf("matching coverage rejected: %v", err)
	}
	if receipt := r.receipt(); strings.Contains(receipt, "PRIVATE") || strings.Contains(receipt, text) || !strings.Contains(receipt, obs.CheckID) {
		t.Fatalf("receipt %q, want check ID without private output or criterion", receipt)
	}
	for _, tc := range []struct {
		name   string
		change func(*runtime.Claim)
	}{
		{"invented criterion", func(c *runtime.Claim) { c.CriterionID = "AC2" }},
		{"invented reference", func(c *runtime.Claim) { c.Observations[0].CheckID = "1-cli-99" }},
		{"aggregate", func(c *runtime.Claim) { c.Observations[0].CheckID = "1-verify-1" }},
		{"stale fingerprint", func(c *runtime.Claim) { c.Fingerprint = "old" }},
		{"empty observations", func(c *runtime.Claim) { c.Observations = nil }},
		{"invented output", func(c *runtime.Claim) { c.Observations[0].Stdout = "different" }},
		{"wrong exit", func(c *runtime.Claim) { c.Observations[0].Exit = 1 }},
		{"duplicate reference", func(c *runtime.Claim) { c.Observations = append(c.Observations, obs) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := claim
			c.Observations = []runtime.Observation{obs}
			tc.change(&c)
			if got, err := r.coverage([]string{text}, 1, hash, []runtime.Claim{c}); err == nil {
				t.Fatalf("claim %+v got %+v, want rejection", c, got)
			}
		})
	}
	for _, tc := range []struct {
		name     string
		criteria []string
		claims   []runtime.Claim
	}{
		{"duplicate claims", []string{text}, []runtime.Claim{claim, claim}},
		{"ambiguous wording", []string{text, text}, []runtime.Claim{claim}},
	} {
		if got, err := r.coverage(tc.criteria, 1, hash, tc.claims); err == nil {
			t.Errorf("%s got %+v, want rejection", tc.name, got)
		}
	}
	r.Checks[1].Fingerprint = "old"
	if _, err := r.publication(1, hash); err == nil {
		t.Error("accepted a stale check on recovery")
	}
	r.Checks[1].Fingerprint = hash
	r.Progress.ReviewAttempt = 2
	if _, err := r.publication(1, hash); err == nil {
		t.Error("accepted a review from another iteration of the same candidate")
	}
	r.Progress.ReviewAttempt = 1
	for _, criterion := range []string{"Add a Go regression test.", "smith show reports the active duration."} {
		r.Evidence[0].Criterion = criterion
		if got, err := r.coverage([]string{criterion}, 1, hash, []runtime.Claim{claim}); err == nil {
			t.Errorf("unrelated observation for %q got %+v, want rejection", criterion, got)
		}
	}
	r.Evidence[0].Criterion = text
	contradiction := claim
	contradiction.Outcome = "contradicted"
	for _, claims := range [][]runtime.Claim{{claim, contradiction}, {contradiction, claim}} {
		got, err := r.coverage([]string{text}, 1, hash, claims)
		if err == nil || len(got) != 1 || got[0].Outcome != "missing" {
			t.Errorf("conflicting claims got %+v, %v, want missing and rejection", got, err)
		}
	}
	r.Checks[1].Command = "smith --help"
	if _, err := r.publication(1, hash); err == nil {
		t.Error("accepted a different command under the same ID")
	}
	r.Checks[1].Command = "smith version --short"
	r.Checks[1].Attempt = 2
	if _, err := r.publication(1, hash); err == nil {
		t.Error("accepted a check from another attempt on recovery")
	}
}

func TestCoverageCommandObservations(t *testing.T) {
	const hash = "candidate"
	silent := runtime.Observation{CheckID: "1-cli-1"}
	version := runtime.Observation{CheckID: "1-cli-2", Stdout: "dev (unknown)"}
	help := runtime.Observation{CheckID: "1-cli-5", Stdout: "Usage: smith"}
	extra := runtime.Observation{CheckID: "1-cli-3", Exit: 2, Stderr: "Usage: smith version"}
	r := localRun(&session.Report{
		Checks: []session.Check{
			{ID: silent.CheckID, Command: "smith version --short", Attempt: 1, Fingerprint: hash, Observation: &silent},
			{ID: version.CheckID, Command: "smith version", Attempt: 1, Fingerprint: hash, Observation: &version},
			{ID: help.CheckID, Command: "smith --help", Attempt: 1, Fingerprint: hash, Observation: &help},
			{ID: extra.CheckID, Command: "smith version extra", Attempt: 1, Fingerprint: hash, Exit: 2, Observation: &extra},
		},
	})
	for _, tc := range []struct {
		criterion, outcome string
		observations       []runtime.Observation
	}{
		{"smith version --short prints its release.", "contradicted", []runtime.Observation{silent}},
		{"smith version --short stays silent.", "supported", []runtime.Observation{silent}},
		{"Preserve the output of smith version and smith --help.", "supported", []runtime.Observation{version, help}},
		{"Check smith version and smith version --short.", "supported", []runtime.Observation{version, silent}},
		{"Check smith version and invalid arguments.", "supported", []runtime.Observation{extra, version}},
	} {
		r.Evidence = []session.Evidence{{CriterionID: "AC1", Criterion: tc.criterion, Observed: "no trusted assertion"}}
		claim := runtime.Claim{CriterionID: "AC1", Fingerprint: hash, Outcome: tc.outcome, Observations: tc.observations}
		rows, err := r.coverage([]string{tc.criterion}, 1, hash, []runtime.Claim{claim})
		if err != nil || len(rows) != 1 || rows[0].Outcome != tc.outcome || len(rows[0].CheckIDs) != len(tc.observations) {
			t.Errorf("%q got %+v, %v, want %s with all observations", tc.criterion, rows, err, tc.outcome)
		}
		if len(tc.observations) > 1 {
			claim.Observations = claim.Observations[:1]
			rows, err := r.coverage([]string{tc.criterion}, 1, hash, []runtime.Claim{claim})
			if err == nil || len(rows) != 1 || rows[0].Outcome != "missing" {
				t.Errorf("partial claim got %+v, %v, want missing and rejection", rows, err)
			}
		}
	}
}

func TestCoverageProbeRecovery(t *testing.T) {
	const criterion = "Show the saved duration."
	r := localRun(&session.Report{
		BaseCommit: "base",
		Evidence:   []session.Evidence{{CriterionID: "AC1", Criterion: criterion, Kind: "probe", CheckID: "1-probe", Observed: "milliseconds", Outcome: "verified"}},
		Checks: []session.Check{
			{ID: "0-probe", Fingerprint: "base", Exit: probeMismatch, Diagnostic: "missing"},
			{ID: "1-probe", Attempt: 1, Fingerprint: "patch", Diagnostic: `["smith_v1",["Show the saved duration.","milliseconds"]]`},
		},
	})
	rows, err := r.coverage([]string{criterion}, 1, "patch", nil)
	if err != nil || len(rows) != 1 || rows[0].Outcome != "supported" {
		t.Fatalf("valid probe coverage got %+v, %v, want supported", rows, err)
	}
	r.Checks = r.Checks[1:]
	if got, err := r.coverage([]string{criterion}, 1, "patch", nil); err == nil {
		t.Fatalf("probe without base mismatch got %+v, want rejection", got)
	}
}
