# Tasks — Trusted target

## Foundations

- [x] T001 Trace intake, authentication, resume and write boundaries.
- [x] T002 Define the contract in specs/023-trusted-target/contracts/target.md.

## US1 · Authorize intake

- [x] T003 [US1] Load host settings and validate the target in internal/host and internal/orchestrator.
- [x] T004 [US1] Bind CLI and daemon intake to the private session.

## US2 · Keep authority

- [x] T005 [US2] Recheck target, identity and base in internal/orchestrator/github.go.
- [x] T006 [US2] Derive issue, CI, PR and publication destinations from the binding.
- [x] T007 [US2] Exercise alternate targets, credential isolation and refusal paths with fake hosts.

## Verification

- [x] T008 Update docs/delivery.md and run specs/023-trusted-target/quickstart.md.
