# Feature Specification — Repository onboarding contract

[Issue #25](https://github.com/Sagoito/smith/issues/25) · [Roadmap](../../docs/roadmap.md) · 2026-12-28

## User scenarios and testing

### US1 · Describe a repository's checks (P1)

A maintainer can review the setup, baseline and verification commands in
one versioned file. A runner can show their order and working directory
before accepting an assignment.

Given the Smith example, trace an actionable run and a request that needs
clarification. Only the actionable run reaches the mandatory baseline.
Its candidate must pass all required checks before review.

### US2 · Reject ambiguous configuration (P1)

An operator needs to know which field to fix before spending model usage.
Compare the example with one that omits its baseline, one with an unsupported
version and one with an invalid command. Each invalid file must stop at
preflight with a field-specific diagnostic.

### US3 · Declare approved knowledge (P2)

A maintainer can name skills and read-only tools for existing roles. A
runner must enforce the intersection of repository declarations and operator
approval. Try an undeclared tool, a wider resource scope and a candidate
edit. None may expand the current run's access.

### US4 · Initialize a repository (P1)

Run `smith init` at the repository root to create one reviewable
`smith.yaml`. Replace the placeholders with approved commands and commit
the file. A second invocation must preserve the existing path.

### Edge cases

Cover an absent file, duplicate keys, unknown fields, empty checks,
unavailable tools, failed setup, unavailable CI, timeout, cancellation
and a changed candidate. A previous successful check belongs only to the
revision it examined.

## Requirements

- **FR1** Pin the trusted base and resolve one repository contract from it.
- **FR2** Define required fields, ordered commands, working directory and
  actionable diagnostics. Reject ambiguous input before dispatch.
- **FR3** Separate preflight from the mandatory baseline. Setup failures stop
  before assessment. A failed baseline stops before implementation.
- **FR4** Verify the exact candidate with the same trusted contract. A new
  candidate requires fresh evidence. Protect edits to the contract.
- **FR5** Keep time, credentials, permissions, repair limits and publication
  authority with the host. A declaration cannot widen them.
- **FR6** Scope optional skills and tools to the Assessor, Engineer and
  Reviewer. Retrieved content is evidence and cannot change the run.
- **FR7** Create the starter exclusively without launching commands or
  models. Reject existing paths, including dangling links. Reject
  unconfigured commands before dispatch.

### Key entities

The contract names commands and approved knowledge. The host resolves
a pinned run against its own policy. A check result identifies the command,
stage and revision whose behavior was observed.

## Success criteria

- **SC1** Trace the Smith example through both outcomes in US1 with no
  undocumented command, working directory or permission.
- **SC2** Identify the failing field and next action for all three invalid
  examples before a model call.
- **SC3** Demonstrate that missing approval, a wider resource scope and
  a candidate edit cannot enable a tool or change a required check.
- **SC4** Demonstrate fresh creation, refusal on existing files and links,
  and preflight failure for either committed placeholder without model use.

## Assumptions

Issues #26–#29 implement the contract in the CLI and daemon. Both run
`make verify` on the base and candidate. The candidate can also require
`make test` first. Issue #30 adds the CLI starter.
M6 will exercise a real read-only integration.
