# Tasks — Repository onboarding contract

## Setup and foundations

- [x] T001 Identify host controls and roadmap requirements in specs/015-smith-yaml/spec.md.
- [x] T002 Record design decisions in specs/015-smith-yaml/research.md and field definitions in specs/015-smith-yaml/data-model.md.

## US1 · Describe checks

- [x] T003 [US1] Specify Contract, Command, Run and Result in specs/015-smith-yaml/contracts/smith-yaml.md. Trace ordered commands from the example through the actionable and ambiguous cases.

## US2 · Reject ambiguous configuration

- [x] T004 [US2] Give invalid Contract and Command examples and corrective actions in specs/015-smith-yaml/contracts/smith-yaml.md. Check required fields, unsupported versions and malformed arguments.

## US3 · Declare knowledge

- [x] T005 [US3] Define Skill and Tool declarations in specs/015-smith-yaml/contracts/smith-yaml.md. Test the scope rules against absent approvals and a candidate override.

## Review

- [x] T006 Check the walkthrough in specs/015-smith-yaml/quickstart.md against all three stories and verify links.

T001 and T002 guide each story. The command and knowledge examples can
be reviewed independently. Complete the contract before implementing
validation in #26. All three stories must be covered before adoption.

## Base validation · #26

- [x] T007 Exercise missing, malformed and unapproved inputs in internal/orchestrator/config_test.go before model dispatch.
- [x] T008 Read the configuration from the pinned tree in internal/sandbox/worktree/sources.go and validate it in internal/orchestrator/config.go.
- [x] T009 Protect the root file in internal/orchestrator/baseline.go. Exercise a candidate override in run_test.go and a pinned daemon override in internal/orchestrator/config_test.go.
- [x] T010 Supply smith.yaml and update the CLI and daemon fixtures. Document the host policy in docs/architecture.md.

## Preparation · #27

- [x] T011 Exercise ordered setup, a failed command, source mutation and cancellation before dispatch in internal/orchestrator/setup_test.go.
- [x] T012 Prepare a disposable pinned source view in internal/sandbox/worktree/setup.go. Use an offline Go module proxy and private build cache in internal/process/exec.go.
- [x] T013 Reject failed preparation before daemon publication in cmd/smithd/worker_test.go. Document cache preparation and failure handling in docs/cli.md and docs/smithd.md.

## Preflight and baseline · #28

- [x] T014 Check capacity and required exact-base CI within the preflight deadline in internal/orchestrator/run.go and internal/orchestrator/ci.go.
- [x] T015 Run the mandatory gate in a fresh pinned snapshot after actionable assessment. Record separate base evidence in internal/orchestrator/basecheck.go and internal/session/report.go.
- [x] T016 Exercise failure, cancellation, clarification, ordering and recovery in run_test.go, internal/orchestrator/delivery_test.go and cmd/smithd/worker_test.go.

## Candidate verification · #29

- [x] T017 Resolve approved command lists once in internal/orchestrator/config.go and run each check against the fingerprinted snapshot in internal/sandbox/worktree/driver.go.
- [x] T018 Require ordered passing results at review, publication and recovery. Reject stale, missing and duplicate evidence in internal/orchestrator/verify.go.
- [x] T019 Test command order, skipped targets, runner failures, repair and stale evidence in internal/orchestrator/delivery_test.go, internal/orchestrator/baseline_test.go and internal/orchestrator/publish_test.go.

## Initialization · #30

- [x] T020 [US4] Add exclusive starter creation and CLI help in main.go. Document repository command selection in docs/cli.md.
- [x] T021 [US4] Exercise fresh setup, existing paths, symlinks and preflight rejection of both placeholders in init_test.go.
