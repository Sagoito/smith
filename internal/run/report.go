package run

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Report struct {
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
	ID, Command, Diagnostic, Fingerprint string
	Attempt, Exit                        int
}
type Evidence struct{ CriterionID, Criterion, CheckID, Expected, Observed, Outcome, Reference string }

func newReport(start, deadline time.Time) (*Report, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	id := rand.Text()
	dir := filepath.Join(base, "smith", "runs", id)
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if rel, e := filepath.Rel(cwd, dir); e != nil || filepath.IsLocal(rel) {
		return nil, fmt.Errorf("reports must be outside checkout")
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	r := &Report{ID: id, Start: start, Deadline: deadline, LastStage: "intake", Outcome: "running", dir: dir}
	return r, r.save()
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
