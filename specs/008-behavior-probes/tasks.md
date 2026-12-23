# Tasks

## Setup and foundations
- [x] T001 Record the pilot boundaries in specs/008-behavior-probes/contracts/probe.md.
- [x] T002 Exercise Probe.name and Probe.source from data-model.md in internal/run/probe_test.go.

## US1 — Observe both interfaces
- [x] T003 [P] [US1] Test retained candidates with testdata/smith/show_active_ms.py and all tool subsets in testdata/smith/doctor_missing_path.py.
- [x] T004 [US1] Offer names in agents/prompts.go and agents/assessor/instructions.md and validate the selection in internal/run/run.go and internal/run/probe.go.
- [x] T005 [US1] Record Check.attempt and Check.exit from data-model.md in internal/run/implement.go and internal/run/probe.go.

## US2 — Repair
- [x] T006 [US2] Integrate the probe with internal/run/verify.go and test corrections and setup failures via run_test.go and testdata/fake-codex/main.go.

## Handoff
- [x] T007 Document evidence and limitations in README.md and specs/008-behavior-probes/results.md. Run make test and make verify.

T003 can run alongside T002. Complete US1 before US2.
