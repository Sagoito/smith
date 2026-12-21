# M4.1 tasks

## Setup and foundations

- [X] T001 Record the four inputs in stories/ and the prior runner in trials.md using [Trial.input](data-model.md).
- [X] T002 Run Smith and record first stops, retries and external observations in trials.md using [Trial.outcome](data-model.md).
- [X] T003 Confirm the reviewed baseline, local feature pointer and trusted tool snapshot for each implementation in trials.md.

## US1 · Identify a build

Goal: report an exact local or released identity. Test both builds independently.

- [X] T004 [US1] Review the retained candidate, add command and linker-build regression coverage in main_test.go and compare with [Distribution.revision](data-model.md).
- [X] T005 [US1] Implement version and help in main.go. Document the two build forms in README.md.

## US2 · Review independent gates

Goal: six separately observable results and one reliable verdict. Test every non-success result.

- [X] T006 [P] [US2] Test aggregate result handling and actual dependency wiring in testdata/verify-aggregate.sh and internal/run/delivery_test.go against [Verification.results](data-model.md).
- [X] T007 [P] [US2] Factor shared Makefile leaves, keep the full test suite and verify nonempty acceptance selection. Exercise the trusted snapshot path in internal/run/baseline_test.go.
- [X] T008 [US2] Update .github/workflows/verify.yml using [Verification.identity](data-model.md) and [Verification.results](data-model.md). Run actionlint and a draft PR rehearsal.

## US3 · Rehearse artifacts

Goal: one reproducible matrix. Test archive contents, checksum rejection and the extracted command.

- [X] T009 [US3] Protect release policy paths in internal/run/baseline.go with positive and negative tests in internal/run/baseline_test.go.
- [X] T010 [US3] Implement .goreleaser.yaml and scripts/check-release-assets.sh for [Distribution.assets](data-model.md) and [Distribution.revision](data-model.md). Rehearse without publishing.
- [X] T011 [US3] Document native extraction, version and corruption checks in docs/release.md. Add a combined packaging test to .github/workflows/verify.yml.

## US4 · Automate reviewed releases

Goal: one release per approved version. Test two successive versions and interrupted upload recovery offline.

- [ ] T012 [US4] Rerun stories/04-release.md on integrated main and record remaining interventions in trials.md.
- [X] T013 [US4] Test conventional history and configure release-please-config.json and .release-please-manifest.json using [Proposal.version](data-model.md).
- [X] T014 [US4] Add main-only jobs in .github/workflows/verify.yml. Require [Proposal.origin](data-model.md), [Verification.identity](data-model.md) and [Distribution.revision](data-model.md).
- [X] T015 [US4] Exercise conflict, duplicate and partial release cases with scripted responses in testdata/release and verify [Distribution.assets](data-model.md). Document recovery in docs/release.md.

## Handoff and dependencies

- [ ] T016 Run make test and make verify and record a combined dry run in trials.md. Check permissions and confirm the activation decision with the repository owner.
- [ ] T017 After authorization and human release merge, verify the real private downloads and record evidence in docs/release.md.

US1 is the smallest shippable change. US1 and US2 can proceed in parallel.
Within US1 draft help examples alongside the tests. Within US2 run T006 and
T007 independently. US3 requires US1 for native validation. Draft its operator
guide while preparing checks. US4 needs all three. Test release history and
recovery fixtures independently before wiring writes. Publish only after T016.
