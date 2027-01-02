package main

import (
	"encoding/json"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"smith/internal/session"
)

// Verification snapshots have no Git metadata. Queue needs a real HEAD.
func initRepository(t *testing.T) {
	t.Helper()
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"remote", "add", "origin", "https://github.com/Sagoito/smith.git"},
		{"add", "."},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "fixture"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
}

func TestAPI(t *testing.T) {
	t.Setenv("SMITH_REPOSITORY", "Sagoito/smith")
	t.Setenv("SMITH_PUBLISHER", "Sagoito")
	home := t.TempDir()
	repo := t.TempDir()
	t.Chdir(repo)
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	initRepository(t)
	started := make(chan string, 1)
	h := handler(repo, func(id string) { started <- id })
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s got %d: %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	call("POST", "/runs", `{"repo":"other","prompt":"x"}`, 400)
	call("POST", "/runs", `{"repo":"Sagoito/smith","prompt":"x","issue_url":"x"}`, 400)
	b := call("POST", "/runs", `{"repo":"Sagoito/smith","prompt":"explain docs"}`, 202)
	var data map[string]string
	if err := json.Unmarshal([]byte(b), &data); err != nil {
		t.Fatal(err)
	}
	id := <-started
	if id != data["session_id"] {
		t.Fatal(b)
	}
	call("GET", "/runs/"+id, "", 200)
	call("POST", "/runs/"+id+"/stop", "", 202)
	if _, err := session.Wake(id); err == nil {
		t.Fatal("lost stop before dispatch")
	}
}
