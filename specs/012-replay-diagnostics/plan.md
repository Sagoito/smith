# Plan — Replay diagnostics

## Summary and technical context

Use Go event output for failed tests after validating terminal outcomes.
Measure wall time around each disposable view with the monotonic clock.
Extend the existing Python preview. No dependencies or network changes.

## Constitution check

The agent cannot authorize itself. Retain the blocker and existing tests.
Check privacy with injected diagnostic fields and offline export.

## Project structure

See [research](research.md), [model](data-model.md),
[contract](contracts/checks.md) and [validation](quickstart.md).
