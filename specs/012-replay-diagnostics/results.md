# Replay evidence

## Fresh feature run

Ran the [Doctor story](../../docs/evaluations/m1/stories/doctor.md) against
a fresh clone of 337fbde without a remote. Live assessment, implementation
and independent review each took one call. The candidate changed the CLI,
a test, README and the CLI contract. The original behavior check exercised
all 16 tool availability combinations. The base exited 10, the candidate
passed and all three criteria were verified. The module retained 132 named
results. TestDoctorMissingTools failed on base because the PATH guidance
was absent and passed on the candidate. The reviewer approved. Smith kept
the test addition in human review. No trial patch was published.

Active time was 251,597 ms, including 24,100 ms for assessment, 77,967 ms
for implementation and 11,468 ms for review. The report contained 783,925
input tokens including 692,490 cached, and 3,140 output tokens. The original
report has no per-replay measurement. Its remaining active time includes
other verification and setup.

## Negative control

The offline CLI fixture adds an unrelated setup file and tests only that
it exists. The requested README edit also succeeds. The test fails on the
base and passes on the candidate, exactly like a useful regression test.
Both cases stay in human review after scripted approval. The diagnostic
distinguishes missing setup from missing guidance. A separate control
places 4 KiB of passing-test output after a failure and checks that the
private report retains the failure message.

## Timed replay

Applied the fresh Doctor patch to a second isolated clone of 337fbde
using the 012 runner with scripted agent responses and real sandbox checks.
All three criteria remained verified and 132 original named results
were unchanged. The private check showed the missing PATH guidance in
the actual and expected output without the launcher warning. All four
check fingerprints agreed with the review. The human blocker remained.

| Check | Elapsed ms | Exit |
| --- | ---: | ---: |
| Original suite on base | 29,984 | 0 |
| Original suite on production edits | 33,068 | 0 |
| Added test on base | 6,997 | 1 |
| Added test on candidate | 6,599 | 0 |

The offline preview reported 76,650 ms for four checks out of 151,857 ms
active. Summing nanoseconds before truncation accounts for the difference
from adding the displayed rows. This run overlapped local verification.
Do not infer typical latency or compare model performance from these runs.
No metrics were sent. Both make test and make verify passed.

See the [deferred publication decision](../../docs/vision.md#deferred-decision--draft-prs-for-test-additions).
