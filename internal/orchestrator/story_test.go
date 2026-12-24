package orchestrator

import "testing"

func TestStory(t *testing.T) {
	for _, s := range []string{"", "# title\n## Acceptance criteria\n- x", "hi\n## Acceptance criteria\n1. no", "bad\xff"} {
		if _, err := parse(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	s, err := parse("# title\r\nDo it\n## Acceptance criteria\n- first\n- second")
	if err != nil || s.Criteria[1] != "second" {
		t.Fatal(s, err)
	}
}
