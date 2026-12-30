# Regression contract

Run configured checks first. Run the original suite with base and
candidate production, then the selected tests with both versions.
Require matching named results outside the edited test, complete selected
events, a named failure on base and a pass on the candidate. A changed
original expectation must fail at the same named case.

Only independent review confirming the expected behavior can establish
regression evidence. Reject stale or incomplete references. Identify
unrelated failures, weakened tests and unavailable comparisons separately.
A passing aggregate suite alone is insufficient. Test changes still
require human review.
