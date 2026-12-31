// Package runtime defines a single structured agent invocation.
package runtime

import "context"

type Models struct{ Assess, Implement, Review string }

type RuntimeAdapter interface {
	RunStep(ctx context.Context, dir, stage, model, mode, prompt string) (Result, error)
}

type Result struct {
	Decision, Reason, Question, Proposal, Summary, Verification string
	Claims                                                      []Claim          `json:"claims,omitempty"`
	Tests                                                       *TestReview      `json:"tests,omitempty"`
	Plan                                                        *Plan            `json:"plan,omitempty"`
	Tokens                                                      map[string]int64 `json:"-"`
}

// Plan is advisory evidence about the pinned base for the engineer.
type Plan struct {
	BaseCommit string   `json:"base_commit"`
	Files      []string `json:"files"`
	Interfaces []string `json:"interfaces"`
	Risks      []string `json:"risks"`
	TestPlan   []string `json:"test_plan"`
}

// TestReview attributes a named failure to the requested behavior.
type TestReview struct {
	Verdict     string   `json:"verdict"`
	Fingerprint string   `json:"fingerprint"`
	CheckIDs    []string `json:"check_ids"`
	Failure     string   `json:"failure"`
	Criteria    []string `json:"criteria"`
}

// Claim cites host observations. The reviewer cannot introduce new checks.
type Claim struct {
	CriterionID  string        `json:"criterion_id"`
	Fingerprint  string        `json:"fingerprint"`
	Outcome      string        `json:"outcome"`
	Observations []Observation `json:"observations"`
}

// Observation records the two streams and exit status of one host command.
type Observation struct {
	CheckID string `json:"check_id"`
	Exit    int    `json:"exit"`
	Stdout  string `json:"stdout"`
	Stderr  string `json:"stderr"`
}
