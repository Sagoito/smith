package orchestrator

import (
	"smith/internal/session"
	"testing"
)

func TestQuestionBudget(t *testing.T) {
	r := localRun(&session.Report{})
	for _, q := range []string{"unit?", "precision?", "format?"} {
		if err := r.pause(q, "unknown"); err != nil || r.Exit() != 3 {
			t.Fatal(err)
		}
		r.Clarifications[len(r.Clarifications)-1].Answer = "value"
	}
	if err := r.pause("again?", "unknown"); err != nil || r.Outcome != "needs_review" || len(r.Clarifications) != 3 {
		t.Fatal(err, r)
	}
}
