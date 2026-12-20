# Phase 1 · Local run data

| Record | Contents and invariants |
| --- | --- |
| Story | `Story.description`, `Story.criteria` — Immutable description and ordered criteria with stable IDs AC1, AC2, … assigned at intake. Preserve the submitted wording. |
| Run | `Run.id`, `Run.baseCommit`, `Run.start`, `Run.deadline`, `Run.outcome`, `Run.lastStage`, `Run.reason`, `Run.nextAction`, `Run.changedPaths`, `Run.attempts` — Random ID, base commit, start, deadline, outcome, last stage, reason, next action, changed paths and attempts. A retry stays in the same run. |
| Assignment | `Assignment.requested`, `Assignment.observed` — Stage defaults with optional shared and stage-specific overrides. Resolve once. Keep the requested model separate from an observed identity if supplied. |
| Decision | `Decision.kind`, `Decision.question`, `Decision.reason`, `Decision.proposal` — One of actionable, clarify or declined. Require a question for clarify and a reason plus smaller proposal for declined. |
| Attempt | `Attempt.stage`, `Attempt.ordinal`, `Attempt.assignment`, `Attempt.elapsed`, `Attempt.outcome`, `Attempt.calls`, `Attempt.tokens`, `Attempt.estimatedCost`, `Attempt.currency` — Stage, ordinal, assignment, elapsed time, outcome, invocation count, available token counts and optional estimated cost with currency. Append a start record before dispatch. |
| Check | `Check.id`, `Check.attempt`, `Check.command`, `Check.exit`, `Check.diagnostic`, `Check.fingerprint` — Identifier, attempt, host-selected command, exit result, bounded diagnostic and fingerprint of the tested changes. Include new files, modes and deletions. |
| Evidence | `Evidence.criterionID`, `Evidence.checkID`, `Evidence.expected`, `Evidence.observed`, `Evidence.outcome`, `Evidence.reference` — One original criterion ID, check ID, expected assertion, actual observation, verified/failed/needs_review outcome and command, file or test reference. Multiple criteria can share a check. Only the latest verified attempt qualifies. |

## State transitions

| From | Condition | To |
| --- | --- | --- |
| Intake | Valid input and clean baseline | Assessing |
| Assessing | A material decision is missing | Needs clarification |
| Assessing | Scope has no bounded result | Declined |
| Assessing | Actionable with unchanged baseline | Implementing |
| Implementing | Valid worker result | Verifying |
| Verifying | Reproducible implementation failure, budget remaining | Implementing |
| Verifying | Missing trusted evidence or a gate change requiring judgment | needs_review with next action, exit 1 |
| Verifying | Checks, evidence, unchanged tested contents all pass | Completed |
| Any active stage | Deadline, interrupt, invalid result, infrastructure error or exhaustion | Timed out, interrupted or failed |

Invalid input exits before a run starts. A question ends this invocation. The operator can
revise the story and start a new run. Resume is outside M1.

## Persistence

Use a private per-run directory under the user's configuration directory in
`smith/runs/<id>/` outside the target checkout. Create directories with mode 0700 and
files with 0600. Write each update by replacing a temporary sibling atomically.
A single stage writes at a time. After reaping the child the parent finalizes the report.
A stale in-progress record never qualifies as success. Preserve partial attempts and
report missing usage as unknown. Do not retain raw transcripts, credentials or full
command environments. Remove temporary prompts and result files on exit.
