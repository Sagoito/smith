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
		{"implementation", Implement(input, ""), []string{engineer, behavior}, []string{assessor, reviewer, review, correction}},
		{"repair", Implement(input, diagnostic), []string{engineer, behavior, correction, diagnostic}, []string{reviewer, assessor, review}},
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

func TestUnattendedEngineer(t *testing.T) {
	for _, diagnostic := range []string{"", "retry"} {
		prompt := Implement("unattended daemon run", diagnostic)
		for _, want := range []string{"never block on input", "most defensible", "private summary", "public delivery messages separately"} {
			if !strings.Contains(prompt, want) {
				t.Fatal(want)
			}
		}
	}
}
