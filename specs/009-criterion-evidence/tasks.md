# Tasks

## Foundations
- [x] T001 Specify Observation.criterion and Observation.observed in data-model.md and contracts/observations.md.

## US1 — Report matching observations
- [x] T002 [P] [US1] Test the two project probes in testdata/test_probes.py and add success observations to testdata/smith/.
- [x] T003 [US1] Test revision and attempt matching in internal/run/probe_test.go and set Evidence.checkID and Evidence.reference in internal/run/verify.go.

## US2 — Preserve gaps
- [x] T004 [US2] Exercise an added clause, reordering, invalid observations and changed tests in run_test.go and internal/run/probe_test.go.
- [ ] T005 Record the evidence in results.md and run make test and make verify.

T002 and T003 can proceed together. Complete both before T004 and T005.
