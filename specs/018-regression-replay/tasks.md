# Tasks — Regression replay

## Foundations

- [x] T001 Trace source views, mandatory checks and review.
- [x] T002 Define the comparison contract in specs/018-regression-replay/contracts/replay.md.

## US1 · Compare the revisions

- [x] T003 [US1] Identify isolated edits in internal/orchestrator/additions.go.
- [x] T004 [US1] Preserve original outcomes and validate selected events in internal/orchestrator/events.go and execution.go.
- [x] T005 [US1] Record comparison availability in internal/session/report.go and internal/orchestrator/verify.go.

## US2 · Review the cause

- [x] T006 [US2] Bind the reviewer verdict in internal/runtime/runtime.go, internal/codex/schemas/review.json and internal/orchestrator/review.go.
- [x] T007 [US2] Exercise positive and negative controls in run_test.go, testdata/fake-codex/main.go and internal/orchestrator tests.

## Verification

- [x] T008 Update role guidance and docs/cli.md. Run specs/018-regression-replay/quickstart.md.
