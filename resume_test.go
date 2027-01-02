package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"smith/internal/session"
)

type fixture struct{ bin, repo, story, log, report, id string }

func (f *fixture) invoke(t *testing.T, code int, input string, args ...string) string {
	t.Helper()
	c := exec.Command(f.bin, args...)
	c.Dir = f.repo
	c.Stdin = strings.NewReader(input)
	out, err := c.CombinedOutput()
	if c.ProcessState == nil || c.ProcessState.ExitCode() != code {
		t.Fatalf("%v expected exit %d: %v %s", args, code, err, out)
	}
	if f.id == "" && (code == 3 || bytes.Contains(out, []byte(" needs_review: "))) {
		f.id = strings.Fields(string(out))[0]
		_, path, ok := strings.Cut(string(out), "Report: ")
		if !ok {
			t.Fatal("missing report path")
		}
		f.report, _, _ = strings.Cut(path, "\n")
	}
	return string(out)
}
func (f fixture) load(t *testing.T) session.Report {
	t.Helper()
	var r session.Report
	if err := json.Unmarshal(read(t, f.report), &r); err != nil {
		t.Fatal(err)
	}
	if r.ID != f.id {
		t.Fatal("changed run identity")
	}
	return r
}
func read(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
func put(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestResume(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	base := t.TempDir()
	bin := filepath.Join(base, "smith")
	command(t, ".", "go", "build", "-o", bin, ".")
	command(t, ".", "go", "build", "-o", filepath.Join(base, "codex"), "./testdata/fake-codex")
	t.Setenv("PATH", base+":"+os.Getenv("PATH"))
	t.Setenv("SMITH_ASSESS_MODEL", "original-read")
	t.Setenv("SMITH_IMPLEMENT_MODEL", "original-edit")
	t.Setenv("SMITH_REVIEW_MODEL", "original-review")
	setup := func(t *testing.T, steps, criterion string) *fixture {
		tmp := t.TempDir()
		f := &fixture{bin: bin, repo: filepath.Join(tmp, "checkout"), story: filepath.Join(tmp, "story.md"), log: filepath.Join(tmp, "log")}
		command(t, tmp, "git", "init", "-q", f.repo)
		put(t, filepath.Join(f.repo, "smith.yaml"), string(read(t, "testdata/smith.yaml")))
		put(t, filepath.Join(f.repo, "README.md"), "initial")
		put(t, filepath.Join(f.repo, "Makefile"), "verify:\n\t@true\n")
		command(t, f.repo, "git", "add", ".")
		command(t, f.repo, "git", "-c", "user.name=Tests", "-c", "user.email=test@example.org", "commit", "-qm", "fixture")
		put(t, f.story, "Choose a unit.\n## Acceptance criteria\n- "+criterion)
		t.Setenv("HOME", tmp)
		t.Setenv("XDG_CONFIG_HOME", tmp)
		t.Setenv("FAKE_LOG", f.log)
		t.Setenv("FAKE_STEPS", steps)
		return f
	}
	const literal = `README.md contains "milliseconds".`
	const partial = "assess late-question finish-partial approve"
	t.Run("implementation terminal", func(t *testing.T) {
		f := setup(t, partial, literal)
		out := f.invoke(t, 0, "milliseconds\n", "run", "--interactive", f.story)
		if !strings.Contains(out, "Q1: Which retention policy?") || !strings.Contains(out, "completed") {
			t.Fatalf("run --interactive got %q, want the question and completed run", out)
		}
	})
	t.Run("implementation restart", func(t *testing.T) {
		f := setup(t, "units answered late-question finish-partial approve", literal)
		f.invoke(t, 3, "", "run", "--headless", f.story)
		out := f.invoke(t, 3, "", "resume", f.id, "--question", "1", "--answer", "milliseconds")
		paused := f.load(t)
		if !strings.Contains(out, "Q2: Which retention policy?") || paused.LastStage != "implementation" ||
			paused.Progress.Pause == nil || !paused.Deadline.IsZero() || paused.Baseline == nil ||
			string(read(t, filepath.Join(paused.Candidate, "README.md"))) != "partial" || len(paused.Checks) != 0 {
			t.Fatalf("resume --question 1 got %q and %+v, want the second question with retained work", out, paused)
		}
		before := read(t, f.report)
		f.invoke(t, 3, "", "resume", f.id, "--interactive")
		f.invoke(t, 1, "", "resume", f.id, "--question", "1", "--answer", "milliseconds")
		if !bytes.Equal(before, read(t, f.report)) {
			t.Fatal("EOF or stale answer consumed the pause")
		}
		t.Setenv("SMITH_IMPLEMENT_MODEL", "changed")
		t.Setenv("SMITH_REVIEW_MODEL", "changed")
		time.Sleep(125 * time.Millisecond)
		f.invoke(t, 0, "", "resume", f.id, "--question", "2", "--answer", "milliseconds")
		r := f.load(t)
		if r.Candidate != paused.Candidate || r.BaseCommit != paused.BaseCommit || r.Models != paused.Models ||
			r.Progress.Iteration != 2 || r.Progress.Pause != nil || len(r.Attempts) != 5 || r.Review == nil ||
			r.Review.Fingerprint == paused.Progress.Pause.Fingerprint || len(r.Checks) == 0 ||
			r.Checks[0].Attempt != 2 || r.Checks[0].Fingerprint != r.Review.Fingerprint ||
			time.Since(r.Start)-r.ActiveElapsed < 125*time.Millisecond {
			t.Fatalf("resume --question 2 got %+v, want a fresh check and review of the finished candidate", r)
		}
		f.invoke(t, 1, "", "resume", f.id, "--question", "2", "--answer", "milliseconds")
		if got := string(read(t, f.log)); got != "original-read read-only\noriginal-read read-only\noriginal-edit workspace-write\noriginal-edit workspace-write\noriginal-review read-only\n" {
			t.Fatalf("unexpected model calls %q", got)
		}
	})
	t.Run("implementation limits", func(t *testing.T) {
		for _, steps := range []string{"assess wrong wrong wrong late-question", "assess late-question late-question"} {
			f := setup(t, steps, literal)
			f.invoke(t, 1, "milliseconds\n", "run", "--interactive", f.story)
			r := f.load(t)
			if r.Outcome != "needs_review" || r.Pending() == nil || len(r.Attempts) != len(strings.Fields(steps)) {
				t.Fatalf("run --interactive got %+v, want review after %q", r, steps)
			}
		}
	})
	t.Run("implementation drift", func(t *testing.T) {
		for _, change := range []string{"edits", "index", "tool", "missing", "journal", "state", "expired"} {
			t.Run(change, func(t *testing.T) {
				f := setup(t, partial, literal)
				tool := filepath.Join(f.repo, ".smith", "bin", "tool")
				if err := os.MkdirAll(filepath.Dir(tool), 0700); err != nil {
					t.Fatal(err)
				}
				put(t, filepath.Join(f.repo, ".git", "info", "exclude"), ".smith/\n")
				put(t, tool, "original")
				f.invoke(t, 3, "", "run", "--headless", f.story)
				r := f.load(t)
				exit := 1
				switch change {
				case "edits":
					put(t, filepath.Join(r.Candidate, "README.md"), "diverged")
				case "index":
					command(t, r.Candidate, "git", "update-index", "--assume-unchanged", "Makefile")
				case "tool":
					put(t, tool, "changed")
				case "missing":
					command(t, f.repo, "git", "worktree", "remove", "--force", r.Candidate)
				case "journal":
					if err := os.Remove(filepath.Join(filepath.Dir(f.report), "events.db")); err != nil {
						t.Fatal(err)
					}
				case "state", "expired":
					if change == "expired" {
						r.ActiveElapsed = 30 * time.Minute
						exit = 124
					} else {
						r.Progress.Iteration++
					}
					data, err := json.Marshal(r)
					if err != nil {
						t.Fatal(err)
					}
					put(t, f.report, string(data))
				}
				f.invoke(t, exit, "", "resume", f.id, "--question", "1", "--answer", "milliseconds")
				if got := f.load(t); len(got.Attempts) != 2 || got.Clarifications[0].Answer != "" || got.Review != nil {
					t.Fatalf("resume after %s got %+v, want a stop before dispatch or answer consumption", change, got)
				}
			})
		}
	})
	t.Run("issue", func(t *testing.T) {
		f := setup(t, "units answered docs approve", literal)
		put(t, filepath.Join(filepath.Dir(f.repo), "mode"), "issue-local")
		if err := os.WriteFile(filepath.Join(base, "gh"), read(t, "testdata/delivery/gh"), 0700); err != nil {
			t.Fatal(err)
		}
		const issue = "https://github.com/Sagoito/smith/issues/2"
		f.invoke(t, 3, "ignored\n", "run", "--headless", issue)
		before := read(t, f.report)
		calls := read(t, f.log)
		for _, change := range []string{"repository", "publisher", "login", "origin"} {
			t.Run(change, func(t *testing.T) {
				switch change {
				case "repository":
					t.Setenv("SMITH_REPOSITORY", "Example-Team/notes")
					t.Setenv("SMITH_PUBLISHER", "release-bot")
				case "publisher":
					t.Setenv("SMITH_PUBLISHER", "someone-else")
				case "login":
					marker := filepath.Join(filepath.Dir(f.repo), "switched")
					put(t, marker, "changed")
					t.Cleanup(func() { _ = os.Remove(marker) })
				case "origin":
					command(t, f.repo, "git", "remote", "add", "origin", "https://github.com/other/project.git")
					t.Cleanup(func() { command(t, f.repo, "git", "remote", "remove", "origin") })
				}
				f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
				if !bytes.Equal(before, read(t, f.report)) || !bytes.Equal(calls, read(t, f.log)) {
					t.Fatalf("resume after %s change consumed the pause or dispatched a model", change)
				}
			})
		}
		if r := f.load(t); r.IssueURL != issue || r.Delivery != nil || r.Outcome != "needs_clarification" {
			t.Fatalf("run --headless %s got URL %q, delivery %v, outcome %q, want same URL, nil delivery and needs_clarification", issue, r.IssueURL, r.Delivery, r.Outcome)
		}
		put(t, filepath.Join(filepath.Dir(f.repo), "edited"), "changed")
		f.invoke(t, 0, "milliseconds\n", "resume", f.id, "--interactive")
		if r := f.load(t); r.Outcome != "completed" || len(r.Clarifications) != 1 || r.Clarifications[0].Answer != "milliseconds" || r.Delivery != nil {
			t.Fatalf("resume --interactive got %q, answers %v, delivery %v, want completed, milliseconds and nil delivery", r.Outcome, r.Clarifications, r.Delivery)
		}
	})
	t.Run("headless", func(t *testing.T) {
		f := setup(t, "units answered wrong resumed-retry units-review", literal)
		f.invoke(t, 3, "ignored\n", "run", f.story, "--headless")
		if f.load(t).Candidate != "" || f.load(t).Outcome != "needs_clarification" || command(t, f.repo, "git", "status", "--porcelain") != "" {
			t.Fatal("pause")
		}
		if !strings.Contains(f.invoke(t, 0, "", "show", f.id), "Milliseconds or seconds?") {
			t.Fatal("show")
		}
		if err := os.Remove(f.story); err != nil {
			t.Fatal(err)
		}
		t.Setenv("SMITH_ASSESS_MODEL", "different")
		t.Setenv("SMITH_IMPLEMENT_MODEL", "different")
		t.Setenv("SMITH_REVIEW_MODEL", "different")
		f.invoke(t, 0, "", "resume", f.id, "--answer", "milliseconds")
		r := f.load(t)
		if r.Outcome != "completed" || len(r.Attempts) != 5 || len(r.Evidence) != 1 {
			t.Fatal(r)
		}
		if strings.Count(command(t, f.repo, "git", "worktree", "list", "--porcelain"), "worktree ") != 2 || command(t, f.repo, "git", "status", "--porcelain") != "" {
			t.Fatal("worktree reuse or isolation failed")
		}
		before := read(t, f.report)
		f.invoke(t, 1, "", "resume", f.id, "--answer", "seconds")
		if !bytes.Equal(before, read(t, f.report)) {
			t.Fatal("replayed run")
		}
		if string(read(t, f.log)) != "original-read read-only\noriginal-read read-only\noriginal-edit workspace-write\noriginal-edit workspace-write\noriginal-review read-only\n" {
			t.Fatal("assignments changed")
		}
	})
	t.Run("units", func(t *testing.T) {
		f := setup(t, "units resolved second-edit reject", literal)
		f.story, _ = filepath.Abs("testdata/stories/units.md")
		f.invoke(t, 3, "", "run", "--headless", f.story)
		f.invoke(t, 1, "", "resume", f.id, "--answer", "seconds")
		if f.load(t).Outcome != "needs_review" || string(read(t, filepath.Join(f.load(t).Candidate, "README.md"))) != "seconds" || string(read(t, filepath.Join(f.repo, "README.md"))) != "initial" {
			t.Fatal("wrong unit or status")
		}
	})
	t.Run("interactive", func(t *testing.T) {
		f := setup(t, "units format answered multi-edit units-review", literal)
		out := f.invoke(t, 0, "milliseconds\ntwo\n", "run", "--interactive", f.story)
		if strings.Count(out, "Milliseconds or seconds?") != 1 || strings.Count(out, "How many decimals?") != 1 {
			t.Fatal(out)
		}
	})
	t.Run("EOF and stale", func(t *testing.T) {
		f := setup(t, "units format answered multi-edit units-review", literal)
		f.invoke(t, 3, "", "run", "--interactive", f.story)
		before := read(t, f.report)
		f.invoke(t, 3, " \n", "resume", f.id, "--interactive")
		f.invoke(t, 2, "", "resume", f.id, "--answer", " ")
		if !bytes.Equal(before, read(t, f.report)) {
			t.Fatal("blank consumed pause")
		}
		f.invoke(t, 3, "", "resume", f.id, "--answer", "milliseconds")
		f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
		f.invoke(t, 0, "", "resume", f.id, "--question", "2", "--answer", "two")
	})
	t.Run("checkout", func(t *testing.T) {
		f := setup(t, "units answered units-edit units-review", literal)
		f.invoke(t, 3, "", "run", f.story)
		before := read(t, f.report)
		reject := func() {
			f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
			if !bytes.Equal(before, read(t, f.report)) {
				t.Fatal("lost paused state")
			}
		}
		other := *f
		other.repo = filepath.Join(t.TempDir(), "other")
		command(t, f.repo, "git", "clone", "-q", "--no-local", f.repo, other.repo)
		other.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
		put(t, filepath.Join(f.repo, "dirty"), "x")
		reject()
		if err := os.Remove(filepath.Join(f.repo, "dirty")); err != nil {
			t.Fatal(err)
		}
		orig := strings.TrimSpace(command(t, f.repo, "git", "branch", "--show-current"))
		command(t, f.repo, "git", "switch", "-c", "other")
		reject()
		command(t, f.repo, "git", "switch", orig)
		f.invoke(t, 0, "", "resume", f.id, "--answer", "milliseconds")
	})
	t.Run("decline after clarification", func(t *testing.T) {
		f := setup(t, "units decline", literal)
		f.invoke(t, 3, "", "run", f.story)
		f.invoke(t, 4, "milliseconds\n", "resume", f.id, "--interactive")
		r := f.load(t)
		if r.Outcome != "declined" || len(r.Attempts) != 2 || r.NextAction != "Start with onboarding." || command(t, f.repo, "git", "status", "--porcelain") != "" {
			t.Fatal("expected a smaller proposal without implementation")
		}
	})
	t.Run("repeat", func(t *testing.T) {
		f := setup(t, "units units", literal)
		f.invoke(t, 3, "", "run", f.story)
		f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
		if f.load(t).Outcome != "needs_review" || len(f.load(t).Attempts) != 2 {
			t.Fatal("loop")
		}
	})
	t.Run("time budget", func(t *testing.T) {
		f := setup(t, "units format answered multi-edit units-review", literal)
		f.invoke(t, 3, "", "run", f.story)
		r1 := f.load(t)
		if !r1.Deadline.IsZero() || r1.ActiveElapsed <= 0 {
			t.Fatal(r1)
		}
		time.Sleep(125 * time.Millisecond)
		f.invoke(t, 3, "", "resume", f.id, "--answer", "milliseconds")
		r2 := f.load(t)
		if !r2.Deadline.IsZero() || r2.ActiveElapsed <= r1.ActiveElapsed {
			t.Fatal(r2)
		}
		time.Sleep(125 * time.Millisecond)
		before := time.Now()
		f.invoke(t, 0, "", "resume", f.id, "--answer", "two", "--question", "2")
		r3 := f.load(t)
		if r3.ActiveElapsed <= r2.ActiveElapsed || time.Since(r3.Start)-r3.ActiveElapsed < 240*time.Millisecond ||
			r3.Deadline.Before(before.Add(30*time.Minute-r2.ActiveElapsed)) || r3.Deadline.After(time.Now().Add(30*time.Minute-r2.ActiveElapsed)) {
			t.Fatal(r1.ActiveElapsed, r2.ActiveElapsed, r3)
		}
	})
	t.Run("instruction version changed", func(t *testing.T) {
		f := setup(t, "units", literal)
		f.invoke(t, 3, "", "run", f.story)
		r := f.load(t)
		if r.InstructionVersion == "" {
			t.Fatal("missing instruction version")
		}
		calls := read(t, f.log)
		r.InstructionVersion = "other-build"
		before, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		put(t, f.report, string(before))
		out := f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
		if !strings.Contains(out, "original Smith binary") || !bytes.Equal(before, read(t, f.report)) || !bytes.Equal(calls, read(t, f.log)) {
			t.Fatal("version mismatch must preserve the pause and skip dispatch")
		}
	})
	t.Run("corrupt", func(t *testing.T) {
		f := setup(t, "units", literal)
		f.invoke(t, 3, "", "run", f.story)
		put(t, f.report, "{")
		f.invoke(t, 1, "", "resume", f.id, "--answer", "seconds")
		if string(read(t, f.report)) != "{" {
			t.Fatal("overwritten")
		}
		f.invoke(t, 2, "", "show", "../invalid")
	})
	t.Run("changed commit", func(t *testing.T) {
		f := setup(t, "units", literal)
		f.invoke(t, 3, "", "run", f.story)
		old := read(t, f.report)
		command(t, f.repo, "git", "-c", "user.name=Tests", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "new base")
		f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
		if !bytes.Equal(old, read(t, f.report)) {
			t.Fatal("lost paused state")
		}
	})
	t.Run("expired", func(t *testing.T) {
		f := setup(t, "units", literal)
		f.invoke(t, 3, "", "run", f.story)
		r := f.load(t)
		r.ActiveElapsed = 30 * time.Minute
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		put(t, f.report, string(b))
		f.invoke(t, 124, "", "resume", f.id, "--answer", "milliseconds")
		if r := f.load(t); r.Outcome != "timed_out" || len(r.Attempts) != 1 || strings.Contains(r.NextAction, "smith resume") {
			t.Fatal("reset budget")
		}
	})
	t.Run("race", func(t *testing.T) {
		f := setup(t, "units answered sleep", literal)
		f.invoke(t, 3, "", "run", f.story)
		c := exec.Command(bin, "resume", f.id, "--answer", "milliseconds")
		c.Dir = f.repo
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Process.Signal(os.Interrupt); _ = c.Wait() }()
		for i := 0; i < 200 && bytes.Count(read(t, f.log), []byte("\n")) < 3; i++ {
			time.Sleep(10 * time.Millisecond)
		}
		f.invoke(t, 1, "", "resume", f.id, "--answer", "milliseconds")
		if bytes.Count(read(t, f.log), []byte("\n")) != 3 {
			t.Fatal("expected exactly one write invocation")
		}
	})
}
