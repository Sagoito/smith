package agents

import (
	"strings"
	"testing"

	"smith/skills"
)

func TestStageInputs(t *testing.T) {
	behavior, review := skills.BehavioralVerification(), skills.CodeReview()
	const input = "literal {{ .Story }} $1"
	const diagnostic = "check output"
	for _, tc := range []struct {
		name, prompt  string
		want, exclude []string
	}{
		{"assessment", Assess(input), []string{assessor}, []string{engineer, reviewer, behavior, review, correction}},
		{"implementation", Implement(input, "", ""), []string{engineer, behavior}, []string{assessor, reviewer, review, correction}},
		{"repair", Implement(input, "NOTE", diagnostic), []string{engineer, behavior, correction, "NOTE", diagnostic}, []string{reviewer, assessor, review}},
		{"review", Review(input), []string{reviewer, behavior, review}, []string{engineer, assessor, correction}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, part := range append(tc.want, common, input) {
				if strings.TrimSpace(part) == "" || strings.Count(tc.prompt, part) != 1 {
					t.Errorf("missing or duplicate prompt component %q", part)
				}
			}
			for _, part := range tc.exclude {
				if strings.Contains(tc.prompt, part) {
					t.Errorf("unexpected prompt component %q", part)
				}
			}
		})
	}
}

func TestAssessmentNote(t *testing.T) {
	const story = "original request"
	atLimit := strings.Repeat("é", 1024)
	plain := Implement(story, "", "")
	for _, note := range []string{" \n", atLimit + "x"} {
		if Implement(story, note, "") != plain {
			t.Error("unusable note changed prompt")
		}
	}
	withNote := Implement(story, " "+atLimit+"\n", "")
	if !strings.HasPrefix(withNote, plain) || !strings.HasSuffix(withNote, "\n"+atLimit) {
		t.Error("expected complete trimmed note after unchanged story")
	}
}
