# Regression replay for changed tests

[Issue #57](https://github.com/Sagoito/smith/issues/57) · [Replay diagnostics](../012-replay-diagnostics/spec.md)

## US1 · Compare the same regression on both revisions

After required candidate verification, compare the original named suite
on the pinned base and on production edits alone. Run the new or updated
tests against base production and the exact candidate. Keep the commands,
test names, timings, fingerprints and bounded failure messages for review.

## US2 · Distinguish behavior from infrastructure

An independent reviewer checks that the failure demonstrates the requested
behavior. Flag deleted coverage, weakened assertions and mocks that bypass
the behavior. Keep unrelated failures, skipped or missing tests, broken
setup and unavailable comparisons distinct from a demonstrated regression.
Name the gap and identify reproducible alternative observations when available.

## Success criteria

Added and edited tests can demonstrate the expected red and green results.
Misleading tests, unrelated failures and infeasible comparisons give no
regression proof. The original suite, configured checks and test publication
blocker remain in force. Recheck references and revision identity on recovery.
