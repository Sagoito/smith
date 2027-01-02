package orchestrator

import (
	"context"
	"errors"
	"strings"
	"testing"

	"smith/internal/session"
)

func TestIssueInputRejectsInvalidURLs(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	for _, input := range []string{
		"http://github.com/Sagoito/smith/issues/2",
		"https://github.com/Sagoito/other/issues/2",
		"https://github.com/Sagoito/smith/pull/2",
		"https://github.com/Sagoito/smith/issues/2?x",
		"https://github.com/Sagoito/smith/issues/0",
		"https://github.com/Sagoito/smith/issues/2#comment",
		"https://github.com.evil.example/Sagoito/smith/issues/2",
		"https:/github.com/Sagoito/smith/issues/2",
		"github.com/Sagoito/smith/issues/2",
	} {
		r, err := localEngine().Start(t.Context(), input, true)
		if r != nil || !errors.Is(err, session.ErrInput) || !strings.Contains(err.Error(), "https://github.com/Sagoito/smith/issues/") {
			t.Errorf("Start(%q) = %v, %v, want invalid input and URL guidance", input, r, err)
		}
	}
}

func TestTargetSettings(t *testing.T) {
	for _, tc := range []struct {
		repository, publisher string
	}{
		{"owner/repo", ""}, {"owner/../repo", "login"}, {"owner/..", "login"},
		{"owner/name.git", "login"}, {"owner/repo?x", "login"}, {"owner/repo", "login\n"},
		{"https://github.com/owner/repo", "login"}, {"owner/repo", "account@host"},
	} {
		t.Setenv("SMITH_REPOSITORY", tc.repository)
		t.Setenv("SMITH_PUBLISHER", tc.publisher)
		if got, err := localEngine().settings(); got != nil || !errors.Is(err, session.ErrInput) {
			t.Errorf("settings(%q, %q) = %v, %v, want invalid input", tc.repository, tc.publisher, got, err)
		}
	}
	t.Setenv("SMITH_REPOSITORY", "Example-Team/notes")
	t.Setenv("SMITH_PUBLISHER", "release-bot")
	const issue = "https://github.com/Sagoito/smith/issues/2"
	if got, err := localEngine().Start(t.Context(), issue, true); got != nil || !errors.Is(err, session.ErrInput) {
		t.Errorf("Start(%q) = %v, %v, want refusal for a different repository", issue, got, err)
	}
	for _, req := range []Request{{Repo: session.Repository, Prompt: "update docs"}, {Repo: "Example-Team/notes", IssueURL: issue}} {
		if got, err := localEngine().Queue(t.Context(), "", req); got != nil || !errors.Is(err, session.ErrInput) {
			t.Errorf("Queue(%+v) = %v, %v, want refusal before intake", req, got, err)
		}
	}
}

type issueHost struct{ Host }

const repositoryAPI = "repos/Sagoito/smith"

func (issueHost) GitHub(_ context.Context, _ string, args ...string) ([]byte, error) {
	switch args[5] {
	case repositoryAPI + "/issues/2":
		return []byte(`{"number":2,"html_url":"https://github.com/Sagoito/smith/issues/2","title":"Install","body":"Explain setup\n## Acceptance criteria\n- README.md contains \"Go\"" }`), nil
	case repositoryAPI + "/issues/2/comments?per_page=100&page=1":
		return []byte(`[{"body":"Read src/demo.go"}]`), nil
	case repositoryAPI + "/contents/src/demo.go?ref=base", repositoryAPI + "/contents/README.md?ref=base":
		return []byte(`{"type":"file","encoding":"base64","content":"b3JpZ2luYWw="}`), nil
	}
	return nil, session.ErrInput
}

func TestIssueBrief(t *testing.T) {
	for _, bad := range []string{"http://github.com/Sagoito/smith/issues/2", "https://github.com/Sagoito/other/issues/2", "https://github.com/Sagoito/smith/issues/2?x"} {
		if issueID(bad, session.Repository) != "" {
			t.Fatal(bad)
		}
	}
	r := &run{Engine: Engine{Host: issueHost{}}, Report: &session.Report{Target: &session.Target{Repository: session.Repository}, IssueURL: "https://github.com/Sagoito/smith/issues/2", BaseCommit: "base", Unattended: true}}
	if err := r.hydrate(t.Context()); err != nil {
		t.Fatal(err)
	}
	s, err := parse(r.Story)
	if err != nil || len(s.Criteria) != 1 || !strings.Contains(r.resolvedStory(), "Read src/demo.go") || strings.Count(r.Brief, "original") != 2 {
		t.Fatal(s, r.Brief, err)
	}
}

func TestIssueChecklist(t *testing.T) {
	for _, line := range []string{"- [ ]", "- [x]", "- [X]", "*"} {
		if got, err := parse(storyText("Document setup\n## Acceptance criteria\n" + line)); err == nil {
			t.Errorf("empty checklist item %q parsed as %+v, want invalid criteria", line, got)
		}
	}
	s, err := parse(storyText("Document setup\n### **Acceptance criteria:**\n- [ ] README.md contains \"Go\"\n* Second requirement"))
	if err != nil || len(s.Criteria) != 2 || bind(s.Criteria[0]).kind != "file" {
		t.Fatal(s, err)
	}
}
