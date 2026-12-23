# Tasks — Feature handoff

Paths are relative to the project root. Field constraints live in [data-model.md](data-model.md).

## Phase 1 — Setup

- [x] T001 Capture the display exercise in specs/007-feature-handoff/story.md and source findings in docs/agent-handoff-research.md.

## Phase 2 — Foundations

- [x] T002 Record baseline runner, target, tool versions and assignments for Trial.variant in a private trial log following specs/007-feature-handoff/quickstart.md.

## Phase 3 — US1 Plan one feature (P1)

Goal and independent test. Capture an accepted assessment in two engineer invocations with no extra model call.

- [x] T003 [P] [US1] Add unique note and repair markers to testdata/fake-codex/main.go and assert call order in run_test.go.
- [x] T004 [P] [US1] Test note placement, omission and prompt versioning in agents/prompts_test.go against Assessment.note.
- [x] T005 [US1] Update agents/assessor/instructions.md, agents/engineer/instructions.md and agents/prompts.go for the advisory Assessment.note contract.
- [x] T006 [US1] Select and forward Assessment.note within Assessment.scope in internal/run/run.go and internal/run/implement.go on initial and correction calls.

## Phase 4 — US2 Protect independent judgment (P1)

Goal and independent test. A misleading note cannot clear a blocker or survive a new decision.

- [x] T007 [P] [US2] Exercise clarification, superseded observations and base drift for Assessment.scope in resume_test.go.
- [x] T008 [P] [US2] Exercise misleading, empty and oversized Assessment.note inputs in run_test.go. Assert the reviewer never receives the note and a storage-only change stays blocked.

## Phase 5 — US3 Compare outcomes (P2)

Goal and independent test. Validate summary privacy offline and compare matched candidates using saved reports.

- [x] T009 [P] [US3] Implement opt-in Trial.measurements and Trial.variant export in scripts/run_metrics.py with privacy, transport and missing data tests in testdata/test_run_metrics.py and Makefile.
- [ ] T010 [US3] Validate one synthetic upload and dashboard readback following docs/run-metrics.md once ingestion is configured.
- [ ] T011 [US3] Compare Trial.verdict and Trial.measurements across matched pairs and record sanitized results in specs/007-feature-handoff/results.md.

## Phase 6 — Handoff

- [x] T012 Run make test and make verify and summarize remaining evidence gaps in specs/007-feature-handoff/results.md.

## Dependencies and parallel work

US1 is the smallest functional slice. T003 and T004 can run together before
T005 and T006. US2 follows US1. T009 and T010 are independent of runner
changes. T011 requires US1 and US2 and can use local summaries without T010.

## Trial disposition

T003–T008 describe the implementation and offline checks at `f97149f`.
The [results](results.md) triggered the scope stop for both variants.
Their runtime changes were withdrawn. T011 remains incomplete for the
planned three pairs. Repeating the same setup requires new evidence
justifying another experiment. T010 still needs ingestion credentials.
