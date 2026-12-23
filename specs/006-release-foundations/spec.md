# M4.1 · Verify and release Smith

**Branch** `codex/006-release-foundations` · **Status** Draft implementation, activation pending · **Created** 2026-12-21

Smith should help build its next version. Maintainers need individually visible
checks, identifiable builds and a repeatable release after human approval.

## User scenarios and testing

### US1 · Identify the running binary (P1)

Given an installed Smith binary, an operator can report its version and source
revision without credentials, network access or an agent. A development build
identifies itself honestly. Invalid arguments fail and existing commands retain
their behavior. [Story](stories/01-version.md)

### US2 · Review independent checks (P1)

Given a draft or ordinary change, a reviewer can see quality, tests, security,
platform builds and offline acceptance separately. One failure leaves unrelated
results visible. Missing, skipped or cancelled checks cannot give Smith permission
to mark a change ready. The same checks are available locally and on the merged
revision. [Story](stories/02-ci.md)

### US3 · Rehearse a distribution (P2)

Given a clean source revision, a maintainer can build four downloadable archives
and verify their checksums locally without a remote write. Extracted binaries
identify the same revision. [Story](stories/03-package.md)

### US4 · Publish after review (P2)

Eligible changes accumulate in one release proposal with version and release
notes. A human merges the proposal. Once that exact revision passes verification,
Smith's distribution is published automatically in the private repository.
A normal feature merge cannot publish a stable release. [Story](stories/04-release.md)

### Edge cases

- A workflow cannot open a proposal, the source advances, a tag exists on
  another revision, an upload stops midway or the same event arrives twice.
- A candidate changes verification policy. Keep it available for inspection.
  It cannot authorize itself or alter the checks used to judge its own run.

## Requirements

- FR1. Preserve existing CLI behavior and report a deterministic version and revision.
- FR2. Keep every existing check, make the final result depend on all required
  checks and count parallel checks as one Smith cycle.
- FR3. Build Linux and macOS distributions for amd64 and arm64. Supply release
  notes, four archives and one checksum list. Demonstrate a corrupt file is rejected.
- FR4. Restrict release writes to reviewed, verified revisions. No PR checks can
  publish. Stop on ambiguous ownership, missing authority or inconsistent assets.
- FR5. Retrying must never move a tag, duplicate a release or replace different bytes.
- FR6. Submit each story to the pinned prior Smith version first. Record assistance,
  verification gaps and human takeover separately from successful completion.

### Key entities

A story trial records interventions and outcomes. A verification run covers
one revision. A release proposal identifies one version and reviewed revision.
Its distribution contains four independently identifiable archives.

## Success criteria

1. All four stories have a first-run record with explicit evidence or a blocker.
2. Every PR exposes five check categories. The final result is positive only
   for the all-success case across the failure matrix.
3. All four archives match the checksum list and the native binary reports the
   expected revision. A changed byte invalidates the affected archive.
4. One approved release produces exactly one complete private release. Repeated
   events, failed checks and conflicting tags produce zero unintended writes.
5. A maintainer can trace a downloaded build back to the source and reproduce a
   failed check from the operator guide without reading agent transcripts.

## Assumptions

Start with v0.1.0, with subsequent versions driven by conventional changes.
A release PR is the human release decision. Repository visibility stays private.
Live model evaluations remain a separate opt-in activity. Package registries,
automatic installation, signing and unattended merging are outside M4.1.
