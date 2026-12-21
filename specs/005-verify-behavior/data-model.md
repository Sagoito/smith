# Proposed run data

| Record | Contents | Invariant |
| --- | --- | --- |
| Criterion | Stable ordinal, original text, confirmed decisions | No clause can silently disappear. |
| Verification plan | Story revision, base commit, trusted registry version, criterion-to-check mappings and remaining gaps | Freeze after clarification, before edits. Invalidate if its inputs change. |
| Observation | Check ID, fixture ID, expected property, change or preserve, observed result, exit and revision | A change needs the expected discrepancy on base. Preservation needs both revisions to pass. |
| Test delta | Paths, added cases, changed pre-existing checks, baseline and candidate test outcomes | Require a positive determination for additions. Unknown impact stops delivery. |
| Review | Revision, criterion coverage, decision, finding and supporting check IDs | Only current evidence counts. Model approval cannot replace proof. |
| Run totals | Calls, corrections, CI cycles, active seconds, human decisions and stop reason | Include every attempt, including failures. Do not restart budgets. |

## Lifecycle

Assess → clarify if necessary → freeze checks → observe base → implement →
run isolated checks → independent review → optional delivery → human review.

A defect consumes an existing correction and returns to implementation. Discard
prior candidate proof for readiness, keeping history for diagnosis. If the
story changes materially, obtain a decision and replan before further work.
M5 does not resume a previously interrupted external write. Keep runtime data
outside Git. Expose only sanitized observations in the PR.
