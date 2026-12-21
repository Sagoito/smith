# Tasks: Verify a story

## Setup and foundations
- [X] T001 Extend assignments and the verdict schema in `internal/codex`. Extend `internal/run/report.go` and scripted dispatch in `testdata/fake-codex/main.go`.

## US1 · Separate workspace
- [X] T002 [US1] Test retained edits and pause behavior in `resume_test.go` and `run_test.go`. Allocate after assessment in `internal/run/implement.go`, preserving cancellation evidence and trusted inputs in `internal/run/baseline.go`.

## US2 · Bounded verification
- [X] T003 [US2] Exercise sandbox failure in `run_test.go`. Route every command through `internal/process` in `internal/run/verify.go` and support an offline scanner in `Makefile`.

## US3 · Independent evidence
- [X] T004 [US3] Test rejection, incomplete evidence, drift and resolved decisions in `run_test.go` and `resume_test.go`. Implement `internal/run/review.go` and gate completion.

## Validation
- [X] T005 Update `README.md` and `docs/architecture.md`, verify using the live sandbox and record results in `specs/003-verify-story/quickstart.md`.

## Dependencies

Build in sequence. Each story uses the shared CLI fixture and depends on the
previous step. Run focused tests during each step and the full suite at handoff.

## M3.1 · Instructions and skills

- [X] T006 Extract common and role guidance into `agents/` and reusable procedures into `skills/`. Test stage composition in `agents/prompts_test.go`.
- [X] T007 Pin instructions across resume in `internal/run/resume.go`. Test stale versions and proposed guidance edits in `resume_test.go` and `run_test.go`.
- [X] T008 Replay the display regression and document the new workflow in `README.md` and `docs/architecture.md`.
- [X] T009 Audit role and skill contracts. Exercise late ambiguity and sandboxed test edits in `run_test.go` and repeat the live display regression.
