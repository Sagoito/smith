# Feature Specification: Run one engineering story

**Feature** 001-run-story · **Created** 2026-12-20 · **Status** Draft

An engineer submits a story and gets a local result they can inspect. Smith makes clear
which work it accepted, what it changed and why it stopped.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Delegate a bounded change (Priority: P1)

An engineer requests a help example for an existing command and requires existing flags to remain unchanged.

**Independent test** Submit the story in a disposable copy and inspect the resulting changes.

1. **Given** a readable story with an outcome and acceptance criteria, **when** Smith accepts it,
   **then** it records a run identity, performs the local task and reports changed files and evidence per criterion.
2. **Given** a missing requirement check, **when** the worker reports success, **then** Smith identifies the
   unverified criterion and withholds a successful result.

### User Story 2 - Avoid speculative work (Priority: P1)

An engineer wants to resolve consequential decisions before files change.

**Independent test** Submit each example and compare the project files before and after.

1. **Given** a request to delete old runs with no retention rule in the story or project,
   **when** Smith assesses it, **then** it pauses and asks which runs may be deleted.
2. **Given** “replace our entire developer platform” without a bounded deliverable,
   **when** Smith assesses it, **then** it declines, explains the scope problem and suggests
   one testable first change without starting that change.

### User Story 3 - Understand an interruption (Priority: P2)

An engineer needs to distinguish an interrupted task from completed work.

**Independent test** Interrupt a worker and inspect the report for the affected run.

1. **Given** worker failure or an exhausted budget, **when** execution stops, **then** Smith
   preserves existing changes and reports the last step, failure and next human action.

2. **Given** a failed check and a permitted retry, **when** Smith retries, **then** the
   assigned model receives the failure evidence and the report counts both attempts.
3. **Given** incomplete usage data, **when** the engineer reads the report, **then** it
   shows the available measurements and identifies any missing cost estimate.

### Edge Cases

An empty or unreadable story fails before paid work. A request to change its own limits
cannot expand a running task's authority. A missing assigned model blocks that stage and
identifies the missing choice.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001** Accept one local story with a description and acceptance criteria. Reject invalid input with a reason.
- **FR-002** Classify the task as actionable, awaiting a decision or declined before implementation.
- **FR-003** Preserve a distinct run identity, outcome, files changed and available evidence.
- **FR-004** Use a default model with optional assignments per responsibility. Retain the assignment on retry. Stop if unavailable.
- **FR-005** Perform fixed operations without model calls. Stop within 30 active minutes. Count no human waiting time.
- **FR-006** Return success only for completed local work with evidence for every criterion. Return needs_review for subjective or unverified criteria and verification changes, preserving the patch. Never publish or merge in this milestone.
- **FR-007** Report each stage’s assignment, outcome, duration, call count and available token usage locally. Estimate cost only from reliable prices and usage.

### Key Entities

A story describes the requested outcome. A run covers the whole story. A stage can have several attempts. Each launch of the coding agent counts as one invocation. Evidence links
a criterion to an observable result.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001** The help example appears exactly once, existing flags still work and the engineer can locate proof of both in one report.
- **SC-002** Both the ambiguous and oversized examples leave project files unchanged and give distinct reasons for stopping.
- **SC-003** Empty input makes zero agent calls. With distinct assigned models, each exercised stage uses its assignment. An unavailable assignment triggers zero fallback calls.
- **SC-004** A forced timeout stops work at the configured deadline. No pause, failure or incomplete result appears as success.
- **SC-005** Two implementation attempts in one run report two implementation calls to the same assigned model. Missing prices yield an unavailable estimate. Missing token counts never appear as zero.

## Assumptions

The pilot uses one trusted, disposable repository. Interactive clarification and resume,
managed isolation, independent review automation and remote delivery follow in later milestones.
