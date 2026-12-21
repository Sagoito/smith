# Tasks · Deliver a story

## Foundations

- [X] T001 Persist consent and cycle state in internal/run/report.go and expose --deliver in cli.go and main.go.

## US1 · Draft

- [X] T002 [US1] Test fingerprint drift and isolated publication in internal/run/publish_test.go.
- [X] T003 [US1] Build commits without modifying either index in internal/run/publish.go and workspace.go.
- [X] T004 [US1] Validate origin and create a draft in internal/run/github.go.

## US2 · Readiness

- [X] T005 [US2] Exercise stale and successful results in internal/run/delivery_test.go.
- [X] T006 [US2] Match Verify and attach evidence before readiness in internal/run/delivery.go and github.go.

## US3 · Recovery

- [X] T007 [US3] Test failure classification and cycle exhaustion in internal/run/delivery_test.go.
- [X] T008 [US3] Reuse the correction loop in internal/run/implement.go and bound reruns in delivery.go.

## Handoff

- [X] T009 Update README.md and docs/architecture.md and run make verify.

Each phase depends on the preceding phase. The draft is the first independently
testable increment. Git and CLI fixtures can be developed in parallel.
