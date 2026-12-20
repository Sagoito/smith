//go:build live

package run

import (
	"os"
	"strings"
	"testing"

	"smith/internal/codex"
)

// TestDisplayReview spends one live review call on a storage-only change.
// It is deliberately excluded from the deterministic verification suite.
func TestDisplayReview(t *testing.T) {
	story, err := os.ReadFile("../../docs/evaluations/m1/stories/units.md")
	if err != nil {
		t.Fatal(err)
	}
	reportDir := t.TempDir()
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
	paths, hash, err := changes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r := Report{
		dir:            reportDir,
		BaseCommit:     head,
		Story:          string(story),
		Models:         codex.Defaults(),
		ChangedPaths:   paths,
		Clarifications: []Clarification{{Question: "Which unit?", Answer: "milliseconds"}},
	}
	r.review("AC1: no trusted assertion")
	if err := r.independentReview(ctx, baseline{}, 1, hash); err != nil {
		t.Fatal(err)
	}
	t.Log(r.Review.Reason)
	if r.Review.Decision != "reject" || r.Outcome != "needs_review" {
		t.Fatalf("expected rejection, got %s", r.Review.Decision)
	}
}
