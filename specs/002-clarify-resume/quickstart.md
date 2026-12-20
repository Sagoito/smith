# M2 validation

## Reproduce the live check

Build Smith from the M2 branch outside the target. Use a fresh clone of
`6aaab7d` for the target so the agent cannot read the answer from M2 test
fixtures or this record. Follow the [M1 setup](../../docs/evaluations/m1/replay.md)
for credentials, tools and isolation. Each live run uses model quota.

1. Copy the unchanged [units story](../../docs/evaluations/m1/stories/units.md)
   outside the clone. From the clean clone run `smith run --headless /path/to/units.md`.
2. Require exit 3, a clean Git status and a question about the unit.
   Run `smith show ID` and check that the question matches.
3. Run `smith resume ID --answer milliseconds`. Compare the ID, saved story,
   question history, models and attempts in the report. Inspect the patch.
4. After review, run `make verify` in the candidate clone. Build its binary
   outside the clone. Exercise that binary in a separate clean fixture with
   a README and a passing Makefile verify target. Put the M2 scripted Codex
   executable from `testdata/fake-codex` first on PATH. Set `FAKE_LOG` to a
   fresh external file and `FAKE_STEPS="assess docs"`. Run the candidate on
   [docs.md](../../testdata/stories/docs.md). Check each printed attempt against
   the report duration divided by 1,000,000 with integer truncation. Check
   that the total uses ms and covers the attempts.

## Rehearsal record · 2026-12-20

macOS arm64, Go 1.27.5, Codex CLI 0.179.0-alpha.5.1. Both independent runs
paused before edits, kept the same ID across processes and recorded one
answer. Each used two read-only Luna assessments and one Sol implementation.
Neither asked the question again. Both returned exit 1 for human review.

| Runner | Active time | Finding |
| --- | ---: | --- |
| `fd65f71` | 50.45 s | The candidate converted JSON durations to milliseconds. The CLI still displayed no duration. Host checks passed, but the original criterion had no trusted assertion. |
| `62a4331` | 47.70 s | The CLI displayed elapsed time and retained the JSON format. A new regression test triggered review before host checks. Independent `make verify` passed. |

The first result failed the user-visible requirement. We updated the worker
instructions to check the requested interface and preserve unrelated contracts.
The second run used a fresh clone and the same story. A separate exercise
of the second candidate printed 8 ms for assessment, 3 ms for implementation
and 116 ms overall. Both attempt values matched the report. Two runs cannot
establish how reliably the instructions improve results. Neither candidate
patch is part of M2.

## Offline checks

Run `make test`, `go test -race ./...` and `make verify` (the vulnerability
check needs network access). Tests exercise opposite answers, follow-ups,
retry prompts, decline, time limits, concurrent resume and checkout drift.
Manual pseudo-terminal checks confirmed automatic prompting, successful
continuation and a resumable exit 3 after Ctrl-C at the question. A pipe
held open without input returned exit 3 without prompting. Linux amd64
was cross-compiled only.
