package orchestrator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smith/internal/session"
)

func TestPublish(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Chdir(dir)
	command := func(args ...string) string {
		t.Helper()
		out, err := git(t.Context(), args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	command("init", "-q", "-b", "main")
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(value), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("removed", "original")
	write("edited", "original")
	command("add", ".")
	command("-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "-qm", "base")
	base := command("rev-parse", "HEAD")
	command("rm", "removed")
	write("edited", "staged")
	command("add", "edited")
	write("edited", "reviewed")
	write("new file", "new")
	_, hash, err := localEngine().Sandbox.Diff(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r := localRun(&session.Report{BaseCommit: base, Review: &session.Review{Fingerprint: hash, Decision: "approve"}})
	r.verifyCommands = [][]string{{"make", "verify"}}
	r.Progress.Iteration = 1
	r.Evidence = []session.Evidence{{CriterionID: "AC1", Kind: "file", Reference: "edited", Expected: "reviewed", After: 1}}
	if _, err := r.commit(t.Context(), base); err == nil {
		t.Fatal("published an approval without the required check")
	}
	r.Checks = []session.Check{{ID: "1-verify-1", Attempt: 1, Command: "make verify", Fingerprint: hash}}
	r.Checks[0].Exit = 1
	if _, err := r.commit(t.Context(), base); err == nil {
		t.Fatal("published despite a failed required check")
	}
	r.Checks[0].Exit = 0
	r.Checks = append(r.Checks, r.Checks[0])
	if _, err := r.commit(t.Context(), base); err == nil {
		t.Fatal("published with duplicate verification evidence")
	}
	r.Checks = r.Checks[:1]
	r.Evidence = []session.Evidence{{CriterionID: "AC1", Kind: "file", Reference: "edited", Expected: "reviewed", After: 2}}
	if _, err := r.commit(t.Context(), base); err == nil {
		t.Fatal("published incorrect occurrence count")
	}
	r.Evidence[0].After = 1
	sha, err := r.commit(t.Context(), base)
	if err != nil {
		t.Fatal(err)
	}
	if command("show", sha+":edited") != "reviewed" || command("show", ":edited") != "staged" || command("rev-parse", "HEAD") != base || command("ls-tree", sha, "removed") != "" || !strings.HasPrefix(command("ls-tree", sha, "new file"), "100755") {
		t.Fatal("unexpected tree or worktree mutation")
	}
	remote := filepath.Join(t.TempDir(), "origin.git")
	command("init", "-q", "--bare", remote)
	command("remote", "add", "origin", remote)
	if err := r.push(t.Context(), "story", sha, ""); err != nil {
		t.Fatal(err)
	}
	write("edited", "drift")
	if _, err := r.commit(t.Context(), sha); err == nil {
		t.Fatal("published changed file")
	}
	_, r.Review.Fingerprint, err = localEngine().Sandbox.Diff(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r.Evidence[0].Expected = "drift"
	if _, err := r.commit(t.Context(), sha); err == nil {
		t.Fatal("published a new fingerprint with stale checks")
	}
	r.Progress.Iteration = 2
	r.Checks = append(r.Checks, session.Check{ID: "2-verify-1", Attempt: 2, Command: "make verify", Fingerprint: r.Review.Fingerprint})
	next, err := r.commit(t.Context(), sha)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.push(t.Context(), "story", next, ""); err == nil {
		t.Fatal("overwrote existing branch")
	}
	if err := r.push(t.Context(), "story", next, sha); err != nil {
		t.Fatal(err)
	}
}
