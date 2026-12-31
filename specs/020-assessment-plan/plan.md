# Implementation plan — Assessment plan

[Specification](spec.md) · [Contract](contracts/plan.md) · [Model](data-model.md)

## Technical context

Add an assessment response schema and typed runtime plan. Validate it
against the pinned Git tree. Pass its JSON to implementation separately
from the resolved story and the latest correction. Keep review independent.

## Constitution check

The host retains authority over commands, timing, verification, publication
and recovery. The plan grants no capability and stays in the private run.

## Verification

Run the [offline rehearsal](quickstart.md) for missing plans, stale bases,
CLI correction, daemon recovery and the display trial controls.
