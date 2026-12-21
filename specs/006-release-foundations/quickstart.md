# Implementation rehearsal

The following commands describe the draft implementation. The M4 baseline
does not yet provide the version command, split checks or release configuration.
See [observations from the actual trials](trials.md).

1. Build the runner from a reviewed commit outside the target checkout. Use
   a fresh disposable clone with no remote, a valid local Spec Kit pointer
   and installed verification tools. Pass the chosen story to
   `smith run --headless /absolute/path/to/story.md`. Record any question
   before answering it. Use `smith show ID` to recover the retained path.
2. Inspect tracked and untracked changes. Check for changes to policy before
   running any scripts. Do not copy raw reports or tokens to a PR.
3. Run `make test` and `make verify`. Rebuild once with default metadata and
   once with `go build -ldflags="-X main.version=v0.1.0 -X main.commit=abc1234"`.
   Check the [CLI contract](contracts/delivery.md), including help and extra args.
4. Run actionlint and each independent job. Simulate failure, skipped,
   cancelled and missing results at every input. Check actual job discovery
   on a draft PR. Fail the pilot if any acceptance group silently selects zero
   tests or if the aggregate is green after an upstream failure.
5. In a disposable checkout with a recognized remote URL and disabled network
   writes, run `goreleaser check` and
   `goreleaser release --snapshot --clean --skip=publish`. Use an empty disposable
   output directory. Compare exact filenames to the matrix, then run
   `shasum -a 256 -c SHA256SUMS` in dist. Extract the native archive and run
   `smith version`. Corrupt a copy of one named file and require failure.
6. Simulate the release state machine with fake API responses. Cover missing
   authority, ordinary and release merges, two successive versions, an older
   queued run, mismatched SHA, partial upload, conflicting digest, lost response
   and duplicate events. Require zero unauthorized writes.
7. Only after owner approval of release settings, verify one real proposal,
   review its version and notes, confirm required checks, and have a human
   merge. Independently download and verify the private assets. Record the
   release URL and commit. Until then label publication unverified.
