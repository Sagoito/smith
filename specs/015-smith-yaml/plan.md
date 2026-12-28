# Implementation plan — Repository onboarding

Use the [specification](spec.md), [contract](contracts/smith-yaml.md)
and [rehearsal](quickstart.md) for issue #25. This change documents the
interface for Go runners on macOS and Linux. It introduces no dependencies
or execution path.

## Technical context

The [current host](../../internal/orchestrator/run.go) resolves HEAD before
assessment. The [workspace driver](../../internal/sandbox/worktree/driver.go)
uses a trusted Makefile and source snapshot. Start with those commands in
the example. Use the existing host budget, evidence records and private
scratch space. The ten-second target applies to preflight on a ready runner.

## Constitution check

The request and trusted base remain authoritative. Required commands must
produce independent evidence for the checked revision. Repository data and
retrieved material cannot expand access. Preserve the active limit, three
implementation corrections and two CI cycles including the first. Keep
credentials and transcripts outside the repository. A human owns merge.

## Design and rollout

[Decisions](research.md) and [data model](data-model.md) describe the
smallest shared format. The [tasks](tasks.md) cover contract review.
Implement base validation in #26, workspace preparation in #27, ordering
in #28, candidate verification in #29 and scaffolding in #30. Exercise
scoped read-only retrieval in M6.
