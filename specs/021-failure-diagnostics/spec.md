# Focused diagnostics and fresh verification

[Issue #61](https://github.com/Sagoito/smith/issues/61) · [Trusted checks](https://github.com/Sagoito/smith/issues/29)

## US1 · Correct a candidate failure

The engineer receives the failing command, a bounded redacted diagnostic
and an affected location when known. A baseline, infrastructure or ambiguous
failure stops with an operator action. Keep prior checks in the private
record and never forward raw logs.

## US2 · Verify the repaired revision

After every repair, run the complete trusted candidate checks and obtain
fresh independent review before publishing. Revalidate retained state on
recovery. A result for another attempt or candidate cannot satisfy a gate.

## Success criteria

Exercise repair, stale evidence, repeated failure, service outage and CI
repair through scripted model and host calls. Preserve assignments, active
time, three corrections and two CI cycles. Confirm zero premature writes,
extra attempts or credential exposure.
