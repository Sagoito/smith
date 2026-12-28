package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestDoctorProbe(t *testing.T) {
	for mask := 0; mask < 16; mask++ {
		names := []string{"git", "go", "specify", "codex"}
		missing := map[string]bool{}
		for i, name := range names {
			missing[name] = mask&(1<<i) != 0
		}
		var out strings.Builder
		code := run([]string{"doctor"}, &out, func(name string) (string, error) {
			if missing[name] {
				return "", exec.ErrNotFound
			}
			return "/controlled/" + name, nil
		})
		want := 0
		if mask != 0 {
			want = 1
		}
		if code != want {
			t.Fatalf("mask %d exit %d", mask, code)
		}
		for _, name := range names {
			ok := false
			for line := range strings.Lines(out.String()) {
				if !strings.HasPrefix(line, name+":") {
					continue
				}
				if missing[name] {
					ok = strings.Contains(line, "PATH")
				} else {
					ok = strings.TrimSpace(line) == name+": /controlled/"+name
				}
			}
			if !ok {
				t.Fatalf("mask %d incorrect output for %s: %q", mask, name, out.String())
			}
		}
	}
}
