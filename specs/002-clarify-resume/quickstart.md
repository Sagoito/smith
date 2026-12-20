# Validation

Run `make test`, `go test -race ./...` and `make verify`.
Follow the [M1 rehearsal](../../docs/evaluations/m1/replay.md) in a fresh disposable
clone. Use the units story and `smith run --headless story.md`. Require exit 3,
unchanged Git status, then `smith show ID` and `smith resume ID --answer milliseconds`.
Check the same report, decision history and candidate diff. Build the candidate
and exercise it with a fake agent. Verify elapsed output directly. M1 has no
trusted time-unit assertion, so expect needs_review, never automatic approval.
