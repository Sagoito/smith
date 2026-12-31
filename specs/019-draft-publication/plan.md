# Implementation plan — Draft publication

[Specification](spec.md) · [Contract](contracts/publication.md) · [Model](data-model.md)

## Technical context

Separate local review from eligibility to publish. Recompute the decision
in the Go orchestrator from recorded checks, coverage and independent review.
Validate the proposed tree against the checked candidate. Use the existing
branch lease, draft identity, CI cycle and evidence comment paths.

## Constitution check

Preserve the public repository and main checks, preflight, trusted verification,
independent review, private report, budgets and human merge decision. Limit
public output to host-generated evidence. Keep policy edits local.

## Verification

Run the [offline rehearsal](quickstart.md) for branch, draft, comment,
CI and readiness side effects. Include recovery and stale candidate checks.
