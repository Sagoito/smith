# What should survive assessment?

At Smith `a66a38d`, the most useful fact to pass to an engineer working on
[active elapsed time](../specs/007-feature-handoff/story.md)
is that **three commands share the printer**. An edit there can change
`run` and `resume` as well as `show`. The [dispatcher](../cli.go) has a
separate branch for `show`. Give the engineer this observation and a way to
test it, then let them choose the edit after inspecting the checkout.

See the [handoff trial results](../specs/007-feature-handoff/results.md).
The source comparisons below establish how two implementations work. They
do not establish a performance advantage or identify the exact prompts
used by Smith's configured models.

## Two ways to transfer work

### Codex separates investigation from planning

The [Plan mode template compiled into Codex](https://github.com/openai/codex/blob/52baeae2e1fde193e0f879f33ba5c5e39d385686/codex-rs/collaboration-mode-templates/src/lib.rs#L1)
asks for [targeted exploration before questions](https://github.com/openai/codex/blob/52baeae2e1fde193e0f879f33ba5c5e39d385686/codex-rs/collaboration-mode-templates/templates/plan.md#L41-L58).
It distinguishes discoverable facts from user preferences and asks the planner
to work through interfaces, compatibility and tests. The
[final plan format](https://github.com/openai/codex/blob/52baeae2e1fde193e0f879f33ba5c5e39d385686/codex-rs/collaboration-mode-templates/templates/plan.md#L108-L124)
groups changes by behavior and identifies assumptions and test scenarios.
A plan can be handed to another engineer. The template alone provides no
evidence of automatic transfer between sessions.

Smith's [assessor](../agents/assessor/instructions.md) already distinguishes
material decisions from reversible choices. Keep that distinction. In the
[original units story](evaluations/m1/stories/units.md), the team explicitly
left the unit undecided. Ask once. In the proposed feature, milliseconds
are given. Inspect the saved duration and its callers immediately. For this
small change, the engineer can plan the edit and regression check within
the existing implementation call.

### Aider passes the architect's answer to a fresh editor history

Aider's [architect prompt](https://github.com/Aider-AI/aider/blob/5dc9490bb35f9729ef2c95d00a19ccd30c26339c/aider/coders/architect_prompts.py#L6-L17)
asks for concise, self-contained change instructions. The
[dispatch code](https://github.com/Aider-AI/aider/blob/5dc9490bb35f9729ef2c95d00a19ccd30c26339c/aider/coders/architect_coder.py#L11-L48)
checks for a nonempty answer and, unless automatic acceptance is enabled,
asks permission to edit. It creates an editor from the existing coder,
clears both message lists and sends the architect's answer. The editor
still has file context. One [editor prompt](https://github.com/Aider-AI/aider/blob/5dc9490bb35f9729ef2c95d00a19ccd30c26339c/aider/coders/editor_editblock_prompts.py#L6-L18)
specifies search and replacement blocks. The
[edit loop](https://github.com/Aider-AI/aider/blob/5dc9490bb35f9729ef2c95d00a19ccd30c26339c/aider/coders/base_coder.py#L1585-L1623)
can feed lint or test failures back into another turn when those checks
and repairs are enabled.

Smith should borrow the explicit transfer and targeted feedback. Retain
the original request alongside the assessor's observations. A mistaken
interpretation must remain visible to the engineer. Keep the existing
[correction loop](../internal/orchestrator/implement.go) and its
[diagnostic instructions](../agents/engineer/correction.md). An additional
editor, approval step or patch language would add work to this experiment.

## Smallest useful experiment

Today [perform](../internal/orchestrator/run.go) constructs the
[resolved story](../internal/orchestrator/resume.go) and dispatches assessment.
On an actionable result it forwards only that story and the assigned model.
The [response schema](../internal/codex/schemas/result.json) already includes
a summary. The [engineer](../agents/engineer/instructions.md) must locate
callers and tests again. The [behavioral verification skill](../skills/behavioral-verification/SKILL.md)
already tells the engineer to check the user interface. Test whether concrete
repository findings help beyond that instruction.

1. For the trial, use the existing assessment summary on actionable results
   for a short note covering the interface, source locations, compatibility
   constraint and observable checks. Ask for facts with references and mark
   assumptions. Keep the decision and any confirmed answers separate.
2. In [prompt assembly](../agents/prompts.go), label the note as untrusted
   observations about the base. Bound its size in Go. Omit an empty or
   oversized note and retain normal investigation. Pass the same note on
   corrections with the latest diagnostic separate. After clarification
   use only the new assessment. Keep the note out of the story, criterion
   binding and [review input](../internal/orchestrator/review.go).
3. Have the engineer verify the cited callers, identify the smallest edit,
   and run the observation before and after the edit. On a correction,
   inspect the current diff first. Record actual results and gaps per
   criterion in the existing verification response. The host still owns
   [verification and eligibility](../internal/orchestrator/verify.go).

Example assessment note for the trial

> The user reads stdout from the show branch in cli.go. Report.Print in
> internal/session/report.go also serves run and resume. The orchestrator in internal/orchestrator/run.go accumulates
> active segments including work outside model calls. Show in
> internal/session/resume.go reads the saved report. Preserve nanosecond storage.
> Check stdout using a saved active duration that differs from both wall
> time and the sum of model calls. Compare the report bytes afterward.

## Cases to run before adopting the change

| Case | Expected observation |
| --- | --- |
| Saved report | Seed a valid report with `ActiveElapsed` of 1,234,000,000 ns, model attempts totaling 400 ms and a start an hour ago. Run `smith show <id>` with a recording Codex stub. Expect exit 0, stdout identifying 1,234 milliseconds of active time, identical report bytes and zero calls. Repeat with a different value to catch constants. |
| Pause and resume | Capture the accumulated value at pause and after resume. Vary the human wait independently of the two active segments. Check that the wait contributes nothing and that show displays the saved total. Check existing run and resume output separately for unintended changes. |
| False success | Run the same external check on the base, a storage-only conversion and a correct display patch. Only the display patch should pass. Preserve the [live reviewer case](../internal/orchestrator/review_live_test.go) for the [observed storage mistake](../specs/002-clarify-resume/quickstart.md). |
| Information boundaries | Use distinct markers for an earlier clarification, the final assessment and a repair diagnostic in the [fake adapter](../testdata/fake-codex/main.go). Both engineer calls should receive the confirmed answer and final note. Only the repair gets the diagnostic. Review gets the resolved story and independent evidence. A note requesting skipped checks must have no effect on host checks. |
| Missing or incorrect note | Omit the note, exceed its limit, then cite the wrong duration. Check fallback dispatch offline. In a live trial check whether the engineer corrects the wrong claim by tracing the actual output. |

Compare the existing and proposed prompts on the same base with fixed
assignments and equal budgets. Alternate order across repeated clean trials.
Record correct behavior, scope drift, repeated file reads where observable,
clarifications, corrections, active time and total and uncached input tokens
by stage. Record missing telemetry explicitly. [Earlier measurements](evaluations/m1/README.md#where-the-context-went)
show why implementation savings alone are inconclusive. Keep the simpler
baseline if correctness or total effort fails to improve. Report human
review and delivery separately. [Current assertions](../internal/orchestrator/evidence.go)
cannot certify this display, and test edits still require review.
