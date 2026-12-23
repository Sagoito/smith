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
