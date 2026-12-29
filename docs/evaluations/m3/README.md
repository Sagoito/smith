# M3 CLI delivery trials

These assignments were selected before the first run. Use the same criteria
for the story-file baseline and the later issue runs.

| Assignment | Expected observations |
| --- | --- |
| [#67](https://github.com/Sagoito/smith/issues/67) | A new Go test exercises `smith version --short` with default and injected versions. Expect one line containing only the version. Check the original version output and invalid arguments separately. |
| [#68](https://github.com/Sagoito/smith/issues/68) | Update the existing Doctor test. With only Specify missing, expect `specify: missing (optional for running Smith)` and exit 0. Check a missing required tool and installed paths too. |
| [#69](https://github.com/Sagoito/smith/issues/69) | Follow the README example on a paused run. Show the pending question number, confirm the run still awaits an answer and resume with that number. |

## First delivery baseline

On 2026-12-29 I ran [#67](https://github.com/Sagoito/smith/issues/67) from
clean `main` at `fc2679c94ef2daa78f3372848b0ab5f5c427de64` after
[Verify](https://github.com/Sagoito/smith/actions/runs/52566938231) passed.
I saved the issue body as `../0.md` and ran
`time ../smith run --deliver --headless ../0.md` in the authorized clone.
GitHub and Codex access worked. The trial took 7 minutes 23 seconds.
The operator prepared the checkout and launched the run. There were no
answers, manual edits, retries by the operator or gate overrides.

Smith reached independent review. The base and candidate passed `make verify`.
The reviewer approved the change, but Smith returned `needs_review` with
`AC1: no trusted assertion`. The current gate could not establish the
short version output from the natural-language criterion. Smith retained
the candidate locally and used zero CI cycles. No PR was opened.
This blocker informs [criterion evidence](https://github.com/Sagoito/smith/issues/56)
and [draft publication](https://github.com/Sagoito/smith/issues/58).

## Repeat the baseline

Use an authorized account with Git push and GitHub CLI access to the public
Smith repository. Sign in to Codex and install the prerequisites in the
[CLI guide](../../cli.md) and [delivery guide](../../delivery.md). A live
trial consumes model usage and may publish a draft. Use a fresh clone with
a clean `main` and passing Verify for its exact commit. Smith checks the
remote before delivery.

The commands fetch the current issue body. Compare it with the original
assignment before running.

```sh
demo=$(mktemp -d) || exit 1
git clone https://github.com/Sagoito/smith.git "$demo/repo" || exit 1
cd "$demo/repo" || exit 1
git rev-parse HEAD
make doctor
go mod download
make tools
go build -o ../smith .
gh issue view 67 --json body --jq .body > ../0.md
time ../smith run --deliver --headless ../0.md
```

Inspect the printed outcome and private report. Record the last stage,
elapsed time, interventions and any blocker or PR. Keep raw reports,
candidate files and transcripts private. Check the actual draft and CI
before counting a delivery. A human decides whether to merge.
