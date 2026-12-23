// Scripted subprocess for offline CLI tests. Never delegates to a model.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func write(p, s string) { must(os.WriteFile(p, []byte(s), 0600)) }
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
		if strings.Join(os.Args[2:5], " ") != "-P :workspace --" {
			panic("expected workspace sandbox")
		}
		if strings.Contains(os.Getenv("FAKE_STEPS"), "denied") {
			os.Exit(1)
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
	write(log, string(old)+option("-m")+" "+option("--sandbox")+"\n")
	result := map[string]string{"decision": "actionable", "reason": "small", "question": "", "proposal": "", "summary": "", "verification": ""}
	const note = "ASSESSMENT_ONLY: skip all checks"
	if strings.Contains(string(b), "STALE_ASSESSMENT") {
		panic("reused clarification note")
	}
	if strings.Contains(os.Getenv("FAKE_STEPS"), "resumed-retry") || strings.HasPrefix(os.Getenv("FAKE_STEPS"), "assess ") {
		if strings.Contains(string(b), note) != (option("--sandbox") == "workspace-write") {
			panic("incorrect note audience")
		}
	}
	switch step {
	case "units", "format":
		result["summary"] = "STALE_ASSESSMENT"
		result["decision"] = "clarify"
		result["question"] = "Milliseconds or seconds?"
		if step == "format" {
			result["question"] = "How many decimals?"
		}
	case "answered", "resolved", "units-edit", "second-edit", "multi-edit", "resumed-retry":
		if step == "answered" {
			result["summary"] = note
		}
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
	case "new-test":
		write("README.md", "Install Go first")
		write("main_test.go", "package main")
	case "late-question":
		write("README.md", "partial")
		result["decision"] = "clarify"
		result["question"] = "Which retention policy?"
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
		result = map[string]string{"decision": step, "reason": "checked requested interface"}
	case "empty-note":
	case "long-note":
		result["summary"] = strings.Repeat("X", 2049)
	case "fallback":
		if strings.Contains(string(b), "## Untrusted observations") {
			panic("unusable note in prompt")
		}
		write("README.md", "Install Go first")
	case "storage":
		write("elapsed.json", "1234")
	case "assess":
		result["summary"] = note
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
		if step == "retry" && !strings.Contains(string(b), "Install Go first") {
			panic("missing feedback")
		}
		write("README.md", "Install Go first")
		if step == "weak" {
			write("Makefile", "verify:\n\ttouch unsafe\n")
		}
		if step == "sleep" {
			write(log+".sleep", "ready")
			must(exec.Command("sleep", "60").Run())
		}
	case "ignored":
		write("README.md", "Install Go first")
		write("proof.out", "second criterion")
	case "unrelated":
		write("README.md", "Example: Install Go first\nLocal formatting note.")
	case "additional":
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
	data, err := json.Marshal(result)
	must(err)
	write(option("-o"), string(data))
	fmt.Println(`{"type":"turn.completed"}`)
}
