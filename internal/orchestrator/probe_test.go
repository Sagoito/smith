package orchestrator

import (
	"os"
	"reflect"
	"testing"

	"smith/internal/session"
)

func TestCommittedProbes(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("testdata/smith", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile("testdata/smith/"+name, []byte("pass"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("doctor.py")
	write("other.sh")
	write("space name.py")
	if err := os.Symlink("doctor.py", "testdata/smith/link.py"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "base"}} {
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	write("untracked.py")
	got, err := localEngine().Sandbox.Probes(t.Context(), "HEAD")
	if err != nil || !reflect.DeepEqual(got, []string{"doctor.py"}) {
		t.Fatalf("probeNames() = %v, %v", got, err)
	}
}

func TestProbeObservations(t *testing.T) {
	const output = `["smith_v1",["First","one"],["Second","two"]]`
	base := session.Check{ID: "0-probe", Fingerprint: "original", Exit: probeMismatch, Diagnostic: "missing"}
	current := session.Check{Attempt: 2, ID: "2-probe", Fingerprint: "patch", Diagnostic: output}
	for _, tc := range []struct {
		name   string
		change func(*session.Check, *session.Check)
	}{
		{"missing mismatch", func(b, c *session.Check) { b.Exit = 0 }},
		{"stale base", func(b, c *session.Check) { b.Fingerprint = "other" }},
		{"stale patch", func(b, c *session.Check) { c.Fingerprint = "other" }},
		{"old attempt", func(b, c *session.Check) { c.Attempt = 1 }},
		{"failed", func(b, c *session.Check) { c.Exit = 10 }},
		{"legacy", func(b, c *session.Check) { c.Diagnostic = "ok" }},
		{"duplicate", func(b, c *session.Check) { c.Diagnostic = `["smith_v1",["First","one"],["First","two"]]` }},
		{"malformed", func(b, c *session.Check) { c.Diagnostic = `["smith_v1",["First","one"],["Second"]]` }},
		{"empty", func(b, c *session.Check) { c.Diagnostic = `["smith_v1",["First"," "]]` }},
		{"other version", func(b, c *session.Check) { c.Diagnostic = `["smith_v2",["First","one"]]` }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, c := base, current
			tc.change(&b, &c)
			r := localRun(&session.Report{BaseCommit: "original", Checks: []session.Check{b, c}})
			if got := r.probeObservations(2, "patch"); len(got) != 0 {
				t.Errorf("unexpected observations %v", got)
			}
		})
	}
	r := localRun(&session.Report{BaseCommit: "original", Checks: []session.Check{base, current}})
	if got := r.probeObservations(2, "patch"); got["Second"] != "two" || got["First"] != "one" || got["First plus more"] != "" {
		t.Fatalf("observations = %v", got)
	}
}
