# Implementation plan · Deliver a story

## Summary and technical context

Add opt-in delivery to the existing Go CLI for macOS and Linux. Use Git
plumbing and authenticated GitHub CLI on the host. One process owns the
candidate, original baseline and deadline through review and delivery.

## Constitution check

Before and after design, scope and clarification remain unchanged. Preserve
all M3 gates and model assignments. Only the host can trigger a cycle. Keep
reports private, limit evidence to check identifiers and reproducible actions,
and leave merge to a human. No new Go dependency or background service.

## Project structure

- cli.go and main.go handle consent and usage.
- internal/run owns publication, GitHub operations, CI and report state.
- internal/process keeps subprocess credentials separate.
- Go tests use temporary repositories and a scripted GitHub CLI.
- See [research](research.md), [data model](data-model.md),
  [contract](contracts/cli.md) and [validation](quickstart.md).

## Complexity

Reuse the implementation loop for CI repair. Store progress before writes.
An uncertain write stops for inspection. No automatic replay.
