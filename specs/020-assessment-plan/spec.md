# Structured investigation handoff

[Issue #60](https://github.com/Sagoito/smith/issues/60) · [Display experiment](../007-feature-handoff/spec.md)

## US1 · Reuse the investigation

An actionable assessment identifies files, interfaces, risks and a test
plan for the pinned base. The engineer receives the plan with the original
request and confirmed decisions on every attempt. Corrections also receive
the latest diagnostic. No extra model call is needed.

## US2 · Reject invalid plans and misleading assumptions

Stop before implementation with a specific diagnostic for missing, invalid
or stale plans. Keep the plan private and advisory. The engineer checks
findings against the repository. Independent review sees the resolved
request, diff and observations without the plan.

## Success criteria

The CLI and daemon use the same validated contract. The display regression
and a misleading plan that changes neighboring output cannot clear review.
The plan cannot modify permissions, requirements, budgets or checks, or
supply proof. Clarification and decline still stop before implementation.
