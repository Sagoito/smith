# Feature Specification: Verify a story in a separate workspace

## User Scenarios & Testing

### User Story 1 — Retain a separate candidate (P1)

An engineer submits a story from a clean checkout. After clarification, the
engineer can inspect a separate candidate. The original files and branch remain
unchanged. A declined or unanswered story has no candidate.

### User Story 2 — Run bounded checks (P1)

An engineer wants verification to run with restricted writes and network access.
When a check cannot start under those restrictions the engineer gets a blocking
diagnostic. No unrestricted retry occurs.

### User Story 3 — Obtain a second opinion (P1)

A reviewer compares the requested interface and confirmed decisions with the
actual changes and available proof. A change to stored data alone fails a
request to display elapsed time. The engineer can inspect the finding, including
when the implementer claimed success.

### Edge Cases

Preserve interrupted edits. Reject stale results, unavailable reviewers and
incomplete verdicts. A proposed verification change still needs human review.

## Requirements

### Functional Requirements

- FR-001 Keep the submitted checkout clean and retain the candidate path and base revision in the report.
- FR-002 Create one candidate only after assessment succeeds. Reuse it for corrections.
- FR-003 Restrict writes and direct network access for verification commands. Preserve all required checks. Stop if isolation fails.
- FR-004 Use a fresh read-only reviewer with the resolved story, changes and check evidence, without the implementation transcript.
- FR-005 Require both independent approval and deterministic evidence for every criterion before completion. Preserve missing proof and review findings.
- FR-006 Detect candidate drift during review. Keep the time budget, model assignments and human merge boundary.
- FR-007 Retain inspectable decisions and instructions for manual cleanup.
- FR-008 Maintain role instructions and reusable procedures separately from execution rules. A candidate must never replace the active built-in instructions.
- FR-009 Identify the instructions used for a run and prevent silent changes across resume.

### Key Entities

A run owns one optional candidate and a review tied to the exact candidate contents. Each acceptance criterion has evidence or an explicit gap.

## Success Criteria

- SC-001 A resumed story creates exactly one candidate and leaves zero changes in the source checkout.
- SC-002 A denied check cannot complete. A passing candidate shows all required checks and a separate review.
- SC-003 A display request implemented only in storage is flagged. Missing evidence, a rejected review or changed files never produce completion.
- SC-004 An engineer can locate the retained patch from the CLI after success, review or interruption.
- SC-005 A proposed change to reviewer guidance requires human review even if the reviewer approves. A version mismatch leaves the pause unchanged and makes zero model calls.

## Assumptions

One trusted Smith repository and one local run per process. Read isolation from
all host files, automatic cleanup, publication and remote repair are outside M3.
