# Local CLI

From the repository root, run `make doctor` to inspect PATH for Go, Git, Codex
and optional Spec Kit. The check does not authenticate, start a model or change a repository.
For contributor setup see [CONTRIBUTING.md](../CONTRIBUTING.md).

Use `smith version` to identify a running binary when reporting a problem.
A plain local build prints `smith dev (unknown)`. To embed release and commit
identifiers, build with linker flags, for example:

```sh
go build -ldflags '-X main.version=v0.1.0 -X main.commit=abc1234' -o smith .
./smith version
```

This prints `smith v0.1.0 (abc1234)` without starting a run or contacting a service.

## Initialize a repository

Run `smith init` from the repository root. It writes only `smith.yaml`
in the current directory and refuses an existing path, including a
symlink. It launches no commands or models.

Replace `REPLACE_BASELINE` and `REPLACE_VERIFY` with the repository's
real commands. This runner requires `[make, verify]` in both lists.
You can add `[make, test]` before it in `verify`. Leave `setup` empty
unless preparation is needed. Check the [version 1 contract](../specs/015-smith-yaml/contracts/smith-yaml.md)
for approved commands. Review and commit the file before running Smith.
An unconfigured placeholder stops preflight before setup or assessment.

## Run a story

Start at the root of a trusted Smith checkout on macOS or Linux. Install Git,
Make, Python 3, the Go version in [go.mod](../go.mod) and Codex CLI.
Smith can run a story without `specify`.
Use an authenticated Codex CLI with sandbox support. A live run consumes
model usage. Build the runner outside the target checkout, use a fresh clone
and keep your story file outside the clone or committed.

The base commit must contain a regular [smith.yaml](../smith.yaml) file at
the repository root. See the [version 1 contract](../specs/015-smith-yaml/contracts/smith-yaml.md).
The host requires `make verify` for the baseline and as the final candidate
check. A repository can add `make test` before the candidate gate. Warm the Go
module cache with the commands below. Smith runs setup in a disposable
copy of the pinned tree before assessment, using an offline module proxy
and private build cache. It retains only the approved verification tools
for this run. A failed step stops the run before any model call.

The local CLI can run without a GitHub origin. Its preflight records
`local` for CI and checks the pinned revision, configuration and available
workspace capacity. Delivery and the daemon require a successful Verify run
for that exact main commit. The ten-second preflight limit covers intake and
the CI lookup. Setup and the full baseline share the active run budget.

Only an actionable assessment runs the baseline. Smith runs `make verify`
on a fresh snapshot of the pinned tree before creating a candidate. A failure
stops implementation. The private report records the base check separately
from the checks on the proposed change.

Each configured candidate command runs in a fresh sandbox snapshot built
from the pinned tree and the fingerprinted edits. Ignored files cannot
supply a passing check. Smith stops on missing commands, stale evidence
or runner failures. A diagnostic tied to a changed file can trigger a
correction. The engineer receives the failing command and a bounded,
redacted diagnostic with the location when known. The next attempt runs
every configured command again. Review and publication require checks for
that attempt and fingerprint. On recovery, Smith rechecks the retained
candidate and refuses stale evidence. Inspect the reported operator action
for baseline and infrastructure failures.

```sh
demo=$(mktemp -d) || exit 1
git clone --no-local . "$demo/repo" || exit 1
cd "$demo/repo" || exit 1
git remote remove origin || exit 1
go mod download || exit 1
go build -o "$demo/smith" . || exit 1
make tools || exit 1
"$demo/smith" run testdata/stories/help.md
```

Write a short description, a `## Acceptance criteria` heading and one dash
bullet per criterion. See [help](../testdata/stories/help.md) and
[documentation](../testdata/stories/docs.md). The pilot checks the two help
assertions and literal file requirements like `README.md contains "Install Go first".`
For changes to `main.go` or `cli.go` with natural-language criteria, Smith
can also build the candidate in a disposable sandbox and observe the version,
help and Doctor commands. The reviewer links each criterion to the exact
output and exit status. The private report's Coverage records supported,
contradicted and missing results with candidate fingerprints and check IDs.
An aggregate pass alone supplies no behavioral proof. Gaps, contradictions
and changes to verification or policy still require human review.
Inspect the retained checkout in every case.

Smith uses GPT-6 Luna for assessment and GPT-6.2 Sol for implementation.
A separate read-only reviewer defaults to the implementation model. Use
`SMITH_MODEL` for all stages or set `SMITH_ASSESS_MODEL`,
`SMITH_IMPLEMENT_MODEL` and `SMITH_REVIEW_MODEL` individually. Up to three
implementation corrections, fresh reviews and delivery share 30 minutes of
active time. Waiting for clarification pauses the clock.
Spec Kit supports development. It is not invoked during a run.

| Exit | Result |
| --- | --- |
| 0 | Local approval and, when requested, a PR ready for review |
| 1 | Failed or needs review. Inspect the reason and next action |
| 2 | Invalid input |
| 3 | Clarification needed. Answer the pending question with `smith resume` |
| 4 | Scope declined. Consider the smaller proposal |
| 124 / 130 | Deadline reached / interrupted |

