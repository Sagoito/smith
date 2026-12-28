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
