package orchestrator

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
	"unicode"

	"smith/internal/runtime"
)

// validatePlan uses only the pinned tree. A retained assessment is subject
// to the same checks as a fresh response.
func (r *run) validatePlan(ctx context.Context, res runtime.Result) error {
	p := res.Plan
	if res.Decision != "actionable" {
		if p != nil {
			return fmt.Errorf("assessment plan must be null for clarification or decline")
		}
		return nil
	}
	if p == nil {
		return fmt.Errorf("assessment plan missing, provide files, interfaces, risks and test_plan")
	}
	if p.BaseCommit == "" || p.BaseCommit != r.BaseCommit {
		return fmt.Errorf("stale assessment plan, reassess the pinned base")
	}
	for _, field := range []struct {
		name  string
		items []string
	}{
		{"files", p.Files}, {"interfaces", p.Interfaces}, {"risks", p.Risks}, {"test_plan", p.TestPlan},
	} {
		if len(field.items) == 0 || len(field.items) > 12 {
			return fmt.Errorf("assessment plan %s must have 1 to 12 items", field.name)
		}
		for _, item := range field.items {
			if len(item) > 512 || strings.TrimSpace(item) == "" || strings.IndexFunc(item, unicode.IsControl) >= 0 {
				return fmt.Errorf("assessment plan %s needs nonblank single-line entries up to 512 bytes", field.name)
			}
		}
	}
	seen := map[string]bool{}
	for _, file := range p.Files {
		if !fs.ValidPath(file) || file == "." || strings.Contains(file, "\\") || seen[file] ||
			!r.Sandbox.BaseFile(ctx, r.BaseCommit, file) {
			return fmt.Errorf("assessment plan files must identify distinct regular files on the pinned base")
		}
		seen[file] = true
	}
	return nil
}

func decision(res runtime.Result) (string, string, error) {
	switch res.Decision {
	case "actionable":
		if res.Question == "" {
			return "", "", nil
		}
	case "clarify":
		if res.Question != "" && res.Proposal == "" {
			return "needs_clarification", res.Question, nil
		}
	case "declined":
		if res.Reason != "" && res.Proposal != "" {
			return "declined", res.Proposal, nil
		}
	}
	return "", "", fmt.Errorf("inconsistent assessment decision")
}
