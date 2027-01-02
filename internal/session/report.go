package session

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"smith/agents"
	"smith/internal/runtime"
)

type Clarification struct {
	Question string
	Answer   string
}
type Review struct {
	Decision, Reason, Fingerprint string
}

// Preflight describes the exact revision checked before assessment.
// Local runs have no required remote workflow.
type Preflight struct {
	Commit, CI string
	RunID      int64
	Attempt    int
	Elapsed    time.Duration
}

// Progress stores the inputs needed to resume a partially completed iteration.
type Progress struct {
	Pause                                *ImplementationPause `json:",omitempty"`
	Assessment, Implementation, Reviewer *runtime.Result
	ReviewHash, Blocker                  string
	Before                               []int
	Iteration                            int
	ReviewAttempt                        int `json:",omitempty"`
	Diagnostic                           string
}

// ImplementationPause binds a pending decision to the retained workspace.
type ImplementationPause struct {
	Fingerprint, Inputs string
}

type Report struct {
	cursor     int64
	Progress   Progress `json:",omitzero"`
	IssueURL   string   `json:",omitempty"`
	IssueTitle string   `json:",omitempty"`
	IssueBody  string   `json:",omitempty"`
	Brief      string   `json:",omitempty"`

	Unattended                                             bool `json:",omitempty"`
	Delivery                                               *Delivery
	Target                                                 *Target `json:",omitempty"`
	InstructionVersion                                     string
	Candidate                                              string
	Review                                                 *Review
	Preflight                                              *Preflight `json:",omitempty"`
	Baseline                                               *Check     `json:",omitempty"`
	Story, Workspace, Branch                               string
	Models                                                 runtime.Models
	Clarifications                                         []Clarification
	ActiveElapsed                                          time.Duration
	Summary, Verification                                  string
	ID, BaseCommit, Outcome, LastStage, Reason, NextAction string
	Start, Deadline                                        time.Time
	ChangedPaths                                           []string
	Attempts                                               []Attempt
	Checks                                                 []Check
	Evidence                                               []Evidence
	Coverage                                               []Coverage  `json:",omitempty"`
	Regression                                             *Regression `json:",omitempty"`
	dir                                                    string
}
type Attempt struct {
	Stage, Assignment, Outcome string
	Observed                   *string
	Ordinal, Calls             int
	Elapsed                    time.Duration
	Tokens                     map[string]int64
	EstimatedCost              *float64
	Currency                   *string
}
type Check struct {
	Elapsed                              time.Duration `json:",omitempty"`
	ID, Command, Diagnostic, Fingerprint string
	Attempt, Exit                        int
	Observation                          *runtime.Observation `json:",omitempty"`
}

// Regression records the comparison separately from the reviewer's judgment.
type Regression struct {
	Base, Fingerprint, Package, Status, Explanation, Verdict string
	Added, Edited, CheckIDs, Alternatives                    []string
	OriginalFailure                                          string `json:",omitempty"`
}

// Coverage retains one result per original criterion, including gaps.
type Coverage struct {
	CriterionID, Criterion, Fingerprint, Outcome, PublicSummary string
	CheckIDs                                                    []string
	Reviewed                                                    bool
}
type Evidence struct {
	Kind, PublicSummary                                                     string
	CriterionID, Criterion, CheckID, Expected, Observed, Outcome, Reference string
	Before, After                                                           int
}

func runDir(id string) (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(base, "smith", "runs", id)
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if rel, e := filepath.Rel(cwd, dir); e != nil || filepath.IsLocal(rel) {
		return "", fmt.Errorf("reports must be outside checkout")
	}
	return dir, nil
}

func New(start, deadline time.Time) (*Report, error) {
	id := rand.Text()
	dir, err := runDir(id)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	r := &Report{InstructionVersion: agents.Version(), ID: id, Start: start, Deadline: deadline, LastStage: "intake", Outcome: "running", dir: dir}
	return r, nil
}

func (r *Report) path() string   { return filepath.Join(r.dir, "report.json") }
func (r *Report) Trigger() error { return r.checkpoint("trigger") }
func (r *Report) Save() error    { return r.checkpoint("state") }
func (r *Report) checkpoint(kind string) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := EmitEvent(r.ID, Event{Kind: kind, Payload: b}); err != nil {
		return err
	}
	tmp := r.path() + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, r.path())
}

// Target identifies the authorized remote without retaining credentials.
type Target struct {
	Repository, Publisher     string
	RepositoryID, PublisherID int64
}

// Repository is the original destination for reports predating target binding.
const Repository = "Sagoito/smith"

func (r *Report) repository() string {
	if r.Target != nil {
		return r.Target.Repository
	}
	return Repository
}

type Delivery struct {
	Branch string
	Number int
	Cycles []Cycle
}
type Cycle struct {
	Commit  string
	RunID   int64
	Attempt int
	Result  string
}

func (d *Delivery) print(out io.Writer, repository string) {
	_, _ = fmt.Fprintf(out, "Delivery: %s (%d/2 CI cycles)\n", d.Branch, len(d.Cycles))
	if d.Number > 0 {
		_, _ = fmt.Fprintf(out, "PR: https://github.com/%s/pull/%d\n", repository, d.Number)
	}
	for _, c := range d.Cycles {
		_, _ = fmt.Fprintf(out, "CI: %s run %d attempt %d %s\n", c.Commit, c.RunID, c.Attempt, c.Result)
	}
}

func (r *Report) Exit() int {
	switch r.Outcome {
	case "completed":
		return 0
	case "needs_clarification":
		return 3
	case "declined":
		return 4
	case "timed_out":
		return 124
	case "interrupted":
		return 130
	default:
		return 1
	}
}

func (r *Report) Print(out io.Writer) {
	_, _ = fmt.Fprintf(out, "%s %s: %s\n", r.ID, r.Outcome, r.Reason)
	if r.Candidate != "" {
		_, _ = fmt.Fprintln(out, "Candidate:", r.Candidate)
	}
	if d := r.Delivery; d != nil {
		d.print(out, r.repository())
	}
	if r.Review != nil {
		_, _ = fmt.Fprintf(out, "Review: %s (%s)\n", r.Review.Decision, r.Review.Reason)
	}
	if r.NextAction != "" {
		_, _ = fmt.Fprintln(out, r.NextAction)
	}
	_, _ = fmt.Fprintf(out, "Cost: unavailable\nReport: %s\n", r.path())
}

func (r *Report) Dir() string { return r.dir }

func ReadStory(path string) ([]byte, error) { return os.ReadFile(path) }