Each started run prints a private JSON report path under the user configuration
directory in `smith/runs/<id>/`. Elapsed durations are in nanoseconds. Token
counts depend on provider events. Unavailable costs are null. Reports can include
local paths and check diagnostics. Smith also saves the original story and
clarification history there. Keep reports private.

## Run a GitHub issue

Use the full issue URL for the [authorized repository](delivery.md#authorize-a-target) and sign in with
`gh auth login`. Replace 42 with the intended issue number. The first command
reads GitHub and keeps the result local. The second authorizes publication
under the [delivery requirements](delivery.md).

```sh
smith run --headless https://github.com/Sagoito/smith/issues/42
smith run --deliver https://github.com/Sagoito/smith/issues/42
```

Smith saves the original title and body, parsed criteria, comments and
base-pinned file references privately. Use the story format above for
separate criteria. A plain request becomes one criterion. Comments and
referenced files supply context only. The limits are 256 KiB for the issue
and comments, 32 references and 64 KiB per text file.

Use the same [clarification commands](#answer-a-question) as for a file.
Resume keeps the saved assignment and delivery choice even after an issue
edit. Start a new run to use updated text. If intake fails, check the URL,
access and criteria before retrying.

## Exercise the built CLI

Smith can run a project-owned behavioral check before editing and on each
candidate. The assessor can select one matching Python file from the base
commit's `testdata/smith/` directory. The host builds the root Go CLI and
runs the original script in the verification sandbox. A mismatch goes back
to the engineer within the existing correction budget. A broken check or a
check already passing on the base stops the run. No selection skips this
extra check.

The [display check](../testdata/smith/show_active_ms.py) exercises saved reports
and looks for changes to a neighboring command. The [historical Doctor check](../testdata/smith/doctor_missing_path.py)
exercises the original four-tool requirement. See the [probe contract](../specs/008-behavior-probes/contracts/probe.md)
before adding a check. Only enable reviewed scripts in trusted projects.

Inspect the private report's Checks. Attempt zero describes the base.
Subsequent checks identify the candidate by fingerprint. A passing check can supply
[structured observations](../specs/009-criterion-evidence/contracts/observations.md)
for exact, unique story criteria. Plain text provides diagnostics only.
Uncovered criteria still require human review. See the [delivery guide](delivery.md)
for the rules on publishing test edits and blocked drafts.
Smith [replays isolated Go test additions and edits](../specs/018-regression-replay/spec.md)
in one package after required candidate checks. The private checks compare
the original suite before and after production edits, then run the selected
tests against both versions. An updated expectation can reverse the same
named failure. The reviewer must confirm the cause and preserved coverage.
Inspect Regression for the base, candidate, verdict, unavailable comparisons
and alternative check IDs. A setup error cannot establish regression proof.

## Answer a question

On a terminal Smith asks directly. Type an answer to continue. Blank input,
EOF or Ctrl-C at the question leaves the run paused. With piped input, use
`--interactive` to opt in. For unattended work use the following commands
with the run ID printed by Smith.

```sh
"$demo/smith" run --headless testdata/stories/units.md
id=REPLACE_WITH_PRINTED_RUN_ID
"$demo/smith" show "$id"
"$demo/smith" resume "$id" --question 1 --answer milliseconds
```

Use `resume "$id"` on a terminal to avoid putting answers in shell history.
An explicit answer never waits for more input. Use the printed question
number for follow-ups. Smith stops for review on a repeated question or
after three answers if another decision is needed. Time spent waiting for an answer
does not count toward the active time limit.

Return to the same clean checkout, branch and commit with the original
binary. Smith reuses the saved story and models. An assessment answer
triggers a fresh assessment. If the engineer asks after editing, leave
the printed candidate untouched. Smith checks the retained worktree and
verification inputs, then continues with the saved plan and decisions.
Each engineer call uses one of four attempts. A question on the last
attempt stops for inspection. After the answer, Smith checks the final
candidate and requests fresh independent review before publication.

If the checkout, candidate or trusted inputs changed, inspect the private
report and retained edits. For unattended questions, see
[daemon recovery](smithd.md#run-smithd). See the
[implementation rehearsal](../specs/022-implementation-pause/quickstart.md).

## Inspect a candidate

For an actionable story, Smith prints the retained worktree path as `Candidate:`.
Retrieve it again with `smith show "$id"`. From the source repository, set
`candidate` to that path and inspect both tracked and new files.

```sh
git -C "$candidate" status --short
git -C "$candidate" diff HEAD
```

Save the edits you want to keep before cleanup. Once the candidate is clean,
remove it with `git worktree remove "$candidate"`. Keep the private run report
if you want the evidence and verdict. Review is tied to the checked contents.
Further edits require fresh verification.

**Trust boundary.** Use only trusted Smith projects. The worktree shares Git
metadata with the source. Assessment and review run read-only. Implementation
uses workspace write access. Verification requires `codex sandbox -P :workspace`
and the installed Go toolchain. Smith downloads the vulnerability database
before running checks so they can run without direct network access. The sandbox
limits writes but can read files outside the worktree. Keep sensitive data
away from the host. A missing sandbox blocks verification.

See the [M3 rehearsal](../specs/003-verify-story/quickstart.md) for the live
review regression and the limits of scripted tests.
