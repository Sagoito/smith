# Story to pull request

**Decision record for the first release** · The platform's own Go repository is its first target. One engineer submits a story with acceptance criteria. The expected result is a pull request a human can review, with evidence for each criterion. A blocked run reports what it needs and preserves the work.

See the [product vision](vision.md) and [roadmap](roadmap.md) for planned
changes. The numbered specifications record historical decisions. Use the
current implementation and the constitution for execution rules.

## Stack and ownership

| Component | Responsibility |
| --- | --- |
| Go CLI | Own the run, invoke Codex directly and collect evidence. Manage the worktree and optional PR delivery. |
| Spec Kit | Maintain the constitution, specs, plans and tasks during development. The runner invokes Codex directly. |
| Codex CLI | Investigate, plan, implement and explain decisions. Use a fresh invocation for review. |
| Git worktree and Codex sandbox | Separate task files and restrict agent commands. Keep branch creation and publication with the host. |
| Human reviewer | Resolve material ambiguity, review the final diff and decide whether to merge. |

Go fits a CLI supervising external processes. Keep provider flags and event formats at the integration boundary. Call Codex directly for structured outcomes and usage. See the [M1 decision](../specs/001-run-story/research.md). Avoid a second workflow database or a second scheduler.

## Package boundaries

The [CLI](../cli.go) wires the drivers. Production dependencies are checked
by [TestArchitecture](../architecture_test.go) during ordinary Go tests.

| Package | Responsibility |
| --- | --- |
| [orchestrator](../internal/orchestrator/) | Decide which step runs next. Enforce time, correction and CI limits, evaluate evidence and authorize publication. |
| [session](../internal/session/) | Save the private report atomically, retain attempts, checks and delivery cycles, and lock the run through resume. |
| [runtime](../internal/runtime/) | Define the structured RunStep call. The [Codex adapter](../internal/codex/) owns model defaults, schemas and provider events. |
| [sandbox](../internal/sandbox/) | Define Provision, Execute, Diff and Destroy. The [worktree driver](../internal/sandbox/worktree/) also supplies local repository operations and verification inputs. |

Destroy restores the checkout and discards temporary trusted inputs. The
candidate stays on disk. The verification database belongs to the worktree
driver because it supplies govulncheck. The session journal owns run history and exports report.json for CLI compatibility.

The [host client](../internal/host/) handles authenticated pushes and gh
requests. Only that client adds GitHub configuration paths to the filtered
process environment. The orchestrator receives the Host interface and never
imports the driver. Worktree operations cannot import the client.

## Run lifecycle

1. **Start.** Record the story, base commit and workspace. Assign one owner for branch creation. Unattended intake pins HEAD and records issue context before assessment.
2. **Investigate.** Read the constitution, repository instructions, relevant specs, code and tests. Let the agent choose additional sources. Record a reusable decision once, close to the code or rule it affects.
3. **Clarify when needed.** Ask about decisions affecting behavior, retention or permissions. The CLI saves answers in the private report. The daemon stops for human review. Document reversible assumptions and proceed.
4. **Build.** For an actionable assessment, run the mandatory baseline in a disposable copy of the exact base. Only a passing baseline permits implementation. The engineer can inspect intermediate artifacts without routinely approving them.
5. **Verify.** Run the trusted `make verify` against the proposed revision. Ask a fresh Codex session to compare the story, clarifications, diff and check results. Each criterion needs a test or reproducible observation. Missing evidence blocks readiness. A model's verdict cannot override a failed check.
6. **Publish.** Confirm the checked revision is still current. Create or update one PR for the branch. Include decisions, evidence and unresolved risks. The daemon leaves the PR in draft. The CLI can request human review after CI.

Keep the orchestrator and its policy fixed for the duration of a run. A proposed change to the workflow takes effect on a later run after review. Preserve unfinished work on failure. On retry, confirm the worktree and branch still belong to this task before resuming.

### Pinned configuration

The CLI and daemon read [smith.yaml](../smith.yaml) from the pinned Git
tree before model dispatch, including on resume. The driver checks the
entry type and limits the file to 64 KiB before reading the blob. The
[validator](../internal/orchestrator/config.go) rejects unsupported commands,
role assignments and tool requests. The runner has no approved MCP tools.
Declared skills must match the shipped role assignments and exist at the
base revision. The host always includes its required procedures. It keeps
its existing verification gate and stops for human review if a candidate
edits the configuration. Recovery compares the file with the pinned blob
even when Git index flags hide the edit.

