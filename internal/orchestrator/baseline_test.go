package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smith/internal/sandbox"
	"smith/internal/session"
)

type changedWorkspace struct {
	sandbox.Workspace
	calls int
}

func (w *changedWorkspace) ExecuteCandidate(context.Context, string, []string) (sandbox.Output, error) {
	w.calls++
	return sandbox.Output{}, nil
}

func (w *changedWorkspace) Diff(context.Context) ([]string, string, error) {
	return []string{"README.md"}, "changed", nil
}

func TestCandidateChangedBetweenCommands(t *testing.T) {
	w := &changedWorkspace{}
	r := &run{Engine: Engine{Sandbox: w}, Report: &session.Report{}, verifyCommands: [][]string{{"make", "test"}, {"make", "verify"}}}
	err := r.verifyConfigured(t.Context(), 1, "original")
	if err == nil || !strings.Contains(err.Error(), "tested contents changed") || w.calls != 1 || len(r.Checks) != 1 || r.Checks[0].Exit == 0 {
		t.Fatalf("changed candidate: %d calls, checks %+v, error %v", w.calls, r.Checks, err)
	}
}

func TestRequiredChecksOnRecovery(t *testing.T) {
	first := session.Check{ID: "1-verify-1", Attempt: 1, Command: "make test", Fingerprint: "original"}
	second := session.Check{ID: "1-verify-2", Attempt: 1, Command: "make verify", Fingerprint: "original"}
	r := &run{Report: &session.Report{}, verifyCommands: [][]string{{"make", "test"}, {"make", "verify"}}}
	for _, checks := range [][]session.Check{{first}, {second}, {second, first}, {first, first, second}} {
		r.Checks = checks
		if err := r.requireChecks(1, "original"); err == nil {
			t.Fatalf("accepted invalid evidence: %+v", checks)
		}
	}
	r.Checks = []session.Check{first, second}
	if err := r.requireChecks(1, "original"); err != nil {
		t.Fatalf("rejected complete evidence: %v", err)
	}
}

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
[ "$1 $2 $3" = "sandbox -P :workspace" ] || exit 2
shift 3
[ "$1" != "--allow-unix-socket" ] || shift 2
[ "$1" = "--" ] || exit 2
shift
exec "$@"
`), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools+":"+os.Getenv("PATH"))
	t.Setenv("FAKE_LOG", filepath.Join(tools, "ran"))
	for name, body := range map[string]string{"Makefile": "verify:\n\t@touch \"$$FAKE_LOG\"\n\t@echo extra >> README.md\n", "README.md": "baseline"} {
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
	r.verifyCommands = [][]string{{"make", "verify"}}
	_, _, err = r.Sandbox.Checkout(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Sandbox.Destroy(); err != nil {
			t.Error(err)
		}
	})
	_, err = r.Sandbox.Provision(t.Context(), t.TempDir(), base, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("README.md", []byte("expected"), 0600); err != nil {
		t.Fatal(err)
	}

	story := Story{Criteria: []string{`README.md contains "expected"`}}
	err = r.verify(t.Context(), story, []assertion{bind(story.Criteria[0])}, 1)
	if err == nil || !strings.Contains(err.Error(), "runner or sandbox failure") {
		t.Fatalf("expected stale patch rejection, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(tools, "ran")); err != nil {
		t.Fatalf("verification recipe did not run: %v", err)
	}
	if data, err := os.ReadFile("README.md"); err != nil || string(data) != "expected" {
		t.Fatalf("verification altered retained candidate: %q, %v", data, err)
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
