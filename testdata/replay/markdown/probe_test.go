package run

import (
	"slices"
	"testing"
)

func TestParserProbe(t *testing.T) {
	const prefix = "Task\n## Acceptance criteria\n"
	for _, input := range []string{"* first\n* second\n* third", "- first\n* second\n- third", "* first\n- second\n* third", "- first\n- second\n- third"} {
		story, err := parse(prefix + input)
		if err != nil || !slices.Equal(story.Criteria, []string{"first", "second", "third"}) {
			t.Errorf("%q => %v %v", input, story.Criteria, err)
		}
	}
	for _, input := range []string{"- ok\n* ", "- ok\n- ", "1. numbered", "* first\n2. numbered"} {
		if _, err := parse(prefix + input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
