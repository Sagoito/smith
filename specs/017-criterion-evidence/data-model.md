# Evidence records

A check belongs to one attempt and fingerprint. An observed CLI invocation
records its command, stdout, stderr and exit code. The run report also keeps
the original evidence from literal assertions and trusted probes.

Coverage has one row per original criterion in input order. Each row
records the criterion ID and text, fingerprint, result, check IDs and a
host-generated summary. Confirmed answers stay in the private clarification
history. The reviewer cites IDs from the current attempt. The host resolves
them against its own records.
