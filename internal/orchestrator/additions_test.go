package orchestrator

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestAddedTests(t *testing.T) {
	const header = "package demo\n\nimport \"testing\"\n\n"
	const old = "func TestOld(t *testing.T) { t.Error(1) }\n"
	const extra = "func TestExtra(t *testing.T) { t.Log(2) }\n"
	base := header + old
	for _, tc := range []struct {
		name, before, after string
		want                []string
	}{
		{"file", "", header + extra, []string{"TestExtra"}},
		{"file observation", "", header + "import \"os\"\nfunc TestFile(t *testing.T) { _, _ = os.ReadFile(\"README.md\") }\n", []string{"TestFile"}},
		{"filepath observation", "", header + "import \"path/filepath\"\nfunc TestPath(t *testing.T) { t.Log(filepath.Join(t.TempDir(), \"file\")) }\n", []string{"TestPath"}},
		{"insert", base, header + extra + "\n" + old, []string{"TestExtra"}},
		{"append", base, base + "\n" + extra, []string{"TestExtra"}},
		{"multiple", "", header + old + extra, []string{"TestOld", "TestExtra"}},
		{"changed assertion", base, header + extra + strings.Replace(old, "Error", "Log", 1), []string{"TestExtra", "TestOld"}},
		{"edited", base, strings.Replace(base, "1", "2", 1), []string{"TestOld"}},
		{"changed signature", base, strings.Replace(base, "t *testing.T", "x *testing.T", 1), nil},
		{"helper edit", base + "func helper() {}\n", base + "func helper() { panic(1) }\n", nil},
		{"deleted", base, "", nil},
		{"renamed", base, header + extra, nil},
		{"duplicate", "", header + extra + extra, nil},
		{"setup", "", header + "func init() {}\n" + extra, nil},
		{"main", "", header + "func TestMain(t *testing.T) {}\n", nil},
		{"wrong signature", "", header + "func TestExtra(t,u *testing.T) {}\n", nil},
		{"skip", "", header + strings.Replace(extra, "Log", "Skipf", 1), nil},
		{"tag", "", "//go:build linux\n\n" + header + extra, nil},
		{"alias", "", strings.Replace(header, "import", "import .", 1) + extra, nil},
		{"added import", base, header + "import \"fmt\"\n" + old + extra, nil},
		{"malformed", "", header + "func TestA(", nil},
		{"no change", base, base, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := changedTests([]byte(tc.before), []byte(tc.after)).names(); !slices.Equal(got, tc.want) {
				t.Fatalf("changedTests = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestInspectTestUsesBase(t *testing.T) {
	t.Chdir(t.TempDir())
	const path = "demo_test.go"
	const source = "package demo\n\nimport \"testing\"\n\nfunc TestOld(t *testing.T) { t.Error(1) }\n"
	const addition = "\nfunc TestNew(t *testing.T) { t.Log(2) }\n"
	write := func(data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(source)
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=Tests", "-c", "user.email=t@example.org", "commit", "-qm", "base"}} {
		if _, err := git(t.Context(), args...); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want ...string) {
		t.Helper()
		if got := (&run{Engine: localEngine()}).inspectTest(t.Context(), "HEAD", path).names(); !slices.Equal(got, want) {
			t.Fatalf("inspectTest = %v, want %v", got, want)
		}
	}
	write(source + addition)
	check("TestNew")
	if err := os.Chmod(path, 0700); err != nil {
		t.Fatal(err)
	}
	check()
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	weaker := strings.Replace(source, "Error", "Log", 1)
	write(weaker)
	if _, err := git(t.Context(), "add", path); err != nil {
		t.Fatal(err)
	}
	write(weaker + addition)
	check("TestNew", "TestOld")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check()
	if err := os.Symlink("missing", path); err != nil {
		t.Fatal(err)
	}
	check()
}
