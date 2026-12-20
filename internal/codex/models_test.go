package codex

import "testing"

func TestStageOverrides(t *testing.T) {
	t.Setenv("SMITH_MODEL", "shared")
	t.Setenv("SMITH_REVIEW_MODEL", "")
	t.Setenv("SMITH_IMPLEMENT_MODEL", "")
	t.Setenv("SMITH_ASSESS_MODEL", "triage")
	if got := Defaults(); got.Assess != "triage" || got.Implement != "shared" || got.Review != "shared" {
		t.Fatal(got)
	}
}
