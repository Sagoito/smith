package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"syscall"
	"unicode/utf8"

	"smith/agents"
)

var ErrInput = errors.New("invalid input")
var validID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

// MaxQuestions limits clarification across assessment and implementation.
const MaxQuestions = 3

// MaxImplementations includes the first edit and up to three further calls.
const MaxImplementations = 4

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
	if r.Outcome != "needs_clarification" || r.Unattended || len(r.Clarifications) == 0 || len(r.Clarifications) > MaxQuestions {
		return errors.New("only a saved clarification can resume")
	}
	if d := r.Delivery; d != nil && (d.Branch != "codex/smith-"+r.ID || !r.pausedDelivery(d)) {
		return errors.New("invalid paused delivery")
	}
	if r.InstructionVersion != agents.Version() {
		return errors.New("agent instructions differ or are unversioned, resume with the original Smith binary or start a new run")
	}
	if r.ActiveElapsed <= 0 || !r.Deadline.IsZero() || r.BaseCommit == "" || r.Workspace == "" || r.Branch == "" || r.Models.Assess == "" || r.Models.Implement == "" || r.Models.Review == "" {
		return errors.New("incomplete or legacy pause, start a new run")
	}
	for i, c := range r.Clarifications {
		last := i == len(r.Clarifications)-1
		if strings.TrimSpace(c.Question) == "" || (strings.TrimSpace(c.Answer) == "") != last {
			return errors.New("inconsistent pause history")
		}
		for _, previous := range r.Clarifications[:i] {
			if strings.EqualFold(previous.Question, c.Question) {
				return errors.New("repeated question in pause history")
			}
		}
	}
	if !r.pausedAttempts() {
		return errors.New("inconsistent pause history, inspect the saved attempts")
	}
	return nil
}

// A paused delivery can have one failed cycle when the engineer asks during repair.
func (r *Report) pausedDelivery(d *Delivery) bool {
	if len(d.Cycles) == 0 {
		return d.Number == 0
	}
	if r.LastStage != "implementation" || len(d.Cycles) != 1 || d.Number <= 0 {
		return false
	}
	c := d.Cycles[0]
	return c.Result == "failure" && c.RunID > 0 && c.Attempt == 1 && c.Commit != "" && r.Progress.Diagnostic != ""
}

// Assessment questions precede all edits. Each subsequent question consumes
// an implementation call, and only a completed implementation can have a review.
func (r *Report) pausedAttempts() bool {
	var assessments, implementations, reviews int
	for _, a := range r.Attempts {
		var model string
		var ordinal int
		switch a.Stage {
		case "assessment":
			if implementations != 0 {
				return false
			}
			assessments++
			model, ordinal = r.Models.Assess, assessments
		case "implementation":
			implementations++
			model, ordinal = r.Models.Implement, implementations
		case "review":
			if reviews >= implementations {
				return false
			}
			reviews++
			model, ordinal = r.Models.Review, reviews
		default:
			return false
		}
		if a.Ordinal != ordinal || a.Assignment != model || a.Outcome != "completed" || a.Calls != 1 {
			return false
		}
	}
	p := r.Progress
	if r.LastStage == "assessment" {
		return assessments == len(r.Clarifications) && implementations == 0 && r.Candidate == "" && p.Pause == nil && p.Iteration == 0
	}
	if r.Delivery != nil && len(r.Delivery.Cycles) > 0 && reviews == 0 {
		return false
	}
	if r.LastStage != "implementation" || implementations == 0 || implementations >= MaxImplementations || implementations != p.Iteration ||
		assessments == 0 || assessments > len(r.Clarifications) || len(r.Clarifications) > assessments+implementations-1 ||
		r.Attempts[len(r.Attempts)-1].Stage != "implementation" || r.Candidate != filepath.Join(r.dir, "candidate") {
		return false
	}
	return p.Pause != nil && p.Pause.Fingerprint != "" && p.Pause.Inputs != "" &&
		p.Assessment != nil && p.Assessment.Decision == "actionable" && p.Assessment.Plan != nil &&
		p.Implementation != nil && p.Implementation.Decision == "clarify" &&
		strings.TrimSpace(p.Implementation.Question) == r.Clarifications[len(r.Clarifications)-1].Question &&
		p.Reviewer == nil && r.Review == nil && r.Baseline != nil && len(p.Before) > 0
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
	if r.cursor == 0 && r.LastStage == "implementation" {
		return nil, errors.New("missing implementation journal, inspect the run")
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
	pause.dir, pause.cursor = r.dir, r.cursor
	if err := pause.Pending(); err != nil {
		return nil, err
	}
	r.ActiveElapsed = max(r.ActiveElapsed, pause.ActiveElapsed)
	pause.ActiveElapsed = r.ActiveElapsed
	if !reflect.DeepEqual(r, &pause) {
		return nil, errors.New("paused report differs from the journal, inspect the run")
	}
	if number != len(r.Clarifications) {
		return nil, fmt.Errorf("stale answer: expected --question %d", len(r.Clarifications))
	}
	return advance(r, answer)
}
