# Implementation plan — Failure diagnostics

[Specification](spec.md) · [Contract](contracts/corrections.md) · [Model](data-model.md)

## Technical context

Extend the existing retry and CI classification paths. Sanitize diagnostic
text before bounding it and preserve the failing command and location.
Keep attempt evidence distinct across retries and recovery.

## Constitution check

The host controls the mandatory checks, limits, model assignments and
publication. A failure cannot authorize a weaker check. Keep raw logs and
credentials out of prompts and public records.

## Verification

Run the [offline rehearsal](quickstart.md) for local and CI correction,
error redaction and recovery.
