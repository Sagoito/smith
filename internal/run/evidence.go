package run

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Unknown criteria remain reviewable. Only bind full, literal assertions.
var fileCriterion = regexp.MustCompile(`^([a-zA-Z0-9_./-]+) contains "([^"]+)"\.?$`)
var helpCriterion = regexp.MustCompile(`^Help shows the example [“"]([^"”]+)[”"] exactly once\.?$`)

type assertion struct {
	kind, path, want string
	before           int
}

func bind(c string) assertion {
	if m := fileCriterion.FindStringSubmatch(c); m != nil && filepath.IsLocal(m[1]) && filepath.Clean(m[1]) == m[1] && !strings.HasPrefix(m[1], ".") {
		return assertion{kind: "file", path: m[1], want: m[2]}
	}
	if m := helpCriterion.FindStringSubmatch(c); m != nil {
		return assertion{kind: "count", want: m[1]}
	}
	if strings.TrimSuffix(c, ".") == "Both -h and --help still print usage and exit successfully" {
		return assertion{kind: "usage", want: "Usage:"}
	}
	return assertion{}
}
func (a assertion) matches(text string) bool {
	if a.kind == "count" {
		return strings.Count(text, a.want) == 1
	}
	return a.want != "" && strings.Contains(text, a.want)
}
