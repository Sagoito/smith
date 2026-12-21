# Rehearsal

Run `make test` and `make verify`. Offline tests exercise real Git objects
and scripted remote responses. They cannot establish GitHub permissions.

For an authorized live story use a clean, current main checkout, installed
verification tools, authenticated Git and GitHub CLI. Run
`smith run --deliver story.md` and inspect `smith show ID`. Compare the
draft revision with the reported commit and Verify run. Inspect any failed
write before taking further action. A human decides whether to merge.

## 2026-12-21 offline results

Passed `make test`, `go test -race -count=1 ./...`, `make verify` and
a Linux amd64 cross-build on macOS. TestDelivery covers 16 scenarios including
clarification, stale and skipped checks, one repair, a rejected repair,
an exhausted correction budget and a rerun. TestPublish uses a real bare
remote and checks the index, executable mode, deletion and branch lease.

GitHub CLI was signed out during development. Real PR creation, rerun and
readiness through the Smith binary still need an authorized live rehearsal.
