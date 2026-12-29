# Implementation plan — CLI issue intake

[Specification](spec.md) · [Decisions](research.md) · [Data model](data-model.md)

## Technical context

Use the existing Go CLI, host client and private SQLite journal on macOS
and Linux. Keep file parsing before run creation. Resolve issue input after
pinning the base in the existing ten-second preflight. Pass the parsed
story through the regular CLI assessment and delivery path.

## Constitution check

The URL identifies the assignment. The operator controls delivery and
answers. The pinned checkout controls verification. Keep the existing
time and correction limits, independent review and human merge decision.
Use the private report for issue data and the existing public evidence
format. No new dependencies or permissions are required.

## Verification

Run the [offline scenarios](quickstart.md) and check the
[CLI contract](contracts/cli.md) against both flags and the saved report.
Use the existing delivery fixture to observe remote refs and API writes.
