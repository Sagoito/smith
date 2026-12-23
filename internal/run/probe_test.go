package run

import (
	"os"
	"reflect"
	"testing"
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
	got, err := probeNames(t.Context(), "HEAD")
	if err != nil || !reflect.DeepEqual(got, []string{"doctor.py"}) {
		t.Fatalf("probeNames() = %v, %v", got, err)
	}
}

func TestProbeObservations(t *testing.T) {
	const output = `["smith_v1",["First","one"],["Second","two"]]`
	base := Check{ID: "0-probe", Fingerprint: "original", Exit: probeMismatch, Diagnostic: "missing"}
	current := Check{Attempt: 2, ID: "2-probe", Fingerprint: "patch", Diagnostic: output}
	for _, tc := range []struct {
		name   string
		change func(*Check, *Check)
	}{
		{"missing mismatch", func(b, c *Check) { b.Exit = 0 }},
		{"stale base", func(b, c *Check) { b.Fingerprint = "other" }},
		{"stale patch", func(b, c *Check) { c.Fingerprint = "other" }},
		{"old attempt", func(b, c *Check) { c.Attempt = 1 }},
		{"failed", func(b, c *Check) { c.Exit = 10 }},
		{"legacy", func(b, c *Check) { c.Diagnostic = "ok" }},
		{"duplicate", func(b, c *Check) { c.Diagnostic = `["smith_v1",["First","one"],["First","two"]]` }},
		{"malformed", func(b, c *Check) { c.Diagnostic = `["smith_v1",["First","one"],["Second"]]` }},
		{"empty", func(b, c *Check) { c.Diagnostic = `["smith_v1",["First"," "]]` }},
		{"other version", func(b, c *Check) { c.Diagnostic = `["smith_v2",["First","one"]]` }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, c := base, current
			tc.change(&b, &c)
			r := Report{BaseCommit: "original", Checks: []Check{b, c}}
			if got := r.probeObservations(2, "patch"); len(got) != 0 {
				t.Errorf("unexpected observations %v", got)
			}
		})
	}
	r := Report{BaseCommit: "original", Checks: []Check{base, current}}
	if got := r.probeObservations(2, "patch"); got["Second"] != "two" || got["First"] != "one" || got["First plus more"] != "" {
		t.Fatalf("observations = %v", got)
	}
}
