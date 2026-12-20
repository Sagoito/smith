# Tasks: Run one engineering story

[Specification](spec.md) · [Plan](plan.md) · [Model](data-model.md) · [CLI](contracts/cli.md) · [Worker](contracts/worker.md) · [Validation](quickstart.md)

Paths are relative to the repository root. Field citations refer to the feature's
data model. Each checkbox includes regression coverage for its behavior. Use
minimal fixture repositories with nonrecursive verify targets and scripted Codex responses for offline checks.
A parallel marker applies within the groups listed below.

## Phase 1 — Setup

- [X] T001 [P] Create the help, retention, oversized and documentation stories in `testdata/stories/` with literal expected observations from the validation guide. Keep the requested help example absent from Smith itself so the live rehearsal has real work.
- [X] T002 [P] Add a scripted Codex substitute in `testdata/fake-codex/main.go` that records arguments, emits configurable events and result files, can hang or fail, and rejects unexpected calls. Use synthetic input only.

## Phase 2 — Shared foundations

- [X] T003 [P] Parse one UTF-8 Markdown story in `internal/run/story.go` per the CLI contract. Reject unreadable, empty and malformed inputs before inference. Cover title handling and stable ordering. See data-model.md `Story.description`, `Story.criteria`.
- [X] T004 [P] Resolve Luna for assessment and Sol for implementation with the documented override precedence in `internal/codex/models.go`. Freeze the assignments and distinguish requested from reported identity per data-model.md `Assignment.requested`, `Assignment.observed`.
- [X] T005 [P] Implement clean checkout and tool preflight, base revision capture and NUL-safe Git status parsing in `internal/run/workspace.go`. Include new files, modes, deletions and spaces. See data-model.md `Run.baseCommit`, `Run.changedPaths`.
- [X] T006 [P] Create the local run record and atomic private report writer in `internal/run/report.go`. Follow data-model.md Persistence and `Run.id`, `Run.start`, `Run.deadline`, `Run.outcome`, `Run.lastStage`, `Run.reason`, `Run.nextAction`, `Run.attempts`. Exclude raw transcripts and credentials.
- [X] T007 [P] Implement direct child execution in `internal/process/exec.go` for macOS and Linux. Inherit one parent deadline, isolate process groups, cancel descendants, bound pipe cleanup and reap each child. Test with a sleeping grandchild.
- [X] T008 Connect the shared executor to `internal/codex/exec.go` and embedded result schemas in `internal/codex/schemas/`. Pass prompts via stdin, restrict permissions per stage, parse event usage separately from final output, reject invalid results and clean temporary files. Never launch Spec Kit or a second Smith.

**Checkpoint.** Run `make test`. The fake worker must work without credentials or Spec Kit on PATH.

## Phase 3 — US2 · Avoid speculative work (P1)

**Goal.** Decide whether a story is actionable before permitting any writes.
Both P1 stories share this boundary, so US2 comes first.

- [X] T009 [P] [US2] Implement read-only assessment in `internal/run/assess.go`. Supply original criteria and local guidance. Validate the decision and required fields against data-model.md `Decision.kind`, `Decision.question`, `Decision.reason`, `Decision.proposal`. Fail on unexpected checkout changes.
- [X] T010 [P] [US2] Add the `run <story.md>` route, diagnostic handling, exit codes and summary output in `main.go` and `main_test.go`. Preserve help and doctor. Use a substitute run function to check routing independently.
- [X] T011 [US2] Connect intake and assessment in `internal/run/run.go`. Start the 30-minute clock before automated work, initialize the report after valid input and stop with the question or smaller proposal. Until US1 is connected, return incomplete for actionable work.
- [X] T012 [US2] Exercise the real CLI with the substitute in `run_test.go`. Assert zero calls for invalid input, exits 3 and 4 for the two scope decisions, no writable invocation, distinct reports and unchanged project files.

**Independent check.** Run the retention and platform replacement stories separately. Expect a retention question and a smaller proposal respectively. Neither may apply a patch.

## Phase 4 — US1 · Delegate a bounded change (P1)

**Goal.** Produce one inspectable local change with evidence each criterion was met.

