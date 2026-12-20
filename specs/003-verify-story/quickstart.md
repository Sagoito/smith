# Validation

Run `make tools`, `make test`, `go test -race ./...` and `make verify`.
The scripted executable tests dispatch and verdict handling. It does not
enforce OS isolation.

For live validation, build the binary outside a clean trusted clone. Install
the check tools in that clone. Run `smith run --headless testdata/stories/docs.md`
with authenticated Codex. Check the original Git status, candidate diff and
review report. Confirm the worker and reviewer use separate sessions. Exercise
a sibling write and a network request in the actual command sandbox.