[Workspace preparation](../internal/sandbox/worktree/setup.go) runs the
declared commands in order in a Git-free copy of the base. The sandbox
uses the preloaded Go module cache as an offline proxy and keeps build
outputs private. Smith checks the source view after each command and
retains only the three approved tools from `.smith/bin`. With no setup
commands, it checks sandbox startup and uses the installed tools. It
downloads the vulnerability database outside the sandbox when required.
Preparation shares the active deadline and stops before assessment on
failure. A resumed run prepares a fresh workspace from the same base.

[Preflight](../internal/orchestrator/run.go) checks the request, available
workspace capacity and pinned configuration within ten seconds. Delivery
and daemon workers also require [Verify](../internal/orchestrator/ci.go)
on the exact main SHA. Local runs record `local` and skip the GitHub lookup.
Preparation is a separate step within the active budget.

The [baseline](../internal/orchestrator/basecheck.go) runs after an
actionable assessment. Clarification and decline skip it. The report binds
its result to the base SHA. Recovery requires that result before continuing
an implementation. Candidate checks use a separate fingerprint and must
pass independently.

[Candidate verification](../internal/orchestrator/verify.go) executes the
approved commands from the pinned configuration in order. Each command
gets a fresh source snapshot. Smith checks the retained fingerprint and
trusted inputs before recording a pass. Review, publication and delivery
recovery require a complete ordered set of passing records for that attempt.

## What we learned from other systems

