# Implementation plan — Regression replay

[Spec](spec.md) · [Contract](contracts/replay.md) · [Model](data-model.md)

## Technical context

Extend named Go test selection. Reuse four sandboxed views, existing
check IDs and event validation. Compare isolated edits to test bodies.
Provide the reviewer with the observed failure and exact revision. Record
its judgment separately from the host comparison.

## Constitution check

The host controls checks and publication. Keep the candidate suite,
policy protections, human review and time limit. Do not equate an exit
code with a behavioral failure. Keep diagnostics private.

## Verification

Run the [offline rehearsal](quickstart.md) for positive and negative
controls. Inspect the private report, including stale references.
