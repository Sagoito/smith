# Implementation plan — Implementation clarification

[Specification](spec.md) · [Contract](contracts/resume.md) · [Model](data-model.md)

## Technical context

Extend the local session lock, existing worktree driver and implementation
loop. Preserve the assessment and baseline. Compare the retained patch,
index and prepared inputs before recording the answer. Count each dispatch
against the existing limit and recheck the final candidate.

## Constitution check

Go owns the private checkpoint, limits, authorization and completion gates.
Keep user input outside the agent process. Resume only from the same
checkout with the original instructions. Keep daemon workers unattended.

## Verification

Run the [offline rehearsal](quickstart.md) with scripted models and hosts.
