package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"smith/internal/session"
)

func TestAPI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	started := make(chan string, 1)
	h := handler(home, func(id string) { started <- id })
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
