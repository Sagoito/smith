# Tasks: Clarification and resume

## Setup and foundations
- [X] T001 Script exact answer checks and two decisions in `testdata/fake-codex/main.go` and add a real CLI subprocess fixture in `resume_test.go`.
- [X] T002 Extend `internal/run/report.go` per data-model.md Run.Story, Run.Models, Run.Workspace, Run.Branch, Run.BaseCommit, Run.ActiveElapsed, Run.Deadline, Run.Clarifications, Clarification.Question and Clarification.Answer.

## US1 · Answer later
- [X] T003 [US1] Validate and persist a pause under lock in `internal/run/resume.go`. Check baseline before consuming an answer.
- [X] T004 [US1] Carry the cumulative budget, resolved specification and model history through assessment, implementation and retries in `internal/run/run.go`.
- [X] T005 [US1] Expose run, show and resume in `main.go` and `cli.go` and verify separate processes, opposite choices and a verified file change in `resume_test.go`.

## US2 · Answer now
- [X] T006 [US2] Handle terminal prompts, EOF, blank input, multiple questions and interrupt in `main.go` and `cli.go`. Test with pipes and a terminal.

## US3 · Protect the run
- [X] T007 [US3] Test malformed reports, stale answers, lock contention, replay and checkout drift in `resume_test.go`.
- [X] T008 [US3] Check cumulative time, exhaustion, loop stops and no model substitution in `internal/run/resume_test.go` and `resume_test.go`.

## Validation
- [X] T009 Update `README.md`, run offline checks and record live rehearsal in `specs/002-clarify-resume/quickstart.md`.

## Dependencies and implementation strategy

Build foundations first, then US1, US2 and US3 in order. Exercise each story independently as in the specification. CLI test cases share one file, so keep edits sequential. Independent live and offline checks may run in parallel on separate copies.
