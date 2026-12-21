# Implementation Plan: Verify a story

## Summary

After a successful read-only assessment, retain one detached Git worktree
per run. Run checks inside the Codex command sandbox. Require a second
read-only invocation to compare candidate behavior with the resolved story.

## Technical Context

Go standard library, Git, Make, Codex CLI with the `:workspace` profile.
Trusted Smith repositories on macOS and Linux. Each CLI process runs one story.
Use the same verification target locally and in CI. Keep reports private.

## Constitution Check

Before and after design, the orchestrator owns the budget and required checks.
Missing proof, proposed policy changes and reviewer concerns require a person.
A failed command cannot be approved by a model. No publication or new service.

## Project Structure

- `internal/run` owns the workspace, trusted inputs, checks and review gate.
- `internal/process` launches sandboxed commands. `internal/codex` validates review results.
- CLI fixtures exercise the complete run. The [quickstart](quickstart.md) covers real isolation.

See [decisions](research.md), [data](data-model.md) and [CLI](contracts/cli.md).

## M3.1 instruction separation

Embed the Markdown role and skill files at build time. Select the procedures
explicitly, keep dynamic inputs separate from the instruction version and
retain the current response schemas. See the [architecture decision](../../docs/architecture.md#m31-role-instructions-and-skills).
