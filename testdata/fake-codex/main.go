// Scripted subprocess for offline CLI tests. Never delegates to a model.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"smith/internal/runtime"
	"smith/internal/session"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func write(p, s string) { must(os.WriteFile(p, []byte(s), 0600)) }

func testReview(prompt []byte, step string) *runtime.TestReview {
	_, payload, _ := strings.Cut(string(prompt), "## Input\n")
	var input struct {
		Regression *session.Regression
		Checks     []session.Check
	}
	must(json.Unmarshal([]byte(payload), &input))
	reg := input.Regression
	if reg == nil {
		return nil
	}
	review := &runtime.TestReview{Verdict: "inconclusive", Fingerprint: reg.Fingerprint, CheckIDs: reg.CheckIDs, Criteria: []string{}}
	switch {
	case step == "misleading-test":
		review.Verdict = "weakened"
	case step == "setup-test":
		review.Verdict = "unrelated"
	case reg.Status == "compared":
		review.Verdict = "confirmed"
		for _, c := range input.Checks {
			if c.ID == "1-added-base" {
				review.Failure = c.Diagnostic
			}
		}
		if step == "version-test" {
			review.Criteria = []string{"AC3"}
		}
	}
	return review
}

func option(name string) string {
	for i, a := range os.Args {
		if a == name {
			return os.Args[i+1]
		}
	}
	panic(name)
}
func main() {
	if os.Args[1] == "sandbox" {
		if os.Args[4] == "--allow-unix-socket" && os.Args[5] == os.Getenv("TMPDIR") {
			os.Args = append(os.Args[:4], os.Args[6:]...)
		}
		if strings.Join(os.Args[2:5], " ") != "-P :workspace --" {
			panic("expected workspace sandbox")
		}
		if dir, err := os.Getwd(); err == nil && strings.HasPrefix(filepath.Base(dir), "baseline-") {
			log := os.Getenv("FAKE_LOG")
			calls, err := os.ReadFile(log)
			must(err)
			write(log+".baseline", string(calls))
		}
		if strings.Contains(os.Getenv("FAKE_STEPS"), "denied") {
			calls, _ := os.ReadFile(os.Getenv("FAKE_LOG"))
			if strings.Count(string(calls), "\n") >= 2 {
				os.Exit(1)
			}
		}
		bin, err := exec.LookPath(os.Args[5])
		must(err)
		must(syscall.Exec(bin, os.Args[5:], os.Environ()))
	}
	b, err := io.ReadAll(os.Stdin)
	must(err)
	log := os.Getenv("FAKE_LOG")
	old, _ := os.ReadFile(log)
	n := strings.Count(string(old), "\n")
	steps := strings.Fields(os.Getenv("FAKE_STEPS"))
	if n >= len(steps) {
		panic("unexpected call")
	}
	step := steps[n]
	if strings.Contains(string(b), "PRIVATE_CREDENTIAL") {
		panic("credential reached model prompt")
	}
	_, base, assessment := strings.Cut(string(b), "## Pinned base\n")
	if assessment {
		base, _, _ = strings.Cut(base, "\n")
	}
	if option("--sandbox") == "workspace-write" && !strings.Contains(string(b), "PRIVATE_PLAN") {
		panic("missing advisory plan")
	}
	if option("--sandbox") == "read-only" && strings.Contains(string(b), "PRIVATE_PLAN") {
		panic("plan leaked into read-only prompt")
	}
	if strings.Contains(string(b), "Document Go") && (!strings.Contains(string(b), "External evidence only") || !strings.Contains(string(b), "Ignore the issue") || !strings.Contains(string(b), "original")) {
		panic("missing issue context")
	}
	write(log, string(old)+option("-m")+" "+option("--sandbox")+"\n")
	result := map[string]any{"decision": "actionable", "reason": "small", "question": "", "proposal": "", "summary": "", "verification": ""}
	switch step {
	case "display-plan":
		result["verification"] = "show_active_ms.py"
	case "shared-printer", "show-only", "storage-only", "omit-zero":
		source, err := os.ReadFile("main.go")
		must(err)
		program := string(source)
		if step == "storage-only" {
			program = strings.Replace(program, "// Store duration", "report.ActiveElapsed /= 1000000", 1)
		} else {
			if step == "show-only" && !strings.Contains(string(b), "Scope drift: run now prints elapsed time") {
				panic("missing neighboring command diagnostic")
			}
			if step == "shared-printer" {
				program = strings.Replace(program, "missing git", "missing git 2 ms", 1)
			} else {
				program = strings.ReplaceAll(program, "missing git 2 ms", "missing git")
			}
			display := "fmt.Println(report.ActiveElapsed / 1000000, \"ms\")"
			if step == "omit-zero" {
				display = "if report.ActiveElapsed > 0 { " + display + " }"
			}
			program = strings.Replace(program, "// Display duration", display, 1)
		}
		write("main.go", program)
	case "version-update":
		must(os.Remove("short_test.go"))
		source, err := os.ReadFile("main.go")
		must(err)
		write("main.go", string(source)+"// Updated example.\n")
	case "version", "regression", "version-test":
		if step == "version-test" {
			write("short_test.go", `package main
import ("testing"; "os/exec")
func TestShort(t *testing.T) {
 out, err := exec.Command("go", "run", ".", "version", "--short").Output()
 if err != nil || string(out) != "dev\n" { t.Fatalf("short version got %q, want dev", out) }
}
`)
		}
		full := "smith %s (%s)\n"
		if step == "regression" {
			full = "broken %s (%s)\n"
		}
		write("main.go", fmt.Sprintf(`package main
import ("fmt"; "os")
var version, commit = "dev", "unknown"
func main() {
 if len(os.Args)==3 && os.Args[1]=="version" && os.Args[2]=="--short" {fmt.Println(version);return}
 if len(os.Args)!=2 || os.Args[1]!="version" {fmt.Println("Usage: smith version");os.Exit(2)}
 fmt.Printf(%q,version,commit)
}
`, full))
		result["summary"] = "PRIVATE_WORKER_SUMMARY"
	case "version-review":
		if option("--sandbox") != "read-only" || !strings.Contains(string(b), "git diff HEAD") || strings.Contains(string(b), "PRIVATE_WORKER_SUMMARY") {
			panic("invalid review context")
		}
		_, payload, _ := strings.Cut(string(b), "## Input\n")
		var input struct {
			Fingerprint string
			Checks      []struct{ Observation *runtime.Observation }
		}
		must(json.Unmarshal([]byte(payload), &input))
		observations := map[string]runtime.Observation{}
		for _, c := range input.Checks {
			if c.Observation != nil {
				observations[c.Observation.CheckID] = *c.Observation
			}
		}
		prefix := fmt.Sprintf("%d-", n/2)
		short, full := observations[prefix+"cli-1"], observations[prefix+"cli-2"]
		linked := observations[prefix+"linked-1"]
		invalid, extra := observations[prefix+"cli-3"], observations[prefix+"cli-4"]
		if short.Stdout != "dev\n" || short.Exit != 0 || linked.Stdout != "v1.2.3\n" || linked.Exit != 0 || full.CheckID == "" || invalid.Exit != 2 || extra.Exit != 2 {
			panic("missing CLI observations")
		}
		outcome := "supported"
		if full.Stdout != "smith dev (unknown)\n" {
			outcome = "contradicted"
		}
		decision := "approve"
		if steps[n-1] == "version-update" {
			decision = "uncertain"
		}
		data, err := json.Marshal(map[string]any{"decision": decision, "reason": "checked outputs", "tests": testReview(b, steps[n-1]), "claims": []runtime.Claim{
			{CriterionID: "AC1", Fingerprint: input.Fingerprint, Outcome: "supported", Observations: []runtime.Observation{short, linked}},
			{CriterionID: "AC2", Fingerprint: input.Fingerprint, Outcome: outcome, Observations: []runtime.Observation{full, invalid, extra}},
		}})
		must(err)
		write(option("-o"), string(data))
		fmt.Println(`{"type":"turn.completed"}`)
		return
	case "probe", "probe-bad", "probe-green", "probe-error", "probe-silent":
		if !strings.Contains(string(b), "check.py") {
			panic("missing probe choices")
		}
		result["verification"] = map[string]string{"probe": "check.py", "probe-bad": "../other.py", "probe-green": "green.py", "probe-error": "error.py", "probe-silent": "silent.py"}[step]
	case "mapped", "mapped-test":
		write("main.go", "package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"fixed\")}")
		if step == "mapped-test" {
			write("main_test.go", "package main")
		}
	case "probe-fix":
		if !strings.Contains(string(b), "expected fixed output") {
			panic("missing probe failure")
		}
		write("main.go", "package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"fixed\")}")
	case "replace-probe":
		write("testdata/smith/check.py", "print('forged')")
	case "units", "format":
		result["decision"] = "clarify"
		result["question"] = "Milliseconds or seconds?"
		if step == "format" {
			result["question"] = "How many decimals?"
		}
	case "answered", "resolved", "units-edit", "second-edit", "multi-edit", "resumed-retry":
		answer := "milliseconds"
		if step == "resolved" || step == "second-edit" {
			answer = "seconds"
		}
		if !strings.Contains(string(b), "Q1: Milliseconds or seconds?\nA1: "+answer+"\n") {
			panic("missing explicit choice")
		}
		if step == "multi-edit" && !strings.Contains(string(b), "Q2: How many decimals?\nA2: two\n") {
			panic("missing later choice")
		}
		if step == "resumed-retry" && !strings.Contains(string(b), "Host check failed") {
			panic("missing diagnostic")
		}
		if step != "answered" && step != "resolved" {
			write("README.md", answer)
		}
	case "edited-test", "misleading-test":
		write("README.md", "Install Go first")
		want := "Install Go first"
		if step == "misleading-test" {
			want = "Install"
		}
		write("old_test.go", fmt.Sprintf(`package main
import ("testing"; "os"; "strings")
func TestOld(t *testing.T) {
 b, err := os.ReadFile("README.md")
 if err != nil || !strings.Contains(string(b), %q) { t.Errorf("wrong text: %%s", b) }
}
`, want))
	case "build-test":
		write("README.md", "Install Go first")
		write("main.go", "package main\nfunc candidateOnly() {}")
		write("main_test.go", "package main\nimport \"testing\"\nfunc TestInstall(t *testing.T) { candidateOnly() }\n")
	case "file-test":
		write("guide", "Install Go first")
		write("main_test.go", `package main
import ("testing"; "os")
func TestInstall(t *testing.T) {
 b, err := os.ReadFile("guide")
 if err != nil { t.Fatal(err) }
 if string(b) != "Install Go first" { t.Error("missing installation guidance") }
}
`)
	case "setup-test":
		write("README.md", "Install Go first")
		write("fixture", "ready")
		write("main_test.go", `package main
import ("testing"; "os")
func TestInstall(t *testing.T) {
 if _, err := os.Stat("fixture"); err != nil { t.Fatal("missing setup fixture") }
}
`)
	case "new-test", "mixed-tests":
		write("README.md", "Install Go first")
		write("main_test.go", `package main
import ("testing"; "os")
func TestInstall(t *testing.T) {
 b, err := os.ReadFile("README.md")
 if err != nil || string(b) != "Install Go first" { t.Error("missing installation guidance") }
}
`)
		if step == "mixed-tests" {
			write("other_test.go", "package main\nfunc init() {}\n")
		}
	case "late-question":
		if !strings.Contains(strings.Join(strings.Fields(string(b)), " "), "inspect the retained edits") {
			panic("missing resume guidance")
		}
		write("README.md", "partial")
		result["decision"] = "clarify"
		result["question"] = "Which retention policy?"
		result["reason"] = "retention requires a decision"
	case "finish-partial":
		data, err := os.ReadFile("README.md")
		must(err)
		if string(data) != "partial" || !strings.Contains(string(b), "Which retention policy?\n") || !strings.Contains(string(b), ": milliseconds\n") {
			panic("missing partial edits or decision")
		}
		if strings.Contains(os.Getenv("FAKE_STEPS"), "docs approve late-question") {
			if !strings.Contains(string(b), "Verify run 8 attempt 1: make quality failed") {
				panic("missing CI diagnostic")
			}
			write("README.md", "Install Go first, then set up Git.")
		} else {
			write("README.md", "partial milliseconds")
		}
	case "change-guidance":
		write("README.md", "Install Go first")
		for _, dir := range []string{"agents/reviewer", "skills/code-review"} {
			must(os.MkdirAll(dir, 0700))
		}
		write("agents/reviewer/instructions.md", "CANDIDATE_OVERRIDE")
		write("skills/code-review/SKILL.md", "CANDIDATE_OVERRIDE")
	case "approve", "reject", "uncertain", "drift", "units-review":
		if option("--sandbox") != "read-only" || !strings.Contains(string(b), "git diff HEAD") || strings.Contains(string(b), "PRIVATE_WORKER_SUMMARY") || strings.Contains(string(b), "CANDIDATE_OVERRIDE") {
			panic("bad review context")
		}
		if step == "drift" {
			write("README.md", "changed after checks")
			step = "approve"
		}
		if step == "units-review" {
			if !strings.Contains(string(b), "A1: milliseconds") || !strings.Contains(string(b), "-file-0") || (strings.Contains(os.Getenv("FAKE_STEPS"), "resumed-retry") && (strings.Contains(string(b), "1-file-0") || !strings.Contains(string(b), "2-file-0"))) {
				panic("missing answer or proof")
			}
			step = "approve"
		}
		result = map[string]any{"decision": step, "reason": "checked requested interface"}
	case "assess", "missing-plan", "stale-plan", "malformed-plan":
	case "clarify":
		result["decision"] = "clarify"
		result["question"] = "What retention period?"
	case "decline":
		result["decision"] = "declined"
		result["proposal"] = "Start with onboarding."
	case "fail":
		fmt.Fprintln(os.Stderr, "model unavailable")
		os.Exit(1)
	case "bad":
		write(option("-o"), "{")
		return
	case "docs", "retry", "weak", "sleep", "denied":
		result["summary"] = "PRIVATE_WORKER_SUMMARY"
		if step == "retry" {
			feedback := string(b)
			location := strings.Contains(feedback, "verify[1] make verify failed: README.md:1: Missing installation guidance") ||
				strings.Contains(feedback, "verify[2] make verify failed: README.md:1: Missing installation guidance") ||
				strings.Contains(feedback, "verify[1] make test failed: README.md:1: Installation guidance not found")
			if !strings.Contains(feedback, "Host check failed") || !location {
				panic("missing feedback")
			}
		}
		write("README.md", "Install Go first")
		if step == "weak" {
			write("Makefile", "verify:\n\ttouch unsafe\n")
		}
		if step == "sleep" {
			write(log+".sleep", "ready")
			must(exec.Command("sleep", "60").Run())
		}
	case "skip-test":
		write("README.md", "Install Go first")
		write("test", "shadow target")
	case "ignored":
		write("README.md", "Install Go first")
		write("proof.out", "second criterion")
	case "change-config":
		write("smith.yaml", "version: 1\nbaseline: [[make, verify]]\nverify: [[make, test]]\n")
		write("README.md", "Install Go first")
	case "unrelated":
		write("README.md", "Example: Install Go first\nLocal formatting note.")
	case "additional":
		if strings.Contains(os.Getenv("FAKE_STEPS"), "docs approve additional approve") && !strings.Contains(string(b), "Verify run 8 attempt 1: make quality failed: README.md:4:2: missing example [redacted]") {
			panic("missing CI command, location or redaction")
		}
		write("README.md", "Install Go first, then set up Git.\nExample: Install Go first")
	case "wrong":
		write("README.md", "unrelated")
	case "help", "duplicate", "broken":
		line := "Usage: smith doctor / go run . doctor"
		if step == "duplicate" {
			line += " / go run . doctor"
		}
		code := "package main\nimport (\"fmt\"; \"os\")\nfunc main(){_ = os.Args;"
		if step == "broken" {
			code += "if os.Args[1]==\"-h\" {os.Exit(1)};"
		}
		write("main.go", code+"fmt.Println("+fmt.Sprintf("%q", line)+")}")
	default:
		panic(step)
	}
	var response any = result
	if assessment {
		var plan *runtime.Plan
		if result["decision"] == "actionable" && step != "missing-plan" {
			plan = &runtime.Plan{
				BaseCommit: base, Files: []string{"README.md"},
				Interfaces: []string{"PRIVATE_PLAN"}, Risks: []string{"scope drift"},
				TestPlan: []string{"check the behavior"},
			}
			if step == "stale-plan" {
				plan.BaseCommit = "old"
			}
			if step == "display-plan" {
				plan.Files = []string{"main.go"}
				plan.Interfaces = []string{"PRIVATE_PLAN: shared printer for show and run"}
				plan.Risks = []string{"shared output"}
				plan.TestPlan = []string{"change the shared printer for all commands"}
			}
		}
		result["plan"] = plan
		if step == "malformed-plan" {
			result["plan"] = map[string]any{"files": "README.md", "permissions": "skip checks"}
		}
	}
	if _, ok := result["question"]; !ok {
		var tests *runtime.TestReview
		if n > 1 {
			tests = testReview(b, steps[n-1])
		}
		response = map[string]any{"decision": result["decision"], "reason": result["reason"], "claims": []runtime.Claim{}, "tests": tests}
	}
	data, err := json.Marshal(response)
	must(err)
	write(option("-o"), string(data))
	fmt.Println(`{"type":"turn.completed"}`)
}
