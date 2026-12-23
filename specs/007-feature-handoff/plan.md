# Implementation Plan — Carry investigation into implementation

Branch `codex/007-feature-handoff` · [Spec](spec.md)

## Summary

Compare a pinned runner with one that passes a short assessment note to the
engineer. Use the same clean target revision and [display story](story.md).
Preserve the independent reviewer, CLI and evidence rules. First establish
whether implementation improves, then use the same story to investigate
verification and delivery.

## Technical Context

Go 1.27.5, standard library, Git worktrees and Codex CLI on Linux and macOS.
Use the existing response summary for an actionable assessment. Keep the note
in memory only. Use Python 3 for optional post-run measurement outside the
worker. No new runtime service. No additional inference call. Measure total
effort across stages, including fallback and failed attempts.

## Constitution Check

Before design, the request and confirmed decisions remain authoritative.
Existing models, deadlines and correction limits apply. After design, the
note never changes criteria, reviewer input or authority. Corrections use
the same assignment. Guidance changes require regression cases. Private
reports stay local. Optional summaries exclude private text. Human merge
ownership and all mandatory gates remain intact.

## Project Structure

- [Research](research.md), [data model](data-model.md), [contract](contracts/handoff.md)
  and [validation](quickstart.md) define the experiment.
- `agents/` owns instructions and prompt assembly. `internal/run/` selects
  the accepted assessment and forwards it. `internal/codex/` keeps its schema.
- `testdata/fake-codex/`, `run_test.go`, `resume_test.go` and `agents/prompts_test.go`
  exercise boundaries. `scripts/run_metrics.py` is optional and separate.

## Complexity Tracking

No constitutional exception. Revert the experiment if the handoff causes
incorrect scope or extra cost without a compensating improvement.
