# Deliver a verified story for human review

## User scenarios and acceptance

### US1 · Publish a draft (P1)

An engineer opts into delivery when submitting a story. Given approval and passing
local evidence, Smith opens one draft against the original main revision.
A clarification preserves this choice. Without consent or with a blocked verdict,
the candidate stays local. A changed target or changed candidate stops publication.
Every file criterion must hold on the proposed revision, including in multi-file stories.

### US2 · Decide readiness (P1)

A reviewer receives a link with the checked revision, evidence per criterion,
independent decision and required check result. Only a successful current cycle
allows readiness. Missing checks, stale results and ambiguous responses leave
the change for manual inspection. Preserve any description edits and confirm
the evidence comment before requesting review. The reviewer owns merge.

### US3 · Handle a failed cycle (P2)

Given a transient network failure, Smith may repeat the same checks once.
Given a diagnostic on a changed file, Smith may repair, reverify and update
the same draft once. Unknown or repeated failures stop with a reason.
An unrelated diagnostic blocks both retry paths even alongside a known error.

## Requirements

- FR1. Preserve the source checkout and publish only reviewed content to a new run branch.
- FR2. Keep private prompts, credentials, raw diagnostics and local paths out of the draft.
- FR3. Record the revision and reserve each cycle before triggering work. Count parallel jobs together.
- FR4. Require the current draft, original target, matching revision and successful mandatory checks before handoff.
- FR5. Share the thirty active minutes and three corrections across the story. Retain the candidate and failure evidence.
- FR6. Stop on interruption, missing authority or uncertain publication. Never replay a delivery on clarification resume.

## Edge cases and scope

Assume one trusted private Smith repository with checks on draft creation.
A competing branch update, external rerun or missing draft trigger requires human
inspection. Recovery from interrupted writes, review comments, other repositories
and merging are outside this milestone.

## Success criteria

1. Zero remote writes in default and blocked scenarios.
2. One draft for a successful initial or repaired story, with every criterion accounted for.
3. At most two cycles per story and zero automatic merges in all scenarios.
4. Every unsuccessful delivery retains a readable reason and the last known revision when available.
