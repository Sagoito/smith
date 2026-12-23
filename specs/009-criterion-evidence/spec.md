# Feature Specification — Attribute behavioral evidence

## User Scenarios & Testing

### US1 — Trace a criterion to an observation (P1)

An engineer delegates an existing Doctor or saved-time story. The report
identifies the exact observation for each covered criterion and the revision
checked. Reordering criteria preserves the mapping. A reviewer can inspect
the observation without trusting the implementer's description.

### US2 — Keep missing evidence visible (P1)

An engineer adds another requirement to the same story. A successful
probe must leave the additional requirement open. Neither a favorable
review nor an old check can fill the gap.

### Edge Cases

Legacy text output, invalid or duplicate records, extra clauses, missing
observations, repeated criteria, stale evidence, storage changes and skipped
checks must not cause false readiness.

## Requirements

- FR1. Require a reviewed base check, a demonstrated mismatch on that base
  and success on the same candidate fingerprint as full verification.
- FR2. Accept only unique, complete, exact observations for otherwise
  unsupported criteria. Preserve existing file and help verification.
- FR3. Keep diagnostics private. Include safe check references at handoff.
- FR4. Preserve independent review, policy paths, test protection, limits
  and all existing mandatory checks. This feature only addresses mapping.

## Success Criteria

All seven criteria in the two pilot stories have observable, independently
replayable checks. All partial, malformed and stale controls remain blocked.
The positive case with edited tests still requires test review. The previous
script format continues to work as a supplemental check.

## Assumptions

Reviewed project checks are trusted only from the base revision. Equivalent
phrasing needs human review. Human merge authority remains unchanged.
