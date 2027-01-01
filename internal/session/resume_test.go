package session

import (
	"smith/agents"
	"smith/internal/runtime"
	"testing"
	"time"
)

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
	r.Models = runtime.Models{Assess: "a", Implement: "b", Review: "c"}
	r.Clarifications = []Clarification{{Question: "Which?"}}
	r.Attempts = []Attempt{{Stage: "assessment", Ordinal: 1, Calls: 1, Outcome: "completed", Assignment: "a"}}
	if err := r.Pending(); err != nil {
		t.Fatal(err)
	}
	r.Outcome = "running"
	if r.Pending() == nil {
		t.Fatal("accepted running state")
	}
}