- [X] T013 [P] [US1] Bind trusted assertions before editing in `internal/run/evidence.go`. Validate literal targets against the story and limit actions to approved commands, safe file reads and relevant test observations. Mark subjective and ambiguous criteria needs_review. Reject arbitrary shell text. Follow data-model.md `Evidence.criterionID`, `Evidence.checkID`, `Evidence.expected`, `Evidence.observed`, `Evidence.outcome`, `Evidence.reference`.
- [X] T014 [P] [US1] In `internal/run/baseline.go`, snapshot the verification recipe, configuration, policy, checks and trusted tools outside worker control before edits. Detect actual verification changes, including ignored tool replacements, without banning legitimate improvements.
- [X] T015 [P] [US1] Add workspace-write implementation in `internal/run/implement.go`. Send the original story and fixed assignment. Collect proposed evidence and the reason, coverage impact and reproduction steps for gate changes. Keep publication credentials and external tools unavailable.
- [X] T016 [US1] Run approved observations in `internal/run/verify.go`. Build the help candidate once outside the checkout. Observe both flags separately and record usage, exit and exact example count. Support the documentation fixture through a file assertion. Bind results to data-model.md `Check.id`, `Check.attempt`, `Check.command`, `Check.exit`, `Check.diagnostic`, `Check.fingerprint`.
- [X] T017 [US1] In `internal/run/baseline.go` route verification edits to needs_review with reasons. Use the original gate only when safe. Keep all proposed changes.
- [X] T018 [US1] Connect the actionable branch in `internal/run/run.go`. Require stable HEAD, relevant changes, passing baseline and complete evidence for the final fingerprint before exit 0. Keep incomplete patches, identify missing evidence and never commit, push or merge.
- [X] T019 [P] [US1] Cover correct help, missing and duplicate examples, broken -h, irrelevant passing tests, stale evidence, absent AC2 proof and the file-only story in `internal/run/evidence_test.go`. Verify every incomplete result is nonzero.
- [X] T020 [P] [US1] Cover strengthened checks, weakened assertions, ignored scanner replacement and changed HEAD in `internal/run/baseline_test.go`. Confirm that a replacement cannot overrule the baseline and a legitimate improvement remains visible for review.
- [X] T021 [US1] Exercise the complete happy path with the scripted worker in `run_test.go`. Assert one assessment, one implementation, unchanged HEAD and a report containing changed paths and separate assertions for both criteria.

**Independent check.** Run the help story on a clean disposable checkout. A passing result requires observed behavior for both flags. Run the documentation example separately without requiring a Go test as its criterion.

## Phase 5 — US3 · Understand interruptions and corrections (P2)

**Goal.** Preserve work on failure and account for every attempted invocation.

- [X] T022 [P] [US3] Record each attempt before dispatch and finalize it in `internal/run/report.go`. Record usage without double-counting cached tokens. Keep unknown values null and omit estimates without reliable pricing. Follow data-model.md `Attempt.stage`, `Attempt.ordinal`, `Attempt.assignment`, `Attempt.elapsed`, `Attempt.outcome`, `Attempt.calls`, `Attempt.tokens`, `Attempt.estimatedCost`, `Attempt.currency`.
- [X] T023 [P] [US3] Classify failures in `internal/run/retry.go`. Allow at most three corrections for reproducible implementation defects. Generate bounded sanitized feedback. Stop on missing evidence, policy conflicts, unavailable tools or models, invalid results and infrastructure errors.
- [X] T024 [US3] Integrate retry and cancellation in `internal/run/run.go` and `main.go`. Reuse the same assignment, run ID and deadline. Discard stale proof, preserve work, finalize reports after cleanup and distinguish timeout, interruption, exhaustion and failed launch.
- [X] T025 [P] [US3] Extend `run_test.go` with a failed check followed by success and an exhausted run. Verify actual model arguments under defaults and overrides, unchanged model on correction, diagnostic delivery, per-stage counts, missing usage and zero fallback on unavailable assignment.
- [X] T026 [US3] In `internal/run/cancel_test.go`, inject a short deadline and an interrupt separately. Check exits 124 and 130 through `run_test.go` and check runtime cancellation independently, no surviving child in the group, retained partial changes and a report with last stage, reason and next action.

**Independent check.** Force one failure, one correction and a separate timeout. The corrected run records one assessment and two implementation calls. The timed-out run cannot appear successful.

## Phase 6 — Release checks and documentation

- [X] T027 Update `README.md` with prerequisites, model defaults, story syntax, report location, exit semantics and the trusted-checkout limitation. Distinguish development tooling from runtime requirements.
- [ ] T028 Run `make test` and `make verify` using `Makefile`. Check the offline cases in `specs/001-run-story/quickstart.md` on macOS and Linux. Record failures and any platform gaps.
- [ ] T029 From a committed implementation, run the opt-in live rehearsal in `specs/001-run-story/quickstart.md` in a disposable clone. Inspect both flags and the report, confirm unchanged HEAD and record the result without private logs.

## Dependencies and execution order

```text
Setup → Foundations → US2 scope → US1 local delivery → US3 recovery → Release checks
```

T008 follows T004 and T007. Finish each phase before starting the next. Within each phase, run unmarked tasks in order after the preceding parallel group completes.

## Parallel examples

- Setup and foundations can split T001–T002 and then T003–T007 across separate files.
- US2 can develop assessment and CLI routing together in T009–T010.
- US1 can prepare assertions, baseline and worker in T013–T015, then run T019–T020 together after T018.
- US3 can pair T022 with T023, then run T025 and T026 sequentially after T024.

## Implementation strategy

Deliver the scope checkpoint first. The smallest useful end-to-end demonstration includes both P1 stories through T021. Finish recovery and reporting before treating M1 as complete. Avoid paid calls until the offline checks pass.

| Milestone | Specification coverage |
| --- | --- |
| US2 | FR-001, FR-002, SC-002 and invalid input in SC-003 |
| US1 | FR-003, FR-006 and SC-001 |
| US3 | FR-004, FR-005, FR-007, assignment coverage in SC-003, SC-004 and SC-005 |
