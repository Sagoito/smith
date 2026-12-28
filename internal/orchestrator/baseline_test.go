package orchestrator

import (
	"os"
	"path/filepath"
	"testing"

	"smith/internal/session"
)

func TestProtected(t *testing.T) {
	for _, name := range []string{
		"agents/engineer/instructions.md",
		"skills/behavioral-verification/SKILL.md",
		".agents/skills/sample/SKILL.md",
		".codex/agents/worker.toml",
		"internal/codex/schemas/review.json",
		"Makefile",
		"smith.yaml",
		".github/workflows/test.yml",
		"main_test.go",
		"go.mod",
	} {
		if !protected(name) {
			t.Fatal(name)
		}
	}
}

func TestVerificationRejectsStalePatch(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	tools := t.TempDir()
	if err := os.WriteFile(filepath.Join(tools, "codex"), []byte(`#!/bin/sh
[ "$1 $2 $3 $4" = "sandbox -P :workspace --" ] || exit 2
shift 4
exec "$@"
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools+":"+os.Getenv("PATH"))
	for name, body := range map[string]string{"Makefile": "verify:\n\t@echo extra >> README.md\n", "README.md": "baseline"} {
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Smith", "-c", "user.email=test@example.org", "commit", "-qm", "fixture"}} {
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	base, err := git(t.Context(), "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	r := localRun(&session.Report{BaseCommit: base})
	_, _, err = r.Sandbox.Checkout(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Sandbox.Destroy(); err != nil {
			t.Error(err)
		}
	})
	_, err = r.Sandbox.Provision(t.Context(), t.TempDir(), base)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("README.md", []byte("expected"), 0600); err != nil {
		t.Fatal(err)
	}

	story := Story{Criteria: []string{`README.md contains "expected"`}}
	err = r.verify(t.Context(), story, []assertion{bind(story.Criteria[0])}, 1)
	if err == nil || err.Error() != "tested contents changed" {
		t.Fatalf("expected stale patch rejection, got %v", err)
	}
}

func TestReleasePolicy(t *testing.T) {
	for _, path := range []string{"CHANGELOG.md", "version.txt", ".goreleaser.yaml", ".goreleaser.yml", "release-please-config.json", ".release-please-manifest.json", "scripts/check-release-assets.sh"} {
		if !policyFile(path) {
			t.Errorf("%s must require review", path)
		}
	}
	if policyFile("docs/release.md") {
		t.Error("release guide should remain editable")
	}
}

func TestJudgeRequiresHumanReview(t *testing.T) {
	for _, file := range []string{"smith.yaml", "architecture_test.go", "agents/reviewer/instructions.md", "skills/code-review/SKILL.md", "testdata/smith/a.py", ".github/workflows/verify.yml"} {
		r := &run{Report: &session.Report{Unattended: true, ChangedPaths: []string{file}, Outcome: "completed", Review: &session.Review{Decision: "approve"}}}
		if err := r.independentReview(t.Context(), 1, "abc"); err != nil || r.Outcome != "needs_review" || r.Review.Decision != "REQUIRES_HUMAN_REVIEW" {
			t.Fatal(file, r.Report, err)
		}
		r.Outcome = "completed"
		if _, err := r.deliver(t.Context(), false); err != nil || r.Outcome != "needs_review" {
			t.Fatal(file, err)
		}
	}
}
