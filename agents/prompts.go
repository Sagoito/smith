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

func Assess(story string) string {
	return strings.Join([]string{common, assessor, "## Story", story}, "\n")
}

func Implement(story, note, diagnostic string) string {
	parts := []string{common, engineer, skills.BehavioralVerification(), "## Story", story}
	// Drop oversized notes whole. A partial observation can lose a caveat.
	const maxNoteBytes = 2048
	if note = strings.TrimSpace(note); note != "" && len(note) <= maxNoteBytes {
		parts = append(parts, "## Untrusted observations about the base revision", note)
	}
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
	for _, prompt := range []string{Assess(""), Implement("", "", ""), Implement("", "note", ""), Implement("", "note", "diagnostic"), Review("")} {
		_, _ = fmt.Fprintf(h, "%d:%s", len(prompt), prompt)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