| Evidence | Decision for this project |
| --- | --- |
| [Stripe Blueprints](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2) and [Spotify Honk](https://engineering.atspotify.com/2025/12/feedback-loops-background-coding-agents-part-3) | Keep mandatory checks deterministic. Use review to catch scope drift and gaps in coverage. |
| [Ramp Inspect](https://engineering.ramp.com/post/why-we-built-our-background-agent) and [OpenAI Harness Engineering](https://openai.com/index/harness-engineering/) | Give agents runnable checks and concise repository guidance. Turn repeated mistakes into tests or tooling. |
| [Symphony workspace creation](https://github.com/openai/symphony/blob/be10a1b79df723d6d7612b5651c8522704dafb2e/elixir/lib/symphony_elixir/workspace.ex#L15-L52) and [Gas Town cleanup](https://github.com/gastownhall/gastown/blob/c781c1204077a55db0f0a5413293d518ca69ee43/internal/polecat/manager.go#L1148-L1184) | Reuse the task workspace on retry. Only clean up work known to be safe to discard. |
| [Goose CLI](https://github.com/block/goose/blob/d7dcf763dfddd8e2fe123320fcee593c555406e6/crates/goose-cli/src/cli.rs#L224-L240) and [OpenCode CLI](https://github.com/anomalyco/opencode/blob/5d757fa139f118e4021e4cdbca339060e3634a0e/packages/cli/src/run/run.ts#L65-L71) | Both expose headless commands. Defer a second integration until we can test it on the same story. |
| [Docker Sandboxes and Git](https://docs.docker.com/sandboxes-cli/workflows/git/) | A mounted worktree can lose access to its Git metadata. Keep Git on the host or test clone mode when introducing Docker. |

## Assessment handoff

The [assessor](../internal/orchestrator/run.go) selects an optional trusted
probe. The [engineer](../internal/orchestrator/implement.go) receives the
resolved story, a [validated plan](../specs/020-assessment-plan/contracts/plan.md)
and, on correction, the latest diagnostic. The plan identifies existing
base files, interfaces, risks and proposed tests. It stays out of review
and publication. A past trial passed a short investigation
note. Two handoff trials changed neighboring command output despite positive
reviews. See the [display results](../specs/007-feature-handoff/results.md)
and [regression cases](agent-handoff-research.md#cases-to-run-before-adopting-the-change).
The plan remains advisory. Only the original criteria and fresh
checks can establish success.

## Improvement through use

Record human interventions, repeated questions, failed checks and accepted changes. When the same work recurs, propose the smallest useful improvement in a separate reviewed change. Prefer a test for a regression, a script for fixed steps and a skill for reusable judgment. Introduce a dedicated agent only when separate context or permissions add measurable value. Keep broader knowledge connectors and multi-repository execution for later.

## Trust boundary

Use trusted Smith repositories. After assessment, create one detached Git
worktree under the private run directory. Keep it through corrections and
after exit. Each CLI process handles one run, so it can change directories
until cancellation cleanup completes. Git metadata remains shared.
Snapshot the original Makefile and installed tools before entering the
candidate. Run the verification target, builds and candidate commands under
the Codex workspace sandbox with a private temporary directory. Download the
Go vulnerability database outside that sandbox. No unrestricted fallback.

Changes to verification policy or tools skip execution of the proposed gates.
Ordinary Go test edits run under the sandbox. A fresh read-only reviewer sees the resolved story,
changed paths and current evidence. It inspects the diff and untracked files
in place. Recheck the base revision, patch fingerprint and trusted inputs
afterward. The [publication contract](../specs/019-draft-publication/contracts/publication.md)
allows reviewed regressions in authorized drafts and keeps unresolved
evidence gaps visible.

### Tool access

The [Codex adapter](../internal/codex/exec.go) ignores user configuration.
Desktop integrations do not establish tool availability. Check actual
access and denied actions before relying on a connector. Tool selection
alone cannot limit the service account's permissions.

## Spec Kit feasibility check

Tested [Spec Kit v1.5.1](https://github.com/github/spec-kit/tree/v1.5.1) with Python 3.12 in a temporary Git repository. The probe used a strict shell step appending a marker, a gate with a verdict input, and a second marker step. Commands ran with JSON output and closed stdin.

| Case | Process exit | JSON status | Observed side effects |
| --- | --- | --- | --- |
| Start without a verdict | 0 | paused | First marker only |
| Resume the same run with approval | 0 | completed | Each marker exactly once |
| First step exits 7 on a new run | 1 | failed | No additional markers |

The experiment required checking JSON status instead of relying on exit codes alone. This experiment covered an orderly pause. It provides no guarantee about crashes during a side effect.

The [bundled workflow](https://github.com/github/spec-kit/blob/v1.5.1/workflows/speckit/workflow.yml) always requests two reviews and omits clarification. The [Codex integration](https://github.com/github/spec-kit/blob/v1.5.1/src/specify_cli/integrations/codex/__init__.py#L70-L92) runs noninteractively. The custom workflow experiment confirmed conditional execution but left Smith responsible for outcomes. M1 uses direct dispatch. See [live evaluation results](evaluations/m1/README.md). M4 adds offline publication tests.

## CLI clarification

The [CLI](../specs/002-clarify-resume/contracts/cli.md) stores the original
story and decisions in the private run report. Both terminal input and
explicit answers use the same resume operation. Under an exclusive directory
lock Smith checks the pending question and Git baseline. Assessment answers
trigger reassessment. For an [implementation question](../specs/022-implementation-pause/contracts/resume.md),
Smith checks the retained patch, index and trusted inputs, then saves the
answer and running attempt together before continuing the edits. An interrupted
active attempt requires manual inspection. The implementation and retries
receive all confirmed decisions. Verification still uses the original criteria.
See the [design decisions](../specs/002-clarify-resume/research.md).

## M3.1 role instructions and skills

A role describes the responsibility and response expected from one session.
A skill describes a method that a role can use. The [prompt assembly code](../agents/prompts.go)
selects both explicitly. Go still controls the execution order, permissions,
checks and acceptance decision. JSON response contracts remain in
[the Codex adapter](../internal/codex/schemas/).

The Markdown follows the [agent skills format](https://developers.openai.com/codex/skills/).
Smith supplies the selected documents directly. It does not depend on skill
discovery in the candidate checkout. The development skills in `.agents/skills`
support work on Smith itself. [Codex custom subagents](https://developers.openai.com/codex/subagents/)
would introduce a second dispatch mechanism. The three roles already run
in separate ephemeral sessions, so Smith keeps that responsibility.

Go embeds the reviewed documents into the binary. The report records a SHA-256
fingerprint of all assembled instruction variants, including corrections,
without any user input. A mismatch blocks resume before dispatch. The
fingerprint tracks the built-in prompts only. Repository content and local
Codex context can still affect model behavior.

## Smith execution policy

The host controls checks and budgets for both CLI and daemon runs.

| Work | Decision |
| --- | --- |
| Read files, run checks, count attempts and publish | Ordinary code, zero inference calls |
| Assess, plan and implement | Use the configured default unless the operator assigns a model to that responsibility. |
| Review | Start a fresh session. The same model and provider are acceptable. Supply the story, clarifications, rules, diff and check results. Exclude the implementation transcript. |

Use [M1 stage defaults and overrides](../specs/001-run-story/contracts/cli.md). Resolve assignments before dispatch. Retry with concrete failure evidence
and the same model within the existing budget. If an assigned model is unavailable,
stop that stage and identify the assignment. Never automatically escalate or fall back.

Keep a local record of each stage's outcome, duration, call count and available model
and token data. Show estimated cost only when reliable pricing and usage are available.
Label missing or partial data. Later, compare these records with accepted changes,
review findings and human corrections before revising defaults. Defer a separate
evaluation service and monetary limits.

### Intake examples

- **Proceed** when the requested observable change fits one reviewable task.
- **Pause** when the outcome is bounded but a missing choice changes behavior.
- **Decline** when success cannot be tested within a bounded task. Explain why,
  suggest a first deliverable and wait for a new request. Never start the replacement automatically.

### Delivery and budgets

After local checks, open a draft PR. Count the initial required CI cycle as one
and allow one more cycle across the whole task, including manual reruns initiated by Smith.
A cycle covers all required parallel jobs for the revision. Do not push another
revision if doing so would exceed the budget. Once checks pass, attach evidence and
leave daemon PRs in draft. If draft PRs cannot trigger required checks, report the conflict.

Allow three implementation corrections. A reviewer rejection stops for human inspection. Limit all automated activity
to 30 minutes per task, excluding human waits. Persist counters across resume.
Classify failure from evidence. Repair attributable failures, retry transient infrastructure
within budget and report unrelated failures or missing credentials. Preserve failures
for review. Never disable flaky tests or suppress scan findings to obtain green CI.

Consult public sources read-only when needed. Keep private repository details out of
external queries. Store feature artifacts in Git and local run state outside tracked paths.

### M4 implementation boundary

`run --deliver` and submissions to the private daemon socket authorize
publication to the [operator-selected repository](delivery.md#authorize-a-target).
The daemon pins HEAD and the expected target at submission. Before assessment,
on resume and before public writes, Smith checks both origin URLs, repository
and publisher IDs, public non-fork status and the main SHA.
Issue text and model summaries cannot authorize delivery. Public messages
use host-generated evidence and omit file paths and model output. A separate
Git index builds a commit from the same byte stream used for the approved
fingerprint. The candidate stays detached at the original base for repairs.
Each file assertion must match a changed path and the corresponding blob
in the proposed tree. Push through the named origin so Git uses the same
push URL rules as validation. A branch lease checks for concurrent updates.
Each new commit extends the previous revision, and each cycle is recorded
before the external write.

Git pushes use the active GitHub CLI login through its credential helper.
Verify must pass quality, tests,
security, build-linux, build-macos, acceptance and the aggregate verify job
in the same attempt. Smith checks the current draft and CI
attempt again before requesting review. A dedicated evidence comment
preserves concurrent edits to the description. If GitHub does not return a
comment ID, stop before requesting review. GitHub readiness and the preceding
reads are separate operations. Smith checks the returned head and base and
reports an uncertain outcome if they differ. Reviewers must check the final
revision. No merge or automatic recovery from an interrupted write is provided.

### Supplemental behavior checks

[008](../specs/008-behavior-probes/spec.md) adds an optional project-owned
check selected during assessment. Smith reads regular probe files from the
base Git tree, builds the CLI before and after the edit, and runs the same
base check in the sandbox. The [protocol](../specs/008-behavior-probes/contracts/probe.md)
separates setup errors from correctable mismatches. Passing remains
supplemental to criterion evidence and independent review. The [live trials](../specs/008-behavior-probes/results.md)
show why a complete mapping and protection of existing tests are still needed.

### Criterion evidence

[009](../specs/009-criterion-evidence/spec.md) lets a trusted base probe
cover otherwise unsupported criteria. Smith checks the base mismatch and
the passing attempt's fingerprint, then matches unique observations by exact
criterion text. The private report retains the observation. The public
summary identifies the check. Existing file and help checks take precedence.
The [delivery decision](../specs/019-draft-publication/contracts/publication.md)
requires confirmed regression evidence for test changes.

### Test additions

[010](../specs/010-test-additions/spec.md) describes the source change in
the private review reason. Smith compares against the base Git blob even
when the worker staged edits. It removes newly declared test functions
and their separating lines in memory and checks the remaining bytes.
New files may contain ordinary imports from a small reviewed set and test
functions. Edits that cannot be isolated stay local.

This description cannot establish that a test ran, caught a regression
or preserved the existing suite. Independent review checks both.

### Test execution

[011](../specs/011-test-execution/spec.md) adds up to four sandboxed Go
test commands to the test review path after the candidate passes its
required checks. The host snapshots regular base blobs and changed bytes
using the candidate fingerprint. Each command receives a fresh directory
and scratch space. Smith checks source contents afterward. A different
set of named tests, a new skip or an incomplete event stream makes the
comparison inconclusive.

The [replay](../specs/018-regression-replay/spec.md) covers additions and
isolated test body edits in one package of a root Go module.
The original suite runs across that module. A 32 MiB combined snapshot
limit bounds source bytes in memory. Larger trees, symlinks, submodules
and projects that need ignored files or a live checkout can require
manual verification. A recorded base failure is evidence for review.
Independent review can link a confirmed comparison to a test criterion.
The host checks the original outcomes, selected test results and references.

### Replay diagnostics

[012](../specs/012-replay-diagnostics/spec.md) records elapsed time for
each replay check, including source materialization and cleanup. After
validating Go events the host extracts output from failing named tests
for the private diagnostic. Raw bounded output remains the fallback if
no failure message can be attributed. The original decision still comes
from the event stream and the independent review gates still apply.

### Durable daemon runs

[014](../specs/014-durable-daemon/spec.md) gives each accepted HTTP request
a private SQLite database outside the candidate. A pure Go SQLite driver
keeps CGO-disabled distribution builds possible. The only application table
is session_events. A single insert allocates the next per-session sequence
and commits its payload. The trigger and subsequent state snapshots record
the resolved models, deadline, baseline, attempts, results and evidence.
Intent and bounded output events capture work between checkpoints.
GetEvents uses an exclusive sequence cursor and limits pages to 1–1000 rows.

The daemon owns the HTTP socket. Each host worker owns its process working
directory and an exclusive run lock. On startup the daemon discovers running
sessions for this checkout. Wake loads the newest checkpoint, checks for a
durable stop and validates the checkout, instructions and base. Interrupted
edits consume an attempt. A committed implementation can proceed directly
to fresh checks. Recovery checks the fingerprint before accepting a saved
review or continuing CI. Uncertain external writes require inspection.

Stop is independent of the worker lock. The journal rejects new intents
after stop and reports the session as interrupted even if the worker has
exited. The worker polls for cancellation every 20 ms and propagates it to
the active process group. A stale JSON export cannot override the journal.

The host reads GitHub issue context before assessment. Agent and sandbox
processes inherit only allowlisted environment variables. CLI and daemon verification
materializes base Git blobs plus fingerprinted, policy-checked edits.
The [source snapshot](../internal/sandbox/worktree/driver.go) has no Git
metadata or ignored candidate files. Checks run there under the Codex
workspace profile. A separate private scratch directory supplies `TMPDIR`,
`HOME` and `XDG_CACHE_HOME` for temporary files, configuration and caches.

On macOS, [SandboxIn](../internal/process/exec.go) grants Unix socket access
only under that scratch directory for isolated `make` commands and the
full-suite replay `go test -json -count=1 ./...`.
[TestDaemonStop](../cmd/smithd/worker_test.go) creates its own temporary
repository and binds a Unix socket under `TMPDIR` to test daemon shutdown.
The grant excludes the operator's daemon socket and other host services.

Run `codex sandbox --help` with the CLI on the daemon's PATH and look for
`--allow-unix-socket`. This read-only check shows whether the CLI advertises
the option. If it is missing, the sandbox can reject the command before
`make verify` starts. Treat that startup failure as a host setup issue.
Keep the run blocked, install a Codex CLI that supports the option, check
the help again and rerun verification with the same sandbox and checks.

The reviewer gets the base revision's common instructions, reviewer role
and skills. Draft delivery retains the existing CI and evidence gates.
The daemon never requests readiness or merge.

## Engineering evaluations

The [handoff trials](../specs/007-feature-handoff/results.md) found two changes
to unrelated command output despite positive reviews. See the
[optional run metrics](run-metrics.md) for comparing feature trials.

The [M1 live evaluation](evaluations/m1/README.md) records six stories,
token usage, an unsuccessful run and a verification regression. Follow its
replay guide when comparing future versions. A file assertion that already
matched before editing needs review unless the change adds another occurrence.
