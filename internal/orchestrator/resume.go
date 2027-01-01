package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"smith/internal/session"
)

func (e Engine) Resume(ctx context.Context, id string, number int, answer string) (*session.Report, error) {
	return session.Resume(id, number, answer, func(report *session.Report, answer string) (*session.Report, error) {
		r := &run{Engine: e, Report: report}
		s, err := parse(r.Story)
		if err != nil {
			return nil, err
		}
		start := time.Now()
		r.Deadline = start.Add(activeLimit - r.ActiveElapsed)
		return r.advance(ctx, start, s, answer)
	})
}

func (r *run) resolvedStory() string {
	if r.Unattended {
		return "Unattended daemon run.\n" + r.Story + "\n\n" + r.Brief
	}
	if len(r.Clarifications) == 0 && r.Brief == "" {
		return r.Story
	}
	var s strings.Builder
	s.WriteString(r.Story)
	if r.Brief != "" {
		s.WriteString("\n\n" + r.Brief)
	}
	if len(r.Clarifications) > 0 {
		s.WriteString("\n\n## Confirmed decisions\n")
		for i, c := range r.Clarifications {
			fmt.Fprintf(&s, "Q%d: %s\nA%d: %s\n", i+1, c.Question, i+1, c.Answer)
		}
	}
	return s.String()
}

func (r *run) accept(answer string) {
	r.Clarifications[len(r.Clarifications)-1].Answer = answer
	r.Outcome = "running"
	r.Reason, r.NextAction = "", ""
}

func (r *run) pause(question, reason string) error {
	question = strings.TrimSpace(question)
	if question == "" {
		return errors.New("empty clarification question")
	}
	if len(r.Clarifications) >= session.MaxQuestions {
		r.review("clarification limit reached: " + question)
		r.NextAction = "Refine the original story and start a new run."
		return nil
	}
	for _, previous := range r.Clarifications {
		if strings.EqualFold(question, previous.Question) {
			r.review(r.LastStage + " repeated an answered question: " + question)
			r.NextAction = "Review the saved answers and refine the story."
			return nil
		}
	}
	r.Clarifications = append(r.Clarifications, session.Clarification{Question: question})
	r.Outcome = "needs_clarification"
	r.Reason = reason
	r.NextAction = fmt.Sprintf("Q%d: %s\nResume: smith resume %s --question %d --answer 'your answer'", len(r.Clarifications), question, r.ID, len(r.Clarifications))
	return nil
}
