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

## 2026-12-21 live delivery

Built Smith from `20d1666` and ran `smith run --headless --deliver story.md`
in a clean clone of main at `3cc86fd`. The story requested a command to list
untracked, non-ignored files in the README candidate inspection example.

Smith assessed the story, implemented the change, passed local verification
and obtained independent approval. It opened [PR #5](https://github.com/Sagoito/smith/pull/5)
as a draft at `731cdde`. After [Verify](https://github.com/Sagoito/smith/actions/runs/50764326348)
passed on the first attempt, Smith updated the evidence and marked the PR
ready for human review. The run took 168 seconds and left the source clean.

The PR contained one added line. A separate check with a new file and an
ignored file confirmed the command listed only the new file. The automated
criterion checked the literal command text. This run exercised no retry,
repair or merge. Reruns and repairs have scripted coverage only.

## Post-review regression checks

Run `go test ./internal/orchestrator -run 'TestDelivery|TestPublish|TestClassify'`.
The scripted suite now covers mixed tracked and ignored files, a mismatched
blob count, Git push URL rewriting, unrelated diagnostics in mixed logs,
human edits during CI and an unconfirmed evidence comment. The CLI suite
checks the recorded summaries for both help flags.

The live run above predates the switch to a separate evidence comment.
The revised handoff has been tested with scripted GitHub responses.
