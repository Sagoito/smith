// Package skills supplies the reusable procedures shipped with Smith.
package skills

import _ "embed"

//go:embed behavioral-verification/SKILL.md
var behavior string

//go:embed code-review/SKILL.md
var review string

func BehavioralVerification() string { return behavior }
func CodeReview() string             { return review }
