# Tasks — Failure diagnostics

## Foundations

- [x] T001 Trace candidate verification, correction and CI recovery.
- [x] T002 Define the correction contract in specs/021-failure-diagnostics/contracts/corrections.md.

## US1 · Attribute failures

- [x] T003 [US1] Bound and redact failure evidence in internal/orchestrator/retry.go, verify.go and probe.go.
- [x] T004 [US1] Identify failing CI commands and operator actions in internal/orchestrator/ci.go.

## US2 · Require current proof

- [x] T005 [US2] Bind review to an iteration in internal/session/report.go and internal/orchestrator/review.go.
- [x] T006 [US2] Revalidate retained state in internal/orchestrator/implement.go and evidence.go.
- [x] T007 [US2] Exercise retries, budgets, redaction and recovery in internal/orchestrator tests and scripted hosts.

## Verification

- [x] T008 Update docs/cli.md and run specs/021-failure-diagnostics/quickstart.md.
