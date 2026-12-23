package orchestrator

import "testing"

func TestAssertions(t *testing.T) {
	a := bind("Help shows the example “go run . doctor” exactly once.")
	for _, v := range []string{"Usage:", "go run . doctor go run . doctor"} {
		if a.matches(v) {
			t.Fatal(v)
		}
	}
	if !a.matches("Usage: go run . doctor") {
		t.Fatal("rejected example")
	}
	for _, v := range []string{"Improve wording", "../outside contains \"x\"", "README.md contains \"x\" and deletes y"} {
		if bind(v).kind != "" {
			t.Fatal(v)
		}
	}
}
