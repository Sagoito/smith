// Package runtime defines a single structured agent invocation.
package runtime

import "context"

type Models struct{ Assess, Implement, Review string }

type RuntimeAdapter interface {
	RunStep(ctx context.Context, dir, stage, model, mode, prompt string) (Result, error)
}

type Result struct {
	Decision, Reason, Question, Proposal, Summary, Verification string
	Tokens                                                      map[string]int64 `json:"-"`
}
