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

## First issue delivery

On 2027-01-01 I ran [#67](https://github.com/Sagoito/smith/issues/67)
from clean `main` at `f052e5124971a42f624f9e8a6248c3c09dc02845` after
[base Verify](https://github.com/Sagoito/smith/actions/runs/52994886562)
passed. Smith opened [draft #77](https://github.com/Sagoito/smith/pull/77)
at [42102f94585bb03f68286d4826c1e1e259a7bd2f](https://github.com/Sagoito/smith/commit/42102f94585bb03f68286d4826c1e1e259a7bd2f).
The [criterion table and independent approval](https://github.com/Sagoito/smith/pull/77#issuecomment-8282168871)
refer to that revision. All seven required jobs passed in
[Verify attempt 1](https://github.com/Sagoito/smith/actions/runs/53145635942/attempts/1).
Smith requested human review and exited 0.

| Criterion | Observed evidence |
| --- | --- |
| AC1 | The default and linked short forms printed only the version and newline with exit 0. |
| AC2 | Both original version outputs retained their commits. Both extra-argument cases exited 2. |
| AC3 | All 312 original named outcomes matched. `TestVersionShort` failed on the base because the short form exited 2 with usage. It passed on the candidate. |

Elapsed time was 17 minutes 10 seconds. I prepared the clone and launched
Smith with Codex. Assessment, implementation and independent review each
ran once. The baseline and candidate passed `make verify`. There were no
answers, manual code edits, repairs, reruns or gate overrides.

I separately built the base and proposed commit from Git archives. With
default settings and with version `v2.3.4` and commit `123abcd`, the full
version output matched byte for byte. The short form exited 2 on base.
On the candidate it printed `dev` or `v2.3.4` followed by one newline.
`--help` exited 0 on both revisions. Extra arguments and an unknown flag
exited 2 on the candidate. I reran `TestVersionShort` on the proposed commit.

This counts as the first of three reviewable deliveries. The feature commit
is unsigned. GitHub requires a verified signature and an approving review
for merge. The merge decision remains with a human.

### Repeat the issue run

Use the fresh checkout and setup commands above through `go build`.
Confirm the issue and the passing Verify run for the checked-out SHA.

```sh
gh issue view 67
gh run list --workflow verify.yml --branch main --commit "$(git rev-parse HEAD)"
time ../smith run --deliver --headless https://github.com/Sagoito/smith/issues/67
id=REPLACE_WITH_PRINTED_RUN_ID
../smith show "$id"
```

Compare the reported revision with the PR head, evidence comment and CI
attempt. In a separate checkout of that revision, build the binary and
exercise both version forms, including the linked build. Keep the report
private and leave the PR for human review.
