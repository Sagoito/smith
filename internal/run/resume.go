package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"smith/agents"
)

var ErrInput = errors.New("invalid input")
var validID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

const maxQuestions = 3

func (r *Report) resolvedStory() string {
	if len(r.Clarifications) == 0 {
		return r.Story
	}
	var s strings.Builder
	s.WriteString(r.Story)
	s.WriteString("\n\n## Confirmed decisions\n")
	for i, c := range r.Clarifications {
		fmt.Fprintf(&s, "Q%d: %s\nA%d: %s\n", i+1, c.Question, i+1, c.Answer)
	}
	return s.String()
}

func (r *Report) pause(question, reason string) error {
	question = strings.TrimSpace(question)
	if question == "" {
		return errors.New("empty clarification question")
	}
	if len(r.Clarifications) >= maxQuestions {
		r.review("clarification limit reached: " + question)
		r.NextAction = "Refine the original story and start a new run."
		return nil
	}
	for _, previous := range r.Clarifications {
		if strings.EqualFold(question, previous.Question) {
			r.review("assessment repeated an answered question: " + question)
			r.NextAction = "Review the saved answers and refine the story."
			return nil
		}
	}
	r.Clarifications = append(r.Clarifications, Clarification{Question: question})
	r.Outcome = "needs_clarification"
	r.Reason = reason
	r.NextAction = fmt.Sprintf("Q%d: %s\nResume: smith resume %s --question %d --answer 'your answer'", len(r.Clarifications), question, r.ID, len(r.Clarifications))
	return nil
}

func load(dir, id string) (*Report, error) {
	b, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		return nil, err
	}
	var r Report
	if json.Unmarshal(b, &r) != nil || r.ID != id || r.Outcome == "" {
		return nil, errors.New("invalid run report")
	}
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
	if r.Outcome != "needs_clarification" || r.LastStage != "assessment" || len(r.Clarifications) == 0 || len(r.Clarifications) > maxQuestions {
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
func Resume(ctx context.Context, id string, number int, answer string) (*Report, error) {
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
	if number != len(r.Clarifications) {
		return nil, fmt.Errorf("stale answer: expected --question %d", len(r.Clarifications))
	}
	s, err := parse(r.Story)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	r.Deadline = start.Add(activeLimit - r.ActiveElapsed)
	return r.advance(ctx, start, s, answer)
}
