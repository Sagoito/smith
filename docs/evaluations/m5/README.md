# Where Smith still needs an engineer

**Decision proposed for M5** · Give Smith responsibility for proving a change,
including its own regression coverage. Keep the final merge with a human.
A clear supported story should reach a reviewable PR without a person writing
checks, translating a requirement, choosing commands or restarting a worker.

[Published practice](industry.md) · [Replay](replay.md) · [M5 spec](../../../specs/005-verify-behavior/spec.md) · [Technical plan](../../../specs/005-verify-behavior/plan.md)

## Two live replays on merged M4

On 21 December 2026 we built `cd1d789` on macOS arm64 with Go 1.27.5 and
Codex CLI 0.179.0. We used the original M1 stories, Luna for assessment
and Sol for implementation and fresh review. Each ran locally in a separate
clone with no remote. No patches were published. Active times come from
the private reports and exclude the independent experiments below.

| Story | Active time | First outcome | Final local outcome | Criteria verified by Smith |
| --- | ---: | --- | --- | ---: |
| [Doctor](../../../testdata/stories/doctor.md) | 102.8 s | Needs review | Needs review | 0/3 |
| [Markdown](../../../testdata/stories/markdown.md) | 115.0 s | Clarification | Needs review after one answer | 1/3 |

Both full candidate checks passed and both fresh reviewers approved. Smith
stopped both runs on the first unsupported criterion. The only verified
criterion was the word “asterisk” in README. The [binding rules](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/evidence.go)
recognize file literals and two help patterns. The [test change gate](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/verify.go)
would still stop both candidates even with complete behavioral proof.
The [M1 evaluation](../m1/README.md) already showed a similar gap. Two selected
examples demonstrate a mechanism and cannot estimate overall success rates.

### What the separate checks showed

| Experiment | Base | Candidate |
| --- | --- | --- |
| [Doctor lookup fixture](../../../testdata/replay/doctor/probe_test.go) | First missing tool lacked PATH guidance | All 16 availability combinations passed. The diff contained a concrete PATH suggestion. |
| [Parser fixture](../../../testdata/replay/markdown/probe_test.go) | Rejected both mixed orders and all-asterisk input | Preserved order for four valid inputs and rejected four malformed inputs. |
| Original affected package tests with only production changes applied | Existing suite retained | Both packages passed without the agent's test edits. |
| Agent-written regressions | Each failed on the intended assertion against base code | Both passed in the full candidate checks. |

Doctor added a new test between existing functions. Markdown added a new test,
an import and negative cases inside an existing table. The new Doctor test
asserted the entire sentence, which could reject another useful wording.
A narrow structural policy would still flag the Markdown table edit. Guide
the implementer to add a separate test when preserving existing declarations
is easier to verify. Do not equate any test edit with lost coverage.

The Markdown assessor asked whether an all-asterisk list was valid. We
answered yes as an evaluation assumption and counted it as an intervention.
The original requirement permits both markers at the item level. A proposed
default is to apply that rule uniformly unless repository evidence says
otherwise. The [units case](../../../testdata/stories/units.md) explicitly leaves a
decision open and should still pause. Neither assumption changes product code.

The fixtures were written outside the candidate and run separately. They were
not blinded or pre-registered. They exercise selected functions, not an installed
binary. The first preservation attempt hit a sandbox cache write error. We
repeated it with a writable temporary Go cache under the same sandbox.
See the [replay procedure](replay.md) for limitations and reproduction.

## Autonomy audit

| Stage | What still requires a person | Recommended next step |
| --- | --- | --- |
| Intake | A person prepares a clean checkout, installs tools and initiates a run. [Delivery eligibility](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/delivery.go) is checked after implementation. | Preflight opt-in delivery before spending model calls. Automate workspace preparation before adding an issue queue. |
| Clarification | [Resume](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/resume.go) works at assessment. A [late question](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/implement.go) requires starting again. Answers stay run-local. | M5 distinguishes material decisions from reversible defaults. Later support safe mid-run pauses and reviewed reuse of recurring decisions. |
| Acceptance | The implementer can satisfy behavior the host cannot observe. Clarifications reach prompts while checks use original criteria. | M5 freezes a criterion-by-criterion plan after decisions, with base, candidate and preservation evidence. |
| Tests | The [engineer](../../../agents/engineer/instructions.md) must add regressions but test changes cannot reach delivery. | M5 admits independently verified additions, keeps original checks and flags ambiguous weakening. |
| Review | A [rejection](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/review.go) stops the run, including for a fixable defect. An approval can coexist with missing host proof. | M5 permits one evidence-backed correction inside existing limits. Never let a verdict supply missing proof. |
| Delivery | [M4 rehearsal](../../../specs/004-deliver-story/quickstart.md) covered a one-line README change. The new comment flow, CI retry and repair lack live evidence. | Exercise those paths separately before claiming unattended recovery. Keep the two-cycle limit. |
| Interruption | After an uncertain external write, [saved cycles](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/delivery.go) support inspection but cannot resume. | Reconcile actual branch, PR, head and check state before any new write. Preserve stop-on-conflict. |
| PR feedback | [Delivery](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/github.go) ends at readiness. Human review comments do not reach the worker. | Next milestone candidate: assess a specific comment against the story, repair if justified, reverify and update the same PR within an explicit budget. |
| Learning and reach | [Reports](https://github.com/Sagoito/smith/blob/cd1d789/internal/run/report.go) are per-run. No cross-run evaluation loop. One trusted origin and workflow. | Track interventions, false readiness, time and repeat failures. Convert repeated gaps to reviewed probes. Expand repository support after a second target demonstrates a need. |

## Order and decision boundaries

1. **M5** closes the acceptance and regression loop. Test at least one unseen
   variation per capability. Two hard-coded story recognizers would leave
   the same failure on the next story.
2. **Next** close the handoff loop. Reconcile interrupted operations and
   handle review feedback before adding unattended triggers. The
   [Symphony orchestration spec](https://github.com/openai/symphony/blob/main/SPEC.md)
   separates reconciliation from retry scheduling. Smith can adopt that
   distinction without running a service.
3. **Then** automate intake and use measured failure patterns to expand
   capabilities. A queue would currently deliver blocked work faster.

Human decisions remain appropriate for material product ambiguity, permission
changes, unproven changes to mandatory checks and the final merge. Unknown
evidence is an engineering gap to track. Do not count it as a product question.
Report unattended success separately from assisted success and safe stops.
