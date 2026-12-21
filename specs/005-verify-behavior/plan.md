# M5 implementation plan · Proposed

## Summary

Keep one Go CLI, existing models, one repository and the same human merge
decision. The first release should deliver two previously blocked code stories
without special input syntax. A passing model verdict cannot substitute for
missing evidence. [Decisions](research.md) · [Run data](data-model.md) ·
[Contracts](contracts/verification.md) · [Rehearsal](quickstart.md).

## Technical context and sequence

1. **Establish coverage before writing.** Extend the assessment response in
   `internal/codex/schemas` and guidance in `agents/assessor`. Assign stable
   criterion IDs before the call. Supply the available checks and their limits.
   Go validates references and records gaps. For a material ambiguity pause as
   today. For an unsupported check explain the gap early. Preserve useful local
   implementation and manual inspection, blocking publication. Rebuild the
   plan after clarification and freeze it for every correction.
2. **Measure change and preservation.** Start in `internal/run` with trusted
   tables for command output, tool availability and story parsing. Run the same
   fixtures on base and proposed revisions using `internal/process`. Doctor
   uses a built binary and a controlled tool search path. The parser needs a
   small runner-owned Go test against its package because normal story intake
   can start another agent. Never launch Smith recursively for a parser probe.
   Use isolated source views materialized from Git objects, a fresh sandbox
   per run and the existing trusted verification tools. Compare the observed
   failure with the intended defect. Collect sanitized per-criterion results.
3. **Separate new tests from existing obligations.** Factor tree construction
   out of `publish.go`. Use the same immutable tree for verification and delivery.
   In one view apply only production changes to the base, retaining the original
   tests. Run original tests and independent probes there. In a separate view
   run the complete candidate gate, including new tests. Require the selected
   regressions to run and pass. Replay a claimed regression against the base
   when compatible and distinguish assertion failures from compilation errors.
   Recheck tree identity after execution and before publishing.
4. **Classify test edits conservatively.** Keep policy paths protected.
   First admit standalone regression files and new top-level test functions.
   Use the Go standard library to inspect additions. Require existing imports,
   declarations and directives to remain unchanged. Before editing,
   direct the engineer to put new cases in their own test function or file
   instead of rewriting existing tables. The observed Markdown table edit
   would still stop under this rule. New files may use approved imports.
   Reject build directives, initialization,
   TestMain, skips, deletions and edits whose effect is unclear. Prefer a new
   test file when additional imports are needed. Compare original named test
   outcomes for disappearance or new skips. Structural checks alone cannot
   prove preservation. Route uncertain cases to a person, retaining evidence.
5. **Close the internal feedback loop.** In `review.go` require a fresh read-only
   check of the criterion mapping, preserved behavior and regression quality.
   Permit one actionable rejection to return to `implement.go` with a specific
   observed defect. The same assignment, three corrections, two CI cycles
   and thirty active minutes cover the whole task. Every edit invalidates all
   candidate evidence. Missing authority or unresolved meaning stops the loop.
6. **Handoff.** Use M4 delivery unchanged in authority. Summarize the observed
   difference, preserved cases, revision and CI evidence in a PR comment.
   Keep the private report local. Exercise the [control set](quickstart.md)
   before permitting live delivery. Keep implementation and rehearsal commits
   independently reviewable.

## Project structure and dependencies

Role instructions and reusable procedures remain in `agents/` and `skills/`.
Go owns the registry, baseline, sandbox calls, evidence, budget and final gate.
Use existing Go, Git, Codex CLI, GitHub CLI and Spec Kit. No new service,
provider, queue or externally supplied executable plan. Deliver steps 1–3
in observation mode with current stops intact before enabling steps 4–6.

## Constitution check

Before design, the current gate blocks good edits and the proof vocabulary is
narrow. After design, the original intent and confirmed decisions remain fixed,
mandatory checks stay independent, agent authority cannot expand during a run,
and any missing proof blocks readiness. Human review still covers the final PR.
New guidance needs positive and negative regression cases. Validate each slice
with `make test` and `make verify`. Treat the two stories as feasibility evidence
only. A materially different repository requires its own trust decision.
