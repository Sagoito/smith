package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf8"

	"smith/agents"
)

var ErrInput = errors.New("invalid input")
var validID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

const MaxQuestions = 3

func load(dir, id string) (*Report, error) {
	b, cursor, err := latest(dir, id)
	if errors.Is(err, os.ErrNotExist) {
		b, err = os.ReadFile(filepath.Join(dir, "report.json"))
	}
	if err != nil {
		return nil, err
	}
	var r Report
	if json.Unmarshal(b, &r) != nil || r.ID != id || r.Outcome == "" {
		return nil, errors.New("invalid run report")
	}
	r.cursor = cursor
	r.dir = dir
	return &r, nil
}

func location(id string) (string, error) {
	if !validID.MatchString(id) {
		return "", fmt.Errorf("%w: invalid run ID", ErrInput)
	}
	return runDir(id)
}

func Show(id string) (*Report, error) {
	dir, err := location(id)
	if err != nil {
		return nil, err
	}
	return load(dir, id)
}

func (r *Report) Pending() error {
	if r.Outcome != "needs_clarification" || r.LastStage != "assessment" || len(r.Clarifications) == 0 || len(r.Clarifications) > MaxQuestions {
		return errors.New("only a saved clarification can resume")
	}
	if d := r.Delivery; d != nil && (d.Branch != "codex/smith-"+r.ID || d.Number != 0 || len(d.Cycles) != 0) {
		return errors.New("invalid paused delivery")
	}
	if r.InstructionVersion != agents.Version() {
		return errors.New("agent instructions differ or are unversioned, resume with the original Smith binary or start a new run")
	}
	if r.ActiveElapsed <= 0 || r.BaseCommit == "" || r.Workspace == "" || r.Branch == "" || r.Models.Assess == "" || r.Models.Implement == "" || r.Models.Review == "" || r.Candidate != "" || len(r.Attempts) != len(r.Clarifications) {
		return errors.New("incomplete or legacy pause, start a new run")
	}
	for i, c := range r.Clarifications {
		a := r.Attempts[i]
		last := i == len(r.Clarifications)-1
		if strings.TrimSpace(c.Question) == "" || (strings.TrimSpace(c.Answer) == "") != last || a.Stage != "assessment" || a.Assignment != r.Models.Assess || a.Ordinal != i+1 || a.Outcome != "completed" {
			return errors.New("inconsistent pause history")
		}
	}
	return nil
}

// Resume holds the run lock until advance saves the new state.
func Resume(id string, number int, answer string, advance func(*Report, string) (*Report, error)) (*Report, error) {
	answer = strings.TrimSpace(answer)
	if answer == "" || !utf8.ValidString(answer) || strings.ContainsAny(answer, "\r\n\x00") || len(answer) > 8192 {
		return nil, fmt.Errorf("%w: supply one nonempty answer up to 8192 bytes", ErrInput)
	}
	dir, err := location(id)
	if err != nil {
		return nil, err
	}
	// The report itself is replaced atomically. Lock its stable directory.
	lock, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = lock.Close() }()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, fmt.Errorf("cannot lock run (busy): %w", err)
	}
	r, err := load(dir, id)
	if err != nil {
		return nil, err
	}
	if err = r.Pending(); err != nil {
		return nil, err
	}
	// Preserve CLI validation of the exported pause. The projection may
	// increase elapsed time, but can never restore spent budget or change inputs.
	b, err := os.ReadFile(r.path())
	if err != nil {
		return nil, err
	}
	var pause Report
	if json.Unmarshal(b, &pause) != nil || pause.ID != id {
		return nil, errors.New("invalid paused report")
	}
	if err := pause.Pending(); err != nil {
		return nil, err
	}
	r.ActiveElapsed = max(r.ActiveElapsed, pause.ActiveElapsed)
	if number != len(r.Clarifications) {
		return nil, fmt.Errorf("stale answer: expected --question %d", len(r.Clarifications))
	}
	return advance(r, answer)
}
