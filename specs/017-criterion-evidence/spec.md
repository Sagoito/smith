# Criterion evidence for independent review

[Issue #56](https://github.com/Sagoito/smith/issues/56) · [Roadmap](../../docs/roadmap.md)

## US1 · Review a natural-language request

A reviewer can trace each criterion to an observation of the checked
candidate. The reviewer sees the original request, confirmed answers,
changed paths, diff and relevant results. The engineer's transcript and
verdict stay out of review. Keep literal checks and exact probe matches.

Exercise a new CLI behavior with a passing unit suite. Inspect the private
record for the observed command, output, exit and candidate fingerprint.

## US2 · Stop on a gap or contradiction

A nearby regression can escape that suite. Demonstrate that observing
the neighboring command exposes the change. Reject invented IDs, stale
checks, ambiguous mappings and unsupported assertions. Keep missing and
contradicted results visible even when the reviewer votes to approve.

## Success criteria

Each original criterion has a supported, contradicted or missing result.
Only complete evidence and independent approval can pass the local gate.
The public summary uses host-generated references. Preserve existing
policy, test-edit and CI gates.
