package run

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"smith/agents"
	"smith/internal/codex"
)

type Clarification struct {
	Question string
	Answer   string
}
type Review struct {
	Decision, Reason, Fingerprint string
}

type Report struct {
	Delivery                                               *Delivery
	InstructionVersion                                     string
	Candidate                                              string
	Review                                                 *Review
	Story, Workspace, Branch                               string
	Models                                                 codex.Models
	Clarifications                                         []Clarification
	ActiveElapsed                                          time.Duration
	Summary, Verification                                  string
	ID, BaseCommit, Outcome, LastStage, Reason, NextAction string
	Start, Deadline                                        time.Time
	ChangedPaths                                           []string
	Attempts                                               []Attempt
	Checks                                                 []Check
	Evidence                                               []Evidence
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
func newReport(start, deadline time.Time) (*Report, error) {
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
func (r *Report) path() string { return filepath.Join(r.dir, "report.json") }
func (r *Report) save() error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp := r.path() + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, r.path())
}
