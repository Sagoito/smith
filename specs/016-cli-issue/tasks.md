# Tasks — CLI issue intake

## Setup and foundations

- [x] T001 Trace the CLI and daemon paths in internal/orchestrator/run.go and internal/orchestrator/intake.go.
- [x] T002 Define the inputs and private state in specs/016-cli-issue/contracts/cli.md and specs/016-cli-issue/data-model.md.

## US1 · Run an issue directly

- [x] T003 [US1] Exercise file and issue inputs with both delivery choices in internal/orchestrator/delivery_test.go and testdata/delivery/gh.
- [x] T004 [US1] Share issue hydration during preflight in internal/orchestrator/run.go and internal/orchestrator/intake.go. Persist original issue data in internal/session/report.go.

## US2 · Continue a paused issue

- [x] T005 [US2] Check saved context and confirmed decisions on resume in internal/orchestrator/delivery_test.go and testdata/fake-codex/main.go.
- [x] T006 [US2] Include the brief with the resolved assignment in internal/orchestrator/resume.go.

## US3 · Correct a bad input

- [x] T007 [US3] Test malformed URLs in internal/orchestrator/intake_test.go and failed reads in internal/orchestrator/delivery_test.go.
- [x] T008 [US3] Reject invalid input before assessment in internal/orchestrator/intake.go and internal/orchestrator/run.go.

## Verification

- [x] T009 Document the command in docs/cli.md and run specs/016-cli-issue/quickstart.md.

US1 supplies the shared path for US2 and US3. The invalid URL cases
can run independently of delivery. Exercise the local path first, then
delivery and resume.
