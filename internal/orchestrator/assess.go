package orchestrator

import (
	"fmt"

	"smith/internal/runtime"
)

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
