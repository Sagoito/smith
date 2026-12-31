// Package agents combines the built-in role instructions with run data.
package agents

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"strings"

	"smith/skills"
)

//go:embed common.md
var common string

//go:embed assessor/instructions.md
var assessor string

//go:embed engineer/instructions.md
var engineer string

//go:embed engineer/correction.md
var correction string

//go:embed reviewer/instructions.md
var reviewer string

func Assess(story, base string, probes ...string) string {
	parts := []string{common, assessor, "## Pinned base", base}
	if len(probes) > 0 {
		parts = append(parts, "## Available behavior checks", strings.Join(probes, "\n"))
	}
	return strings.Join(append(parts, "## Story", story), "\n")
}

func Implement(story, plan, diagnostic string) string {
	parts := []string{common, engineer, skills.BehavioralVerification(), "## Advisory plan", plan, "## Story", story}
	if diagnostic != "" {
		parts = append(parts, correction, diagnostic)
	}
	return strings.Join(parts, "\n")
}

func Review(input string) string {
	return strings.Join([]string{common, reviewer, skills.BehavioralVerification(), skills.CodeReview(), "## Input", input}, "\n")
}

// Version identifies the assembled instructions independent of private run data.
func Version() string {
	h := sha256.New()
	for _, prompt := range []string{Assess("", ""), Assess("", "", "example.py"), Implement("", "", ""), Implement("", "", "diagnostic"), Review("")} {
		_, _ = fmt.Fprintf(h, "%d:%s", len(prompt), prompt)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// ReviewFromBase resolves the rules at the pinned intake revision. Unattended
// review fails closed if any component of the trusted prompt is unavailable.
func ReviewFromBase(input string, read func(string) ([]byte, error)) (string, error) {
	var parts []string
	for _, path := range []string{"agents/common.md", "agents/reviewer/instructions.md", "skills/behavioral-verification/SKILL.md", "skills/code-review/SKILL.md"} {
		b, err := read(path)
		if err != nil || len(strings.TrimSpace(string(b))) == 0 {
			return "", fmt.Errorf("missing base review rules in %s", path)
		}
		parts = append(parts, string(b))
	}
	return strings.Join(append(parts, "## Input", input), "\n"), nil
}
