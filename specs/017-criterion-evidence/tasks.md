# Tasks — Criterion evidence

## Setup and foundations

- [x] T001 Trace review, recovery and delivery in internal/orchestrator/review.go and internal/orchestrator/implement.go.
- [x] T002 Define coverage and observation rules in specs/017-criterion-evidence/contracts/review.md.

## US1 · Review a natural-language request

- [x] T003 [US1] Capture sandboxed CLI observations in internal/sandbox/worktree/replay.go and internal/orchestrator/verify.go.
- [x] T004 [US1] Extend the review contract in internal/runtime/runtime.go, internal/codex/schemas/review.json and agents/reviewer/instructions.md.
- [x] T005 [US1] Record coverage and validate references in internal/session/report.go and internal/orchestrator/evidence.go.

## US2 · Stop on a gap or contradiction

- [x] T006 [US2] Exercise invalid and stale mappings in internal/orchestrator/evidence_test.go.
- [x] T007 [US2] Exercise the short command and a nearby regression in run_test.go and testdata/fake-codex/main.go.
- [x] T008 [US2] Guard publication and recovery in internal/orchestrator/publish.go and internal/orchestrator/implement.go.

## Verification

- [x] T009 Update docs/cli.md and run specs/017-criterion-evidence/quickstart.md.

The sandbox and schema changes can be tested independently. Both feed the
coverage gate. Exercise rejection and recovery before publication.
