package orchestrator

import (
	"os"
	"strings"
	"testing"

	"smith/internal/runtime"
	"smith/internal/session"
)

func TestValidatePlan(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	if err := os.WriteFile("source.go", []byte("package demo"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("source.go", "alias.go"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "base"}} {
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	base, err := git(t.Context(), "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("new.go", []byte("package demo"), 0600); err != nil {
		t.Fatal(err)
	}
	r := localRun(&session.Report{BaseCommit: base})
	for _, tc := range []struct {
		name   string
		change func(*runtime.Plan)
	}{
		{"valid", nil},
		{"stale", func(p *runtime.Plan) { p.BaseCommit = "old" }},
		{"untracked", func(p *runtime.Plan) { p.Files = []string{"new.go"} }},
		{"symlink", func(p *runtime.Plan) { p.Files = []string{"alias.go"} }},
		{"escape", func(p *runtime.Plan) { p.Files = []string{"../source.go"} }},
		{"duplicates", func(p *runtime.Plan) { p.Files = []string{"source.go", "source.go"} }},
		{"empty files", func(p *runtime.Plan) { p.Files = nil }},
		{"blank interface", func(p *runtime.Plan) { p.Interfaces = []string{" "} }},
		{"multiline risk", func(p *runtime.Plan) { p.Risks = []string{"one\ntwo"} }},
		{"oversized test", func(p *runtime.Plan) { p.TestPlan = []string{strings.Repeat("x", 513)} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := &runtime.Plan{BaseCommit: base, Files: []string{"source.go"}, Interfaces: []string{"show"}, Risks: []string{"scope"}, TestPlan: []string{"check output"}}
			if tc.change != nil {
				tc.change(p)
			}
			err := r.validatePlan(t.Context(), runtime.Result{Decision: "actionable", Plan: p})
			if (err == nil) != (tc.change == nil) {
				t.Fatalf("plan %+v got %v, want valid=%t", p, err, tc.change == nil)
			}
		})
	}
}

func TestActionableProposal(t *testing.T) {
	r := runtime.Result{Decision: "actionable", Reason: "Bounded change", Proposal: "Add an example and keep both flags."}
	if _, _, err := decision(r); err != nil {
		t.Fatal(err)
	}
	r.Question = "Which flag?"
	if _, _, err := decision(r); err == nil {
		t.Fatal("unresolved question must block implementation")
	}
}
