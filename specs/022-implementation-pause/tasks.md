# Tasks — Implementation clarification

## Foundations

- [x] T001 Trace local resume and daemon recovery.
- [x] T002 Define the contract in specs/022-implementation-pause/contracts/resume.md.

## US1 · Answer the engineer

- [x] T003 [US1] Save numbered questions in internal/orchestrator/implement.go and resume.go.
- [x] T004 [US1] Update agents/engineer/instructions.md and exercise terminal, EOF and headless answers in resume_test.go.

## US2 · Resume safely

- [x] T005 [US2] Validate pending state in internal/session/resume.go and retained inputs in internal/sandbox/worktree.
- [x] T006 [US2] Preserve attempts, baseline and delivery in internal/orchestrator/run.go and implement.go.
- [x] T007 [US2] Test drift, exhausted limits, daemon recovery and delivery with scripted fixtures.

## Verification

- [x] T008 Document the flow in docs/cli.md and run specs/022-implementation-pause/quickstart.md.
