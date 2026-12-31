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
	const plan = "advisory findings"
	for _, tc := range []struct {
		name, prompt  string
		want, exclude []string
	}{
		{"assessment", Assess(input, "base-sha"), []string{assessor, "base-sha"}, []string{engineer, reviewer, behavior, review, correction, plan}},
		{"implementation", Implement(input, plan, ""), []string{engineer, behavior, plan}, []string{assessor, reviewer, review, correction}},
		{"repair", Implement(input, plan, diagnostic), []string{engineer, behavior, correction, diagnostic, plan}, []string{reviewer, assessor, review}},
		{"review", Review(input), []string{reviewer, behavior, review}, []string{engineer, assessor, correction, plan}},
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
		prompt := Implement("unattended daemon run", "plan", diagnostic)
		for _, want := range []string{"Never block on input", "reversible decisions", "private summary", "start a new run"} {
			if !strings.Contains(prompt, want) {
				t.Fatal(want)
			}
		}
	}
}
