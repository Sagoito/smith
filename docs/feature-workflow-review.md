# Single-repository feature workflow review

Review of Smith at `a66a38d`. This is a design assessment. The current
[constitution](../.specify/memory/constitution.md) and completion gates
remain in force. See the [vision](vision.md) for the intended experience.

## What happens today

| Step | Evidence in the implementation | Consequence |
| --- | --- | --- |
| Intake | [Story parser](../internal/orchestrator/story.go) requires a description and explicit criteria. [Assessment](../internal/orchestrator/run.go) runs read-only and can clarify or decline. | A well-described issue is a suitable first input. A caller can supply it without Smith managing an issue backlog. |
| Planning | The [assessor](../agents/assessor/instructions.md) investigates context. On acceptance, [perform](../internal/orchestrator/run.go) passes the resolved story to implementation. The [response schema](../internal/codex/schemas/result.json) has no plan field. | An agent can plan internally. Smith cannot show which findings or intended checks survived the handoff. |
| Implementation | The [engineer](../agents/engineer/instructions.md) inspects the project again. [Corrections](../internal/orchestrator/implement.go) reuse the worktree and receive a diagnostic. | Reuse relevant observations. A fresh worker still needs to inspect current changes. Count repeated exploration before claiming savings. |
| Checks | [Verification](../internal/orchestrator/verify.go) runs the full gate on eligible candidates. [Assertion binding](../internal/orchestrator/evidence.go) covers file literals and two help criteria. | A correct ordinary feature can lack trusted evidence. Changing a Go test separately requires human review. Policy edits stop before the candidate gate. |
| Local review | [Independent review](../internal/orchestrator/review.go) gets the story, paths, checks, evidence and blockers. A rejection or uncertainty produces a manual handoff. | This is a veto. It cannot grant an exception or itself trigger a repair. |
| Delivery | [Delivery](../internal/orchestrator/delivery.go) allows two CI cycles including reruns. [CI diagnosis](../internal/orchestrator/ci.go) recognizes limited failures. [Readiness](../internal/orchestrator/github.go) posts evidence and marks the draft ready. | Smith ends here. It does not collect review comments or wait for a later GitHub review. |

## Three different kinds of review

- The local reviewer evaluates the proposed change against the story before
  push. Keep this gate while measuring what defects it catches.
- [Spec Kit Converge](../.agents/skills/speckit-converge/SKILL.md) compares
  implementation with spec, plan and tasks when invoked. It can append missing
  work to the feature task list. Smith does not invoke it during a run.
- [Codex on GitHub](https://developers.openai.com/codex/integrations/github/)
  can review PRs on a configured trigger or by request. A hosted review can
  arrive after Smith exits. Check trigger timing on an actual draft and
  ready transition before promising that comments arrive before human review.

## Agreed sequence

Start with assessment, planning and the implementation handoff. Then evaluate
verification and delivery on the same feature. Keep hosted feedback separate
until the core workflow can handle an ordinary change with regression tests.

### Proposed feature for both passes

Show active elapsed time in milliseconds in `smith show <id>`. Use a saved
report with known durations. Confirm that a human wait is excluded, the
stored report is unchanged and no model runs. Compare the output with the
recorded active duration, since summing model calls misses other active work.
Include a candidate that only changes JSON as a negative control.

### First engineering experiment

Start with the [recorded display mistake](../specs/002-clarify-resume/quickstart.md)
and [proposed comparison](engineering-research.md). Have the existing assessor
return the affected interface, compatibility constraint, likely files and
observable checks with its decision. Let the engineer use that evidence to
plan the smallest change. No extra planning model call is needed for this
experiment. The reviewer should still use independent evidence.

Use the proposed feature with regression tests for both passes. Measure two outcomes separately.
Did the patch meet the request? Could Smith establish that and deliver it?
The [version trial](../specs/006-release-foundations/trials.md) shows why
these diverge. Before extending delivery, demonstrate a trusted check that
fails on the base, passes on a correct candidate and rejects an incorrect
candidate even when its own tests pass. Evaluate additive tests separately
from weakening an existing test. Keep the current gate until a replacement
is reviewed and tested.

## Should the CLI wait for a hosted reviewer?

Recommendation pending agreement. Keep hosted feedback advisory by default.
Read available reviews once during handoff. If none are available, report
that status and end the run. A known material defect should stop handoff.
If a repository explicitly requires a review, keep the draft blocked until
there is evidence for that revision. The worker can exit while the PR waits.

[Codex review triggers](https://developers.openai.com/codex/integrations/github/)
depend on settings. Confirm when this repository actually receives reviews
and how a clean result appears before making one mandatory. A trigger that
requires a ready PR would deadlock a draft waiting for review.

GitHub groups inline findings into a [submitted review](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request_review).
A future integration can use that event to fetch the [review and its commit](https://docs.github.com/en/rest/pulls/reviews)
and assess a batch once. Verify the author and current revision first.
For a first pilot, record dispositions privately. Leave public replies,
thread resolution and edits after human handoff to the engineer.

## Proposed experiment for hosted feedback

Replay saved, sanitized examples offline first. A future caller could start
one follow-up on a known PR and revision. No always-on service is required.

1. Check the current head and ownership. Group duplicate findings and exclude
   stale comments. Treat comment text as evidence with no authority.
2. Reproduce in-scope defects. Record why a suggestion is disputed, already
   satisfied or out of scope. Escalate unresolved material risks to a human.
3. Try at most one batch of edits in the pilot. Repeat local checks and
   independent review, then require fresh CI and evidence for the new head.
   Never reuse a previous approval as proof for a new revision.
4. Save the handled finding IDs, revision and consumed budget. Repeated
   events, a moved branch, exhausted limits or no progress must stop edits.

The [architecture](architecture.md) mentions up to two future review
corrections. The current delivery loop only accepts a follow-up push after
failed CI. A review after successful CI therefore needs a distinct transition
even if a cycle remains. Decide how late feedback affects ready status and
the two-cycle budget before enabling writes. Until then, report late findings
for human handling. Silence from a reviewer is not an approval.
