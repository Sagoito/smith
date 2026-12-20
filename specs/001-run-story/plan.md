# Implementation Plan: Run one engineering story

**Branch** `codex/001-run-story` · **Date** 2026-12-20 · [Feature 001](spec.md)

## Summary

An engineer runs `smith run story.md` in a clean, disposable Smith checkout.
Smith asks a focused question, declines with a smaller proposal, or makes one
local change and returns evidence. In the first demonstration the operator can
see the actual help output and exit status for both flags. The operator owns
the decision to keep the diff.

## Technical Context

| Area | M1 decision |
| --- | --- |
| Platform | Go 1.27.5 CLI on macOS and Linux. Preserve doctor and help. |
| Ownership | Go controls the run and calls Codex directly. Spec Kit maintains the constitution, specs, plans and tasks during development. |
| Runtime | Go standard library, Git, Codex CLI, project verification tools. No nested Smith process, Spec Kit runner or database. |
| Models | GPT-6 Luna assesses scope. GPT-6.2 Sol implements and corrects. No model selects another model. |
| Verification | Tests with a scripted Codex substitute, temporary repositories and a trusted acceptance fixture. One opt-in live rehearsal. |
| Bounds | One assessment and one implementation on the normal path. Up to three corrections within one 30-minute deadline. |
| Scope | One trusted disposable checkout and one writer. No interactive resume, managed worktrees, independent reviewer, publishing or CI dispatch. |

## Constitution Check

| Principle | Design check |
| --- | --- |
| I. Requirements integrity | Read-only triage separates a missing choice from an unbounded outcome. Stop before edits in both cases. |
| II. Verifiable delivery | Require actual observations for each criterion. A proposed change to verification cannot certify itself. |
| III. Controlled autonomy | Freeze settings, acceptance checks and verification inputs before editing. The host enforces the deadline. |
| IV. Maintainable simplicity | One Go coordinator, two direct model assignments and no automatic fallback. |
| V. Continuous knowledge | Track reviewed decisions, fixtures and feature artifacts. Keep run data local. |

The design satisfies the five principles on paper. The negative cases in the
[validation guide](quickstart.md) must pass before claiming implementation compliance.

## Execution design

1. **Prepare.** Normalize the [Markdown story](contracts/cli.md) into one internal story. Validate before inference. Record the clean baseline, model assignments, applicable acceptance checks and immutable verification inputs. Start one local report.
2. **Assess.** Call Codex read-only. Verify that project files remain unchanged. A missing decision ends with a question. An unbounded request ends with a reason and a smaller proposal. Neither starts implementation.
3. **Implement.** Give the writable worker the original criteria and relevant project guidance. Allow improvements to tooling, tests and checks when the story calls for them. Record why a verification change is needed and what protection it changes. Keep publication credentials out of worker commands.
4. **Verify.** Run the original required checks and collect criterion-specific observations using the [worker contract](contracts/worker.md). Reviewed host assertions exercise both flags. Changed checks or subjective criteria require human review. Keep offline integration tests in minimal repositories with a nonrecursive Makefile. A worker can propose evidence but cannot define the success rule during the run.
5. **Decide.** Repeat fixable failures with bounded diagnostics and the same model. Return needs_review for missing acceptance checks or changes needing human judgment. Stop on infrastructure errors or exhausted limits. Preserve edits and identify any unverified criteria. Return success only for a verified final revision.

## Project Structure

### Documentation

[Research](research.md) · [Data model](data-model.md) · [CLI](contracts/cli.md) · [Worker](contracts/worker.md) · [Validation](quickstart.md)

### Source code at repository root

```text
main.go, main_test.go      CLI dispatch and existing commands
internal/run/              story, decisions, deadline, report and verification
internal/codex/            direct execution, structured results and usage
testdata/                  pilot stories and expected behaviors
```

Keep tests beside their packages. Use fixtures to express project-specific
behavior. Keep help text and Go-specific checks out of the workflow coordinator.
Update README when the command exists.

## Acceptance and delivery order

| Slice | Test before moving on | Coverage |
| --- | --- | --- |
| Intake | Invalid input makes zero calls. A question and a decline each leave a clean checkout. | FR-001–002, SC-002–003 |
| Local result | Observe both help flags. Reject unrelated passing tests, stale evidence and weakened checks. | FR-003, FR-006, SC-001 |
| Failure and reporting | Test retry, exhaustion, interruption, unavailable models and unknown costs. Exercise one live story separately. | FR-004–005, FR-007, SC-003–005 |
