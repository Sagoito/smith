# Smith

Smith runs engineering stories through a local development CLI or a headless HTTP daemon. The target is a
draft pull request with evidence for each acceptance criterion and a human merge decision.

Smith implements one story in a separate Git worktree. Smith runs checks
in the Codex sandbox and asks a fresh read-only session to review the result.
By default the patch stays local. With `--deliver`, Smith can publish a draft
and request human review after CI passes. A human owns the merge.

See the [product vision](docs/vision.md) for the intended workflow and current priorities.

## Try it

From the repository root, run `make doctor`. It checks whether Go, Git, Codex and
Spec Kit are on PATH. It does not authenticate, start a model or change a repository.
Use `make test` for the offline suite.

Use `smith version` to identify a running binary when reporting a problem.
A plain local build prints `smith dev (unknown)`. To embed release and commit
identifiers, build with linker flags, for example:

```sh
go build -ldflags '-X main.version=v0.1.0 -X main.commit=abc1234' -o smith .
./smith version
```

This prints `smith v0.1.0 (abc1234)` without starting a run or contacting a service.

For a new machine, install Git, Make, Python 3, the Go version in [go.mod](go.mod), Codex CLI
and uv. The Spec Kit project files are already checked in. Install the matching CLI
and pinned verification tools once.

```sh
export PATH="$HOME/.local/bin:$PATH"
uv tool install --python 3.12 'git+https://github.com/github/spec-kit.git@v1.5.1'
make doctor
make tools
make verify
```

Verification runs formatting, build, vet, tests, lint, reachable vulnerability
analysis and a working-directory secret scan. The vulnerability database requires
network access. Tools live in the ignored `.smith/bin/` directory.

## Run a story

Use an authenticated Codex CLI. A live run consumes model usage. Build the runner
outside the target checkout, use a fresh clone and keep your story file outside
the clone or committed. Run from the repository root after installing the tools.

```sh
demo=$(mktemp -d)
go build -o "$demo/smith" .
git clone --no-local . "$demo/repo"
cd "$demo/repo" || exit 1
git remote remove origin
make tools
"$demo/smith" run testdata/stories/help.md
```

Write a short description, a `## Acceptance criteria` heading and one dash
bullet per criterion. See [help](testdata/stories/help.md) and
[documentation](testdata/stories/docs.md). The pilot checks the two help
assertions and literal file requirements like `README.md contains "Install Go first".`
Criteria outside these forms need human review. Changes to tests, verification
or policy also trigger review. Inspect the retained checkout in every case.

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

## Exercise the built CLI

Smith can run a project-owned behavioral check before editing and on each
candidate. The assessor can select one matching Python file from the base
commit's `testdata/smith/` directory. The host builds the root Go CLI and
runs the original script in the verification sandbox. A mismatch goes back
to the engineer within the existing correction budget. A broken check or a
check already passing on the base stops the run. No selection skips this
extra check.

The [display check](testdata/smith/show_active_ms.py) exercises saved reports
and looks for changes to a neighboring command. The [Doctor check](testdata/smith/doctor_missing_path.py)
controls which tools are available. See the [probe contract](specs/008-behavior-probes/contracts/probe.md)
before adding a check. Only enable reviewed scripts in trusted projects.

Inspect the private report's Checks. Attempt zero describes the base.
Subsequent checks identify the candidate by fingerprint. A passing check can supply
[structured observations](specs/009-criterion-evidence/contracts/observations.md)
for exact, unique story criteria. Plain text provides diagnostics only.
Uncovered criteria and changes to tests still require human review.
When Smith recognizes [new Go tests](specs/010-test-additions/spec.md),
the review reason names them. When all criteria have evidence and the
additions are in one package, Smith also [replays tests](specs/011-test-execution/spec.md)
in disposable source directories. The private checks compare the original
suite before and after production edits, then run the added tests against
both versions. Inspect the base failure to distinguish a regression from
a setup error. Inconclusive results stay in human review.

## Answer a question

On a terminal Smith asks directly. Type an answer to continue. Blank input,
EOF or Ctrl-C at the question leaves the run paused. With piped input, use
`--interactive` to opt in. For unattended work use the following commands
with the run ID printed by Smith.

