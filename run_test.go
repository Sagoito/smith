package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	workflow "smith/internal/run"
	"strings"
	"syscall"
	"testing"
	"time"
)

func command(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	c := exec.Command(name, args...)
	c.Dir = dir
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%v %v %s", args, err, b)
	}
	return string(b)
}

type scenario struct {
	story, steps string
	exit         int
	outcome      string
}

func TestRun(t *testing.T) {
	commandCache := strings.TrimSpace(command(t, ".", "go", "env", "GOCACHE"))
	base := t.TempDir()
	smith := filepath.Join(base, "smith")
	command(t, ".", "go", "build", "-o", smith, ".")
	command(t, ".", "go", "build", "-o", filepath.Join(base, "codex"), "./testdata/fake-codex")
	t.Setenv("PATH", base+":"+os.Getenv("PATH"))
	for _, key := range []string{"SMITH_MODEL", "SMITH_ASSESS_MODEL", "SMITH_IMPLEMENT_MODEL"} {
		t.Setenv(key, "")
	}
	cases := []scenario{
		{"help", "assess duplicate duplicate duplicate duplicate", 1, "failed"},
		{"help", "assess broken broken broken broken", 1, "failed"},
		{"help", "assess wrong wrong wrong wrong", 1, "failed"},
		{"docs", "assess wrong retry", 0, "completed"},
		{"docs", "assess sleep", 130, "interrupted"},
		{"docs", "assess fail", 1, "failed"},
		{"docs", "bad", 1, "failed"},
		{"subjective", "assess docs", 1, "needs_review"},
		{"help", "assess help", 0, "completed"},
		{"docs", "assess docs", 0, "completed"},
		{"docs", "assess unrelated", 1, "needs_review"},
		{"docs", "assess additional", 0, "completed"},
		{"docs", "assess weak", 1, "needs_review"},
		{"empty", "", 2, ""},
		{"retention", "clarify", 3, "needs_clarification"},
		{"oversized", "decline", 4, "declined"},
	}
	for _, s := range cases {
		t.Run(s.story+"-"+s.steps, func(t *testing.T) {
			tmp := t.TempDir()
			repo := filepath.Join(tmp, "repo")
			command(t, tmp, "git", "init", "-q", repo)
			for file, body := range map[string]string{"Makefile": "verify:\n\t@true\n", "README.md": "hello", "go.mod": "module demo\n\ngo 1.24\n", "main.go": `package main
import "fmt"
func main(){fmt.Println("Usage: smith doctor")}`} {
				if err := os.WriteFile(filepath.Join(repo, file), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if s.steps == "assess unrelated" || s.steps == "assess additional" {
				if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("Example: Install Go first"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			command(t, repo, "git", "add", ".")
			command(t, repo, "git", "-c", "user.name=Tests", "-c", "user.email=test@example.org", "commit", "-qm", "fixture")
			story, err := filepath.Abs("testdata/stories/" + s.story + ".md")
			if err != nil {
				t.Fatal(err)
			}
			if s.story == "empty" {
				story = filepath.Join(tmp, "empty")
				if err = os.WriteFile(story, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			log := filepath.Join(tmp, "calls")
			t.Setenv("FAKE_LOG", log)
			t.Setenv("FAKE_STEPS", s.steps)
			t.Setenv("GOCACHE", commandCache)
			t.Setenv("HOME", tmp)
			t.Setenv("XDG_CONFIG_HOME", tmp)
			c := exec.Command(smith, "run", story)
			c.Dir = repo
			if s.steps == "assess wrong retry" {
				t.Setenv("SMITH_ASSESS_MODEL", "triage")
				t.Setenv("SMITH_IMPLEMENT_MODEL", "edit")
			}
			var buf bytes.Buffer
			c.Stdout = &buf
			c.Stderr = &buf
			if err = c.Start(); err != nil {
				t.Fatal(err)
			}
			if s.steps == "assess sleep" {
				for i := 0; i < 200; i++ {
					b, _ := os.ReadFile(filepath.Join(repo, "README.md"))
					if string(b) == "Install Go first" {
						break
					}
					time.Sleep(10 * time.Millisecond)
				}
				if err = c.Process.Signal(syscall.SIGINT); err != nil {
					t.Fatal(err)
				}
			}
			err = c.Wait()
			out := buf.Bytes()
			var exit *exec.ExitError
			if err != nil && !errors.As(err, &exit) {
				t.Fatal(err)
			}
			if c.ProcessState.ExitCode() != s.exit {
				t.Fatalf("expected %d, got %v %s", s.exit, err, out)
			}
			calls, _ := os.ReadFile(log)
			if len(strings.Fields(s.steps)) != strings.Count(string(calls), "\n") {
				t.Fatalf("calls %s", calls)
			}
			if s.exit >= 2 && s.exit <= 4 && command(t, repo, "git", "status", "--porcelain") != "" {
				t.Fatal("unexpected changes")
			}
			if s.exit == 2 {
				return
			}
			_, path, ok := strings.Cut(string(out), "Report: ")
			if !ok {
				t.Fatal(string(out))
			}
			data, err := os.ReadFile(strings.TrimSpace(path))
			if err != nil {
				t.Fatal(err)
			}
			var r workflow.Report
			if json.Unmarshal(data, &r) != nil || r.Outcome != s.outcome {
				t.Fatalf("%s", data)
			}
			if s.exit == 0 && (len(r.Evidence) == 0 || len(r.ChangedPaths) == 0 || r.BaseCommit != strings.TrimSpace(command(t, repo, "git", "rev-parse", "HEAD"))) {
				t.Fatal("missing proof or changed HEAD")
			}
			if _, err := os.Stat(filepath.Join(repo, "unsafe")); !os.IsNotExist(err) {
				t.Fatal("executed proposed replacement")
			}
			if s.steps == "assess wrong retry" && string(calls) != "triage read-only\nedit workspace-write\nedit workspace-write\n" {
				t.Fatal(string(calls))
			}
			if s.steps == "assess help" && string(calls) != "gpt-6-luna read-only\ngpt-6.2-sol workspace-write\n" {
				t.Fatal(string(calls))
			}
			if len(r.Attempts) != len(strings.Fields(s.steps)) {
				t.Fatal("attempt count")
			}
			for _, a := range r.Attempts {
				if a.Tokens != nil || a.EstimatedCost != nil {
					t.Fatal(a)
				}
			}
			if s.exit == 130 && len(r.ChangedPaths) == 0 {
				t.Fatal("missing interrupted work")
			}
			if s.exit != 0 && r.NextAction == "" {
				t.Error("missing next action")
			}
		})
	}
}
