# Evidence and limits

Both [009 replays](../009-criterion-evidence/results.md) preserved the
original root tests. Doctor inserted a function and Show added a file.
The [Go testing contract](https://pkg.go.dev/testing) defines test entry
points and special setup. Use [parser](https://pkg.go.dev/go/parser)
to find declarations, and compare source bytes to preserve comments,
directives and existing test bodies. Diff line counts cannot establish this.

A function can call a helper that skips a test. Static checks do not prove
execution. For the next experiment compare [named test events](https://pkg.go.dev/cmd/test2json)
on independent source views and reject missing, skipped or build-only runs.

## Execution controls

In a temporary module using Go 1.27.5, run
`go test -json -count=1 -run '^TestNew$' .` for one function
`func TestNew(t *testing.T)` at a time. Compare the exit code and named
terminal events. For the absent case rename the function to TestOther.

| Body or variation | Exit | Named terminal events |
| --- | --- | --- |
| t.Log("ok") | 0 | pass |
| t.Error("wrong value") | 1 | fail |
| t.Fatal("missing tool") | 1 | fail |
| panic("oops") | 1 | fail |
| t.Skip("missing tool") | 0 | skip |
| t.Run("child", func(t *testing.T) { t.Skip() }) | 0 | child skip, parent pass |
| missing() with no definition | 1 | none, package build failure |
| Absent | 0 | none |

A successful package exit can hide missing tests and skipped children.
Require named runs with terminal events, including subtests, and check
the package outcome. A named base failure can equally indicate an
assertion, a setup problem or a panic. Keep that observation distinct
from a demonstrated behavioral mismatch. Preserve independent probes
and give reviewers access to bounded failure diagnostics.
