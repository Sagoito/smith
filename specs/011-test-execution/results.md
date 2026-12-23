# Test execution results

A development build of 011 ran both saved patches concurrently in fresh
clones of 04f423f on macOS arm64 with Go 1.27.5. The assessor, patch
application and reviewer were scripted. Real sandboxed builds, probes,
make verify and four test executions ran in each trial.

| Story | Criteria | Original named results | Added test | Base / candidate exit | Active ms |
| --- | --- | --- | --- | --- | --- |
| Doctor | 3/3 | 129 unchanged | TestDoctorMissingTools | 1 / 0 | 230935 |
| Display | 4/4 | 129 unchanged | TestShow | 1 / 0 | 231054 |

The base probes exited 10. Candidate probes and make verify exited zero.
The original suite exited zero on base and production changes alone.
Every candidate check matched the review fingerprint. Both patches remained
in human review after scripted approval. Timings include all checks and
overlap with local verification. They cannot establish typical latency.

The final build also reports named addition outcomes and rejects an
all-skipped original suite and unexpected top-level tests. The offline
CLI exercise ran the four commands on a temporary Go module. Controls
covered absent, incomplete, duplicate, skipped, changed and failed events,
build failures, hidden files, source mutation and fingerprint drift.

The first verification stopped on a capitalized error string. After the
wording fix, make test and make verify passed. No verification rule changed.

## Remaining decision

The original suite comparison detects changed outcomes. A base test
failure still needs interpretation. Before changing the human review
rule, evaluate a fresh implementation and examples where the failure is
unrelated to the requested behavior. Track added elapsed time separately.