```sh
"$demo/smith" run --headless docs/evaluations/m1/stories/units.md
id=REPLACE_WITH_PRINTED_RUN_ID
"$demo/smith" show "$id"
"$demo/smith" resume "$id" --question 1 --answer milliseconds
```

Use `resume "$id"` on a terminal to avoid putting answers in shell history.
An explicit answer never waits for more input. Use the printed question
number for follow-ups. Smith stops for review on a repeated question or
after three answers if another decision is needed. Time spent waiting for an answer
does not count toward the active time limit.

Return to the same clean checkout, branch and commit. Smith reuses the saved
story and model assignments even if the source file or environment changes.
CLI resume handles saved clarifications only. Daemon crash recovery is described below. See the
[M2 rehearsal](specs/002-clarify-resume/quickstart.md).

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

See the [M3 rehearsal](specs/003-verify-story/quickstart.md) for the live
review regression and the limits of scripted tests.

## Deliver a story

Use a clean checkout of current `main` with the public HTTPS origin
`https://github.com/Sagoito/smith.git`. The local demo above removes its
origin, so use a separate clone. Install the verification tools, authenticate
Git for noninteractive pushes and sign in to GitHub CLI with `gh auth login`.
The host needs permission to push branches, manage and comment on PRs,
and read and rerun Actions. Host GitHub CLI calls use the stored login and
honor `GH_CONFIG_DIR` and `XDG_CONFIG_HOME`. Smith keeps both settings out
of agent and sandbox environments and does not forward token variables.

```sh
gh auth status
smith run --deliver /path/to/story.md
smith show "$id"
```

Delivery publishes the patch, branch and review evidence to the public
`Sagoito/smith` repository. Submit only changes intended for public review.
Smith checks the repository, fork status and main revision before model use
and again before publication. Assumptions and diagnostics stay in the local report.

This choice survives clarification. After local approval Smith pushes a new
`codex/smith-<id>` branch, opens a draft and waits for Verify. A recognized
network interruption can trigger one rerun. A diagnostic on a changed file
can instead trigger repair with fresh checks and independent review. Both
paths share a hard limit of two CI cycles. A diagnostic outside the changed
files stops automation even if a network error appears in the same log.

Smith verifies file criteria against the proposed Git tree before pushing
through the validated `origin` remote. Ignored files cannot supply evidence.
After CI passes, Smith posts a verification comment and confirms its creation
before requesting human review. The PR description remains editable.

If delivery stops, inspect the reported branch, revision and PR before taking
action. A reserved cycle can mean a write was interrupted. Smith never replays
an uncertain write. Use the private report to compare exact criteria and
decisions with the check IDs in the PR. See the [M4 rehearsal](specs/004-deliver-story/quickstart.md).

## Run smithd

