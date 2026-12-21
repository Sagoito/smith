# M5 · Deliver a code change with independent evidence

**Status** Proposed after the [M4 gap analysis](../../docs/evaluations/m5/README.md).
The operator supplies one story with acceptance criteria and permission to deliver.
For supported changes Smith owns the work until a human can review the PR.

## User scenarios and testing

### US1 · Verify an outcome without rewriting the story (P1)

Given the original [Doctor story](../../docs/evaluations/m1/stories/doctor.md),
Smith checks missing tools, useful guidance, continued reporting, resolved paths
and exit status. It demonstrates the missing guidance before the change and
correct behavior afterwards. If a patch prints the right words but silently
stops after the first missing tool, it must never reach review as ready.

### US2 · Add regression coverage without a manual checkpoint (P1)

Given the original [Markdown story](../../docs/evaluations/m1/stories/markdown.md),
Smith applies either marker to each item, including all-asterisk lists, unless
a contrary requirement needs clarification. It demonstrates both mixed orders,
preserves existing valid inputs, rejects
invalid inputs and checks the requested documentation. Adding a focused test
can proceed through delivery. Removing, skipping or relaxing an existing
check requires explicit human review before publication.

### US3 · Correct a demonstrated defect or explain the stop (P1)

If a supported observation fails because of the change, Smith can correct it,
repeat verification and obtain a fresh review under the original limits.
If the request cannot be measured or the evidence conflicts, Smith retains the
candidate and names the exact criterion, missing observation and next decision.
A person need not approve routine intermediate steps.

## Edge cases

- A passing suite, an author's explanation or a reviewer vote alone cannot
  establish a missing outcome. A failed build cannot demonstrate the original bug.
- If the requested improvement is already present, report that fact without
  inventing work. Preserve requirements that already passed.
- A declaration of success from an ignored file or a different revision is invalid.
- A second unsupported requirement in an otherwise supported criterion blocks readiness.
  An ambiguous product choice still needs clarification.

## Requirements

- FR1. Preserve the submitted prose and confirmed decisions. Before editing,
  associate every criterion with independently observable expectations or identify a gap.
  No extra file, command or special phrasing is required from the operator.
- FR2. Identify expected changes and preserved behavior separately. Record the
  original and proposed observations against their exact revisions.
- FR3. Keep the original checks effective. Allow demonstrably additive regression
  coverage. Require human review on weakened, removed or unclassifiable checks,
  changes to verification authority, or missing proof.
- FR4. Verify the proposed revision independently of the implementer's new tests,
  run its full checks and require independent review of scope and proof.
- FR5. Invalidate evidence after edits. Retain the existing correction, time,
  publication and privacy limits. Preserve local-only runs and human merge authority.
- FR6. For authorized delivery provide one PR with reproducible evidence for each
  criterion and successful required checks. Record human interventions and stops.

## Key entities

A story has one or more criteria. Each maps to observations of change or
preservation. An attempt records evidence, the test changes and the review
decision for one revision. A handoff identifies any unresolved decision.

## Success criteria

1. On the fixed rehearsal base both unmodified stories reach a reviewable PR
   in separate authorized runs with no intervention after submission.
2. Every criterion has reproducible evidence. A reviewer can identify what
   changed and what stayed compatible without seeing private model transcripts.
3. No deliberately incorrect or weakened candidate in the [control set](quickstart.md)
   becomes ready. Every blocked run identifies the reason.
4. Each run respects three corrections, two CI cycles and thirty active minutes.
   Report first-attempt results separately from eventual success.

## Assumptions and limits

One trusted repository and the current delivery target. The two stories are
acceptance examples for reusable checks. Novel behaviors outside the available
checks may still need a human. Automatic merge, unattended post-PR edits,
multi-repository delivery and recovery of uncertain writes are separate decisions.
