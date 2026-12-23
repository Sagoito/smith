# Feature specification — Explain test replay results

## User Scenarios & Testing

### US1 — Inspect failure causes (P1)

A reviewer can read the failing test's message even when unrelated passing
tests or sandbox warnings follow it. A setup failure stays visible and
the reviewer decides whether it demonstrates the requested behavior.

### US2 — Measure cost (P1)

An engineer comparing feature trials can see how long replay checks took,
including unsuccessful checks. Old reports remain readable.

### Edge cases

Truncation, build failures, skipped children, missing measurements,
incomplete replays and unrelated test failures need explicit checks.

## Requirements

- Keep bounded failure messages in private checks alongside named results.
- Retain diagnostic fallback when named failure output is unavailable.
- Measure each replay and export only numeric aggregates for timed checks.
- Preserve eligibility, budgets, human review and offline defaults.

## Success Criteria

A failing message survives a long passing log. An unrelated red/green
control still stops in review. Timed reports agree with the offline
summary and older reports never imply a zero-duration replay.
