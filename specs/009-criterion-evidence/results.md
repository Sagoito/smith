# Criterion attribution results

On macOS arm64 with Go 1.27.5, replayed both retained [008 patches](../008-behavior-probes/results.md)
in separate clones of 2b30d2f with no remote. A scripted assessor selected
the original probe, a scripted implementation applied the saved changes
including new files, and a scripted reviewer approved. Smith ran real
sandboxed builds, probes and make verify. No model or GitHub calls were
needed. This isolates attribution from model quality.

| Story | Base probe exit | Candidate probe exit | Verified in 008 | Verified in replay | Remaining blocker |
| --- | ---: | ---: | ---: | ---: | --- |
| Doctor | 10 | 0 | 0/3 | 3/3 | New test function in main_test.go |
| Display | 10 | 0 | 0/4 | 4/4 | New show_test.go |

Both reports associated the mismatch with the base commit and every
observation with 1-probe. The candidate build, probe, make verify and
review fingerprints agreed. Both runs stopped at needs_review. No draft
was published. These two examples do not estimate success on unseen stories.

The replay also exposed misleading next steps about unverified criteria
when only test review remained. The handoff now points to the reported
blocker. A subsequent standalone sandbox check of the display binaries
covered the pending question, candidate, review, branch, PR and CI lines.
The base lacked the duration and the patched binary passed. Offline controls
reject a missing next action and an altered review decision.

Regression cases cover reordered criteria, added clauses, repeated criteria,
stale fingerprints, malformed observations and test edits. Run make test
and make verify to repeat the offline suite.

## What to verify next

A separate experiment used disposable clones of 2b30d2f. For each story,
run `go test -json -count=1 .` in the workspace sandbox on the base, then
with just the changed production file. Compare terminal outcomes by test
name. All 53 root-package tests and subtests had identical outcomes in each
comparison. With the new tests present, run each named test with an anchored
`-run` filter on both versions. TestDoctorMissingTools and TestShow (including
all four subtests) failed on base and passed on patched production code.
Both failures reached the named tests.

This was a manual feasibility check limited to the root package. Smith
does not yet perform it. The next step is to recognize purely additive
test changes and collect evidence that original obligations still run.
Include controls for removed assertions, skipped tests, test setup changes
and compile failures before considering any change to review policy.

Both make test and make verify passed after the handoff and probe updates.
