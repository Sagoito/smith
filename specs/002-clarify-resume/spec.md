# Feature Specification: Clarify and resume one story

## User Scenarios & Testing

### User Story 1 — Answer later (P1)

An engineer submits the [units story](../../docs/evaluations/m1/stories/units.md)
and leaves the session. Given a missing product decision, Smith asks a specific
question before any edit. When the engineer answers milliseconds later, the same
run continues with that choice. Verify with separate invocations and inspect the
candidate's actual behavior. A successful handoff can still require review.

### User Story 2 — Answer now (P1)

In an interactive session, show the question immediately. A useful answer continues
work. Blank input, an interrupt while waiting or end of input leaves a resumable
question. A genuinely different unresolved decision can prompt again.

### User Story 3 — Protect the run (P1)

An engineer resumes from another checkout, a changed branch, a dirty workspace
or a stale question. Reject the operation without dispatch or loss of the original
pause. Only one competing answer can consume a question.

### Edge Cases

Legacy reports, terminal runs and interrupted active work cannot restart automatically.
A repeated question or exhausted question budget stops for human review.

## Requirements

### Functional Requirements

- FR-001 Preserve the original story and criteria, question, run identity, location, revision, assignments and attempt history privately across processes.
- FR-002 Support headless pause and explicit resume. Provide a way to inspect a pending run without spending model calls.
- FR-003 Support interactive clarification with the same state transitions.
- FR-004 Reassess the combined specification read-only. Convey accepted decisions to implementation and retries. Preserve prior checks and decline behavior.
- FR-005 Enforce one active time budget excluding human waits, one answer per question and no silent model changes.
- FR-006 Validate workspace and state before resuming. Keep rejected submissions recoverable.

### Key Entities

A run owns the original story and an ordered clarification history. Only the latest question can be open.

## Success Criteria

- SC-001 A headless unresolved run stops with zero edits and one assessment. Answering once supplies the exact decision to the worker in the same run.
- SC-002 A resolvable file assertion completes after resume. Unsupported behavior still requires review.
- SC-003 Two waits leave the full unspent active budget. Replays, concurrent submissions and checkout mismatches cause zero additional writes to the project.
- SC-004 The units rehearsal demonstrates the selected unit without asking the same question twice.

## Assumptions

One trusted disposable checkout. M2 resumes clarification only. No PRs, background services or crash recovery.