Use a trusted, clean checkout of current main with the same repository,
tools and stored host credentials as [delivery](#deliver-a-story).
Build the daemon outside the checkout. The default socket lives under
the user's configuration directory in `smith/smithd.sock`. To choose a
shorter path in a private directory, start it with the following commands.

```sh
go mod download
go build -o "$HOME/.local/bin/smithd" ./cmd/smithd
smithd -socket "$HOME/.smithd.sock"
```

From another terminal, submit one issue or replace `issue_url` with
`prompt` and a story. Submitting a run authorizes model usage, a branch
push, a draft PR and a verification comment. Keep the socket private.
The daemon leaves the PR in draft for a human.

```sh
curl --unix-socket "$HOME/.smithd.sock" http://localhost/runs \
  -H 'Content-Type: application/json' \
  -d '{"repo":"Sagoito/smith","issue_url":"https://github.com/Sagoito/smith/issues/42"}'
id=REPLACE_WITH_RETURNED_SESSION_ID
curl --unix-socket "$HOME/.smithd.sock" "http://localhost/runs/$id"
curl --unix-socket "$HOME/.smithd.sock" -X POST "http://localhost/runs/$id/stop"
```

A successful submission returns HTTP 202 and `session_id`. GET returns
the private report including `Outcome`, `Evidence`, `Checks` and `Delivery`.
Stop is terminal. It bypasses the worker lock and cancels the command group.
Restart the daemon in the original checkout to recover unfinished runs,
or use `smithd -worker "$id"` to wake a single interrupted worker.
Recovery preserves the original 30-minute deadline. Inspect any uncertain
external writes before taking further action.

Use the [story format](#run-a-story) for independently checkable criteria.
A plain prompt becomes one criterion. Unsupported assertions still require
a human. Issue intake includes the title, body, paginated comments and
referenced text files at the base commit. The brief records unavailable
files. Intake allows 256 KiB for the issue and comments, up to 32 file
references and 64 KiB per text file. Unattended verification uses an
isolated source snapshot with the same limits as test replay. Review rules
come from the base Git tree. Protected changes produce
`REQUIRES_HUMAN_REVIEW` and block publication.

Keep the private run directory outside Git. It contains the authoritative
SQLite journal in `events.db`, a JSON export and any retained candidate.
The existing CLI is a local development wrapper with its own interactive
clarification and delivery options.

## Change how Smith works

| Responsibility | Where to edit |
| --- | --- |
| Decide whether to proceed, clarify or decline | [Assessor](agents/assessor/instructions.md) |
| Implement the story and respond to a failed check | [Engineer](agents/engineer/instructions.md) and [corrections](agents/engineer/correction.md) |
| Judge the patch and explain the verdict | [Reviewer](agents/reviewer/instructions.md) |
| Trace observable behavior during implementation and review | [Behavioral verification](skills/behavioral-verification/SKILL.md) |
| Inspect the diff and evaluate evidence | [Code review](skills/code-review/SKILL.md) |
| Enforce permissions, budgets and completion rules | [Go workflow](internal/orchestrator/) |

[Common instructions](agents/common.md) apply to all three roles. Smith embeds
the Markdown at build time. Rebuild the runner after an instruction change.
Each report records `InstructionVersion`. Resume a paused story with the
original binary if the instructions have changed. Candidate edits to roles
or skills require human review.

When changing guidance, include a case that demonstrates the behavior.
See the [review regression](specs/003-verify-story/quickstart.md#reproduce-the-display-regression).

## Engineering evaluations

The [handoff trials](specs/007-feature-handoff/results.md) found two changes
to unrelated command output despite positive reviews. See the
[optional run metrics](docs/run-metrics.md) for comparing feature trials.

The [M1 live evaluation](docs/evaluations/m1/README.md) records six stories,
token usage, an unsuccessful run and a verification regression. Follow its
replay guide when comparing future versions. A file assertion that already
matched before editing needs review unless the change adds another occurrence.

## Roadmap

| Milestone | Outcome |
| --- | --- |
| M0 · Bootstrap | Development tools, specification, governance and checks |
| M1 · [Run one story](specs/001-run-story/spec.md) | Local result with scope decision, bounded execution and evidence |
| M2 · [Clarification](specs/002-clarify-resume/spec.md) | Ask, pause and resume the same run in interactive or headless mode |
| M3 · [Verification](specs/003-verify-story/spec.md) | Managed worktrees, sandboxed execution and independent review |
| M4 · [Delivery](specs/004-deliver-story/spec.md) | Draft PR, bounded CI repair and human review |
| M5 · [Behavioral verification](specs/005-verify-behavior/spec.md) (proposed) | Deliver code with independent evidence and additive regression tests |

The [M5 autonomy audit](docs/evaluations/m5/README.md) compares two live code
stories with independent checks and identifies where Smith still needs help.

Use Smith for its own development as each capability becomes reliable.
Read the [architecture](docs/architecture.md) and [constitution](.specify/memory/constitution.md)
before proposing changes.

## Reproducing Verify

After `make tools`, run `make quality`, `make tests`, `make security`,
`make build-linux`, `make build-macos` or `make acceptance` separately.
`make verify` runs all six. Tests and acceptance partition the race suite.
Both build jobs cross-compile from Ubuntu. The Linux job also runs the
[distribution rehearsal](docs/release.md) with pinned GoReleaser via `make snapshot`.
Smith requires six successes and the aggregate `verify` in the same attempt.
