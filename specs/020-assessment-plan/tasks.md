# Tasks — Assessment plan

## Foundations

- [x] T001 Trace the assessment and recovery paths.
- [x] T002 Define the plan contract in specs/020-assessment-plan/contracts/plan.md.

## US1 · Reuse the investigation

- [x] T003 [US1] Add the typed response in internal/runtime/runtime.go and internal/codex.
- [x] T004 [US1] Check the pinned files in internal/sandbox/worktree/sources.go and validate the plan in internal/orchestrator/assess.go.
- [x] T005 [US1] Pass plan and decisions through agents/prompts.go and internal/orchestrator/implement.go.

## US2 · Reject misleading plans

- [x] T006 [US2] Update assessor and engineer instructions and test isolation.
- [x] T007 [US2] Exercise display, correction and recovery through run_test.go, testdata/fake-codex/main.go and cmd/smithd/worker_test.go.

## Verification

- [x] T008 Update docs/architecture.md and run specs/020-assessment-plan/quickstart.md.
