# Feature Specification — Carry investigation into implementation

Draft on `codex/007-feature-handoff`. The [workflow review](../../docs/feature-workflow-review.md)
identifies a lost handoff. Test whether a short, evidence-based plan reduces
repeated discovery and preserves the user's intended outcome.

## User Scenarios & Testing

### User Story 1 — Plan one feature (P1)

An engineer submits the [display story](story.md). After accepting the task,
Smith carries the relevant entry points, existing behavior, constraints and
checks into implementation. A correction can use those findings and its new
diagnostic. If an observation proves wrong, the implementer revises the approach.
Test by capturing the inputs of scripted workers across acceptance and repair.

### User Story 2 — Protect independent judgment (P1)

A reviewer receives a plausible storage-only change. The assessor believed it
would suffice. The reviewer must still detect the missing terminal output.
Test with a misleading assessment, then a confirmed clarification replacing
an earlier assumption. Neither the old assumption nor the plan is proof.

### User Story 3 — Compare outcomes (P2)

A maintainer compares matched runs by active duration, stage calls, token
coverage and independently verified behavior. The maintainer can inspect
numeric summaries locally and optionally send selected summaries to Grafana.
The same run can finish when telemetry is unavailable.

### Edge Cases

Cover empty or oversized notes, contradictory findings, stale revisions,
changed instructions on resume, unavailable usage, repeated corrections,
missing setup and a reviewer who cannot establish correctness.

## Requirements

### Functional Requirements

- FR1. Preserve the request and confirmed decisions. Investigate the affected
  interface and stop when there is enough evidence to proceed, clarify or decline.
- FR2. Reuse the accepted assessment within the same run and base revision.
  Share it with the implementer on each attempt without adding a planning call.
- FR3. Keep the note advisory and private. It grants no permissions and cannot
  change budgets, gates, assignments or the independent reviewer's inputs.
- FR4. Preserve clarification, refusal and safe stopping behavior. Treat missing
  or unusable notes as a measured fallback to the resolved story.
- FR5. Distinguish correct behavior from eligibility for delivery. Compare
  active time and available token totals separately from reviewer judgments.
  Export no repository, story, model text, identifiers or diagnostics.

### Key Entities

An assessment note belongs to a run and base revision. A trial records its
variant, independent observations and available measurements.

## Success Criteria

### Measurable Outcomes

- SC1. All scripted acceptance and correction paths receive the applicable
  note with zero additional model calls. No reviewer receives it.
- SC2. All negative controls remain blocked, including a change to stored
  durations alone. Existing tests and mandatory checks remain intact.
- SC3. The comparison records every attempted run, including failed attempts.
  Missing usage stays distinguishable from measured zero. No private strings
  appear in exported fixtures. Report inconclusive results honestly.

## Assumptions

One repository and one well-described story per run. Hosted review follow-up
is asynchronous future work. The display feature is the exercise for Smith,
not a change to preinstall in the runner. Live model trials are opt-in.
