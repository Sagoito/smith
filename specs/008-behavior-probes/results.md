# Behavior probe evidence

Three headless local runs on macOS arm64 with Go 1.27.5, Codex CLI
0.180.0-alpha.5, Luna assessment and Sol implementation and review. Each
runner targeted a fresh clone of its own commit with no remote, copied
verification tools and the 008 feature pointer. Inputs were unchanged
external copies of the [display story](../007-feature-handoff/story.md) and
[Doctor story](../../docs/evaluations/m1/stories/doctor.md).

| Story and commit | Active ms | Input tokens | Base | Candidate | Outcome |
| --- | ---: | ---: | --- | --- | --- |
| Display b0dc8c5 | 25,268 | 159,684 | Setup failure | No implementation | Failed |
| Doctor b0dc8c5 | 144,868 | 506,091 | Missing PATH guidance | All 16 masks passed | Needs review |
| Display 8e411b8 | 195,731 | 998,111 | Missing elapsed time | Four cases and adjacent command passed | Needs review |

The assessor selected the intended check each time. The first sandbox
exposed a fixture error. The report directory appeared inside the simulated
checkout, violating Smith's storage rule. Using a separate checkout below
the temporary home fixed the fixture. The second version also keeps sandbox
launcher warnings on stderr out of exit-10 correction advice.

Both completed implementations took one attempt, passed make verify and
received positive review. Neither was delivered. All seven criteria still
lacked a host-approved mapping. Both patches included regression tests.
These are overlapping runs on different commits. They establish feasibility,
not a performance comparison. No model retries were needed in the successful
cases. The repair path was exercised with scripted workers only.

## Independent observations

- The retained isolated show patch from [007](../007-feature-handoff/results.md)
  passed. The two shared-printer variants failed the neighboring command
  check. One also missed an explicit zero. The display control with no output
  change failed all three known-duration cases.
- An earlier Doctor candidate passed all tool combinations. A command that
  stopped after the first missing tool failed on missing subsequent output.
  A bare PATH mention failed the guidance check. These match narrow expected
  conventions. Other ways of explaining PATH may need a different check.
- For each successful live candidate, extract HEAD into a clean directory,
  copy only its changed test file and run the named test under the workspace
  sandbox with a writable temporary Go cache. TestDoctorMissingTools failed
  on missing guidance. TestShow failed on missing output in four subtests.
  Adding only main.go or cli.go respectively made the same tests pass.
  A first attempt with a read-only cache failed during setup and was excluded.
- Offline CLI tests cover selection, invalid paths, base already passing,
  setup failure, empty diagnostic, proposed replacement of a probe, and
  repair with unchanged model assignment. The new project fixtures run
  under make test and make verify. Both commands passed.

## Next decision

A selected check only establishes its observed properties. For example,
the saved-report cases exercise the display of an already computed duration.
They cannot establish the correctness of accounting during a real pause.
Reuse the separate resume regression when establishing that obligation.
Before changing readiness, require an independently reviewed mapping of
each criterion, including preservation, and evidence that original tests
remain effective. A whole-probe exit code cannot establish those facts.
