package orchestrator

import (
	"testing"

	"smith/internal/runtime"
)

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
