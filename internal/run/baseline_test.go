package run

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTools(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(".smith/bin", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name, value string) {
		if err := os.WriteFile(name, []byte(value), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("Makefile", "verify:\n\ttrue")
	write(".smith/bin/tool", "original")
	b, err := snapshot(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write(".smith/bin/tool", "edited")
	if b.intact() {
		t.Fatal("changed tool")
	}
	for _, name := range []string{
		"agents/engineer/instructions.md",
		"skills/behavioral-verification/SKILL.md",
		".agents/skills/sample/SKILL.md",
		".codex/agents/worker.toml",
		"internal/codex/schemas/review.json",
		"Makefile",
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
	b, err := snapshot(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile("README.md", []byte("expected"), 0600); err != nil {
		t.Fatal(err)
	}
	r := Report{BaseCommit: base}
	story := Story{Criteria: []string{`README.md contains "expected"`}}
	err = r.verify(t.Context(), b, story, []assertion{bind(story.Criteria[0])}, 1)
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

func TestVerifySnapshot(t *testing.T) {
	makefile, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	if err := os.WriteFile("Makefile", makefile, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := snapshot(t.Context(), t.TempDir()); err == nil {
		t.Fatal("snapshot accepted missing check tools")
	}
	if err := os.MkdirAll(".smith/bin", 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"golangci-lint", "govulncheck", "gitleaks"} {
		if err := os.WriteFile(".smith/bin/"+name, []byte(name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := snapshot(t.Context(), t.TempDir())
	if err != nil || !b.intact() {
		t.Fatalf("snapshot failed integrity check, err = %v", err)
	}
}
