package orchestrator

import (
	"errors"
	"strings"
	"unicode/utf8"
)

type Story struct {
	Description string
	Criteria    []string
}

func parse(text string) (Story, error) {
	var s Story
	if !utf8.ValidString(text) {
		return s, errors.New("expected UTF-8 story")
	}
	list := false
	for raw := range strings.Lines(text) {
		line := strings.TrimSpace(raw)
		switch {
		case line == "":
		case strings.EqualFold(line, "## Acceptance criteria") && !list:
			list = true
		case list:
			if !strings.HasPrefix(line, "- ") {
				return s, errors.New("use dash bullets under ## Acceptance criteria")
			}
			s.Criteria = append(s.Criteria, strings.TrimSpace(line[2:]))
		case !strings.HasPrefix(line, "# "):
			s.Description += line + "\n"
		}
	}
	if s.Description == "" || len(s.Criteria) == 0 {
		return s, errors.New("provide a description and ## Acceptance criteria with at least one bullet")
	}
	return s, nil
}
