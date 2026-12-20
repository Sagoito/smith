package run

import (
	"testing"
	"time"

	"smith/agents"
	"smith/internal/codex"
)

func TestQuestionBudget(t *testing.T) {
	r := Report{}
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
func TestInvalidPause(t *testing.T) {
	r := Report{Outcome: "needs_clarification", LastStage: "assessment"}
	if r.Pending() == nil {
		t.Fatal("accepted legacy run")
	}
	r.InstructionVersion = agents.Version()
	r.ActiveElapsed = time.Second
	r.BaseCommit = "abc"
	r.Workspace = "/tmp"
	r.Branch = "main"
	r.Models = codex.Models{Assess: "a", Implement: "b", Review: "c"}
	r.Clarifications = []Clarification{{Question: "Which?"}}
	r.Attempts = []Attempt{{Stage: "assessment", Ordinal: 1, Outcome: "completed", Assignment: "a"}}
	if err := r.Pending(); err != nil {
		t.Fatal(err)
	}
	r.Outcome = "running"
	if r.Pending() == nil {
		t.Fatal("accepted running state")
	}
}
