package orchestrator

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"

	"smith/internal/sandbox"
	"smith/internal/session"
)

type failedCheck struct {
	sandbox.Workspace
	result sandbox.Output
}

func (w failedCheck) Execute(context.Context, string, string, ...string) (sandbox.Output, error) {
	return w.result, nil
}

func TestFailureAttribution(t *testing.T) {
	result := sandbox.Output{Exit: 1, Stdout: []byte("checking..."), Stderr: []byte("main.go:1:2: undefined name")}
	r := localRun(&session.Report{ChangedPaths: []string{"main.go"}})
	r.Sandbox = failedCheck{result: result}
	check, err := r.check(t.Context(), "", 1, "candidate", "build", "go", "build", ".")
	if err != nil || check.Diagnostic != string(result.Stderr) {
		t.Fatalf("got %+v, %v, want the location from stderr", check, err)
	}
	for _, tc := range []struct {
		name, command, stdout, stderr string
		exit                          int
		want                          string
	}{
		{"unrelated build", "go", "other.go:1:2: undefined name", "", 1, "inspect the build"},
		{"late service failure", "go", strings.Repeat("x", 2048), "proxy unavailable", 1, "service unavailable"},
		{"probe stderr", "python3", "mismatch", "proxy unavailable", probeMismatch, "service unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := localRun(&session.Report{ChangedPaths: []string{"main.go"}})
			r.Sandbox = failedCheck{result: sandbox.Output{Exit: tc.exit, Stdout: []byte(tc.stdout), Stderr: []byte(tc.stderr)}}
			_, err := r.check(t.Context(), "", 1, "candidate", "probe", tc.command)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want operator action containing %q", err, tc.want)
			}
		})
	}
}

func TestDiagnostic(t *testing.T) {
	for _, raw := range []string{
		"token=PRIVATE_CREDENTIAL",
		"Authorization: Bearer PRIVATE_CREDENTIAL",
		"Authorization: Basic PRIVATE_CREDENTIAL",
		"Authorization: Token PRIVATE_CREDENTIAL",
		"--token PRIVATE_CREDENTIAL",
		`{"password":"abc\" PRIVATE_CREDENTIAL"}`,
		`--header 'Authorization: Bearer PRIVATE_CREDENTIAL'`,
		"password='PRIVATE_CREDENTIAL value'",
		`"api_key": "PRIVATE_CREDENTIAL value"`,
		"https://user:PRIVATE_CREDENTIAL@example.org",
		"token=" + strings.Repeat("x", 3000) + "PRIVATE_CREDENTIAL",
	} {
		got := diagnostic("main.go:3:4: " + raw)
		if strings.Contains(got, "PRIVATE_CREDENTIAL") || !strings.Contains(got, "[redacted]") || !strings.HasPrefix(got, "main.go:3:4: ") {
			t.Errorf("diagnostic for %q got %q, want location and redaction", raw, got)
		}
	}
	got := diagnostic("main.go:3:4: " + strings.Repeat("é", 1100))
	if len(got) > 1027 || !utf8.ValidString(got) || !strings.HasPrefix(got, "main.go:3:4: ") {
		t.Errorf("got %d bytes, want bounded UTF-8 with the location", len(got))
	}
}
