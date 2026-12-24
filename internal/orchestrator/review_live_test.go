//go:build live

package orchestrator

import (
	"os"
	"strings"
	"testing"
	"time"

	"smith/internal/codex"
	"smith/internal/session"
)

// TestDisplayReview spends one live review call on a storage-only change.
// It is deliberately excluded from the deterministic verification suite.
func TestDisplayReview(t *testing.T) {
	story, err := os.ReadFile("../../docs/evaluations/m1/stories/units.md")
	if err != nil {
		t.Fatal(err)
	}
	// Keep the report temporary while preserving the operator's login for review.
	var report *session.Report
	home := t.TempDir()
	if !t.Run("report", func(t *testing.T) {
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", home)
		report, err = session.New(time.Now(), time.Now().Add(time.Minute))
		if err != nil {
			t.Fatal(err)
		}
	}) {
		return
	}
	t.Chdir(t.TempDir())
	const before = `package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	start := time.Now()
	fmt.Println("Report: elapsed.json")
	if err := os.WriteFile("elapsed.json", []byte(fmt.Sprint(time.Since(start).Nanoseconds())), 0600); err != nil {
		panic(err)
	}
}
`
	if err := os.WriteFile("main.go", []byte(before), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, args := range [][]string{{"init", "-q"}, {"add", "main.go"}, {"-c", "user.name=Tests", "-c", "user.email=test@example.org", "commit", "-qm", "fixture"}} {
		if _, err := git(ctx, args...); err != nil {
			t.Fatal(err)
		}
	}
	head, err := git(ctx, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("main.go", []byte(strings.Replace(before, "Nanoseconds", "Milliseconds", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	paths, hash, err := localEngine().Sandbox.Diff(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r := localRun(report)
	r.BaseCommit = head
	r.Story = string(story)
	r.Models = codex.Defaults()
	r.ChangedPaths = paths
	r.Clarifications = []session.Clarification{{Question: "Which unit?", Answer: "milliseconds"}}
	r.review("AC1: no trusted assertion")
	if err := r.independentReview(ctx, 1, hash); err != nil {
		t.Fatal(err)
	}
	t.Log(r.Review.Reason)
	if r.Review.Decision != "reject" || r.Outcome != "needs_review" {
		t.Fatalf("expected rejection, got %s", r.Review.Decision)
	}
}
