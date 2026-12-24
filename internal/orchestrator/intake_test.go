package orchestrator

import (
	"context"
	"strings"
	"testing"

	"smith/internal/session"
)

type issueHost struct{ Host }

func (issueHost) GitHub(_ context.Context, _ string, args ...string) ([]byte, error) {
	switch args[5] {
	case repositoryAPI + "/issues/2":
		return []byte(`{"title":"Install","body":"Explain setup\n## Acceptance criteria\n- README.md contains \"Go\"" }`), nil
	case repositoryAPI + "/issues/2/comments?per_page=100&page=1":
		return []byte(`[{"body":"Read src/demo.go"}]`), nil
	case repositoryAPI + "/contents/src/demo.go?ref=base", repositoryAPI + "/contents/README.md?ref=base":
		return []byte(`{"type":"file","encoding":"base64","content":"b3JpZ2luYWw="}`), nil
	}
	return nil, session.ErrInput
}

func TestIssueBrief(t *testing.T) {
	for _, bad := range []string{"http://github.com/Sagoito/smith/issues/2", "https://github.com/Sagoito/other/issues/2", "https://github.com/Sagoito/smith/issues/2?x"} {
		if validIssue.MatchString(bad) {
			t.Fatal(bad)
		}
	}
	r := &run{Engine: Engine{Host: issueHost{}}, Report: &session.Report{IssueURL: "https://github.com/Sagoito/smith/issues/2", BaseCommit: "base", Unattended: true}}
	if err := r.hydrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	s, err := parse(r.Story)
	if err != nil || len(s.Criteria) != 1 || !strings.Contains(r.resolvedStory(), "Read src/demo.go") || strings.Count(r.Brief, "original") != 2 {
		t.Fatal(s, r.Brief, err)
	}
}

func TestIssueChecklist(t *testing.T) {
	s, err := parse(storyText("Document setup\n### **Acceptance criteria:**\n- [ ] README.md contains \"Go\"\n* Second requirement"))
	if err != nil || len(s.Criteria) != 2 || bind(s.Criteria[0]).kind != "file" {
		t.Fatal(s, err)
	}
}
