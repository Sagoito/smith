# Review contract

The reviewer gets the resolved story and confirmed decisions, paths,
fingerprint, current checks and original evidence. Inspect the diff and
untracked files read-only. Exclude the engineer's summary and verdict.

For an open criterion, return its ID, candidate fingerprint, outcome
and the exact IDs, output streams and exit codes of the observations used.
A supported or contradicted
claim needs at least one observation. Missing evidence stays missing.
Do not infer a result from a passing build or aggregate test exit alone.

The host rejects duplicate or unknown mappings and mismatched revisions.
For edits to `main.go` or `cli.go` without a selected probe, the host
observes version output, invalid arguments, help and Doctor. It also checks
the version commands with injected release and commit values. A criterion
outside those observations stays open unless a literal or probe covers it.
Literal assertions and exact probe matches retain their existing rules.
Only full support and approval can clear the evidence gate. Other blockers
remain in force.
