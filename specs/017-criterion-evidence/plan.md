# Implementation plan — Criterion evidence

[Specification](spec.md) · [Contract](contracts/review.md) · [Data model](data-model.md)

## Technical context

Extend the Go workflow and Codex review contract. Use the existing
candidate snapshot, sandbox and private journal. Record bounded CLI output
for review after the required commands. Retain the current literal and
probe checks. Independent review sees the resolved story, check records
and changed paths and inspects the diff in place.

## Constitution check

The host controls commands, publication and timing. Keep the existing
mandatory checks, independent reviewer, protected-file rules, correction
budget and human merge decision. A reviewer can identify evidence but
cannot run commands or supply a replacement result. Revalidate the
fingerprint and mappings on recovery and before publication.

## Verification

Run the [offline rehearsal](quickstart.md) and check the saved coverage
and safe summaries. Exercise a nearby regression, malformed mappings,
stale results and a passing suite without an observation.
