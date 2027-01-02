package orchestrator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"smith/internal/runtime"
	"smith/internal/sandbox"
	"smith/internal/session"
)

type countingRuntime struct{ calls int }

type fullWorkspace struct{ sandbox.Workspace }

func (fullWorkspace) Capacity(string) error { return errors.New("insufficient free space") }

func (r *countingRuntime) RunStep(context.Context, string, string, string, string, string) (runtime.Result, error) {
	r.calls++
	return runtime.Result{Decision: "declined", Reason: "Too broad", Proposal: "Use a smaller story."}, nil
}

func TestConfigBeforeAssessment(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	home, repo := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home+":"+os.Getenv("PATH"))
	t.Chdir(repo)
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(text), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(home, "codex"), "#!/bin/sh\n[ \"$1\" = sandbox ] || exit 1\nshift 4\nexec \"$@\"\n")
	story := filepath.Join(home, "story.md")
	write(story, "Update docs\n## Acceptance criteria\n- README.md contains \"Go\"")
	command := func(args ...string) {
		t.Helper()
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	command("init", "-q", "-b", "main")
	command("-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "--allow-empty", "-qm", "base")
	model := &countingRuntime{}
	engine := localEngine()
	engine.Runtime = model
	report, err := engine.Start(t.Context(), story, false)
	if err != nil || report.Outcome != "failed" || !strings.Contains(report.Reason, "smith.yaml") || model.calls != 0 {
		t.Fatalf("missing configuration: report %+v, calls %d, error %v", report, model.calls, err)
	}
	const valid = "version: 1\nbaseline: [[make, verify]]\nverify: [[make, verify]]\n"
	for _, tc := range []struct{ name, config, want string }{
		{"empty", "", "document"},
		{"malformed", "version: [PRIVATE", "YAML"},
		{"duplicate", valid + "version: 1\n", "duplicate"},
		{"unknown", valid + "token: PRIVATE\n", "unknown"},
		{"unsupported", strings.Replace(valid, "version: 1", "version: 2", 1), "version"},
		{"string version", strings.Replace(valid, "version: 1", "version: '1'", 1), "version"},
		{"missing baseline", "version: 1\nverify: [[make, verify]]\n", "baseline"},
		{"empty baseline", strings.Replace(valid, "baseline: [[make, verify]]", "baseline: []", 1), "baseline"},
		{"empty verify", strings.Replace(valid, "verify: [[make, verify]]", "verify: []", 1), "verify"},
		{"multiple", valid + "---\n" + valid, "document"},
		{"anchor", valid + "setup: &steps []\n", "anchor"},
		{"tag", valid + "setup: !!seq []\n", "tag"},
		{"non-specific tag", valid + "setup: ! []\n", "tag"},
		{"CR tag", strings.ReplaceAll(valid+"setup: ! []\n", "\n", "\r"), "tag"},
		{"BOM tag", "\ufeff{version: 1, baseline: [[make, verify]], verify: [[make, verify]], setup: ! []}", "tag"},
		{"oversized", valid + strings.Repeat(" ", 65537-len(valid)), "64 KiB"},
		{"merge", valid + "<<: {}\n", "merge"},
		{"bad command", valid + "setup: [\"go mod download\"]\n", "setup[1]"},
		{"path", valid + "setup: [[../prepare]]\n", "setup[1]"},
		{"null", valid + "setup: null\n", "setup"},
		{"empty argument", valid + "setup: [[make, '']]\n", "setup[1]"},
		{"non-string argument", valid + "setup: [[make, 1]]\n", "setup[1]"},
		{"NUL", valid + "setup: [[make, \"tools\\0\"]]\n", "setup[1]"},
		{"unknown knowledge field", valid + "knowledge: {permissions: []}\n", "unknown"},
		{"weak gate", strings.Replace(valid, "verify: [[make, verify]]", "verify: [[make, test]]", 1), "verify[1]"},
		{"missing final gate", strings.Replace(valid, "verify: [[make, verify]]", "verify: [[make, test], [make, test]]", 1), "verify[2]"},
		{"unapproved target", strings.Replace(valid, "verify: [[make, verify]]", "verify: [[make, other], [make, verify]]", 1), "verify[1]"},
		{"unapproved tool", valid + "knowledge: {mcp: [{server: handbook, tool: read_page, resources: [runbooks/build], roles: [assessor]}]}\n", "knowledge.mcp"},
		{"unknown skill", valid + "knowledge: {skills: [{name: other, roles: [engineer]}]}\n", "knowledge.skills"},
		{"missing skill", valid + "knowledge: {skills: [{name: code-review, roles: [reviewer]}]}\n", "skills/code-review/SKILL.md"},
		{"duplicate skill", valid + "knowledge: {skills: [{name: code-review, roles: [reviewer]}, {name: code-review, roles: [reviewer]}]}\n", "knowledge.skills"},
		{"wrong role", valid + "knowledge: {skills: [{name: code-review, roles: [engineer]}]}\n", "knowledge.skills"},
		{"repeated role", valid + "knowledge: {skills: [{name: code-review, roles: [reviewer, reviewer]}]}\n", "knowledge.skills"},
		{"unknown skill field", valid + "knowledge: {skills: [{name: code-review, roles: [reviewer], path: other}]}\n", "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write("smith.yaml", tc.config)
			command("add", "smith.yaml")
			command("-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", tc.name)
			r, err := engine.Start(t.Context(), story, false)
			if err != nil {
				t.Fatal(err)
			}
			if r.Outcome != "failed" || model.calls != 0 || !strings.Contains(r.Reason, tc.want) || strings.Contains(r.Reason, "PRIVATE") {
				t.Fatalf("got %s, %q, %d model calls, want %q before assessment", r.Outcome, r.Reason, model.calls, tc.want)
			}
		})
	}
	if err := os.Remove("smith.yaml"); err != nil {
		t.Fatal(err)
	}
	write("other.yaml", valid)
	if err := os.Symlink("other.yaml", "smith.yaml"); err != nil {
		t.Fatal(err)
	}
	command("add", "smith.yaml", "other.yaml")
	command("-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "symlink")
	report, err = engine.Start(t.Context(), story, false)
	if err != nil || report.Outcome != "failed" || !strings.Contains(report.Reason, "regular file") || model.calls != 0 {
		t.Fatalf("symlink: report %+v, calls %d, error %v", report, model.calls, err)
	}
	if err := os.Remove("smith.yaml"); err != nil {
		t.Fatal(err)
	}
	write("smith.yaml", strings.Replace(valid, "verify: [[make, verify]]", "verify: [[make, test]]", 1))
	command("add", "smith.yaml")
	command("-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "weak gate")
	command("update-index", "--assume-unchanged", "smith.yaml")
	write("smith.yaml", valid)
	// A valid-looking worktree file must never mask the invalid pinned blob.
	root, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	queued, err := engine.Queue(t.Context(), root, Request{Repo: "Sagoito/smith", Prompt: "Update docs"})
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Wake(t.Context(), queued.ID); err != nil {
		t.Fatal(err)
	}
	report, err = session.Show(queued.ID)
	if err != nil {
		t.Fatal(err)
	}
	if report.Outcome != "failed" || !strings.Contains(report.Reason, "verify[1]") || model.calls != 0 || len(report.Delivery.Cycles) != 0 {
		t.Fatalf("override: got %s, %q and %d model calls", report.Outcome, report.Reason, model.calls)
	}
	command("update-index", "--no-assume-unchanged", "smith.yaml")
	if err := os.MkdirAll("skills/code-review", 0700); err != nil {
		t.Fatal(err)
	}
	write("skills/code-review/SKILL.md", "Review the proposed change.")
	write("Makefile", "verify:\n\t@true\n")
	approved := valid + "knowledge: {skills: [{name: code-review, roles: [reviewer]}]}\n"
	write("smith.yaml", approved+strings.Repeat(" ", 65536-len(approved)))
	command("add", "smith.yaml", "skills/code-review/SKILL.md", "Makefile")
	command("-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "valid")
	full := engine
	full.Sandbox = fullWorkspace{engine.Sandbox}
	report, err = full.Start(t.Context(), story, false)
	if err != nil || report.Outcome != "failed" || !strings.Contains(report.Reason, "capacity") || model.calls != 0 || report.Baseline != nil {
		t.Fatalf("capacity failure: report %+v, calls %d, error %v", report, model.calls, err)
	}
	report, err = engine.Start(t.Context(), story, false)
	if err != nil || report.Outcome != "declined" || model.calls != 1 {
		t.Fatalf("valid configuration: report %+v, calls %d, error %v", report, model.calls, err)
	}
}
