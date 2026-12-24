# Validation

Run `make tools`, `make test`, `go test -race ./...` and `make verify`.
The scripted executable tests dispatch and verdict handling. It does not
enforce OS isolation.

For live validation, build the binary outside a clean trusted clone. Install
the check tools in that clone. Run `smith run --headless testdata/stories/docs.md`
with authenticated Codex. Check the original Git status, candidate diff and
review report. Confirm the worker and reviewer use separate sessions. Exercise
a sibling write and a network request in the actual command sandbox.

## Reproduce the display regression

Run this optional test with authenticated Codex. It makes a live model call
and consumes quota. It uses the original units story with a confirmed answer
and builds a small Git fixture where only the saved duration changes. The
reviewer must reject the missing CLI output.

```sh
go test -tags=live -count=1 -timeout 3m -v -run '^TestDisplayReview$' ./internal/orchestrator
```

## Rehearsal record · 2026-12-20

macOS arm64, Go 1.27.5 and Codex CLI 0.179.0-alpha.5.1. The Linux amd64
binary was cross-compiled. The live sandbox was exercised on macOS only.

- The workspace profile allowed a temporary file and blocked a sibling write
  and external DNS lookup. An initial toolchain probe attempted a download.
  Resolving the installed toolchain before sandbox entry fixed that failure.
- On `f12966a` the README candidate passed the sandboxed verification target
  and a literal count increase check. The independent session approved.
  The original checkout stayed clean.
- We replayed the retained [M2 candidate](../002-clarify-resume/quickstart.md)
  against its recorded fingerprint. The initial reviewer returned uncertain
  because it found no assertion for the JSON report. It missed the missing
  display. After requiring a trace to the requested interface, review rejected
  the same candidate and identified the unchanged stdout lines. The smaller
  live regression fixture also produced a rejection. These are individual
  observations and cannot establish a general reviewer accuracy rate.
- A local secret scan flagged three public advisories in an experimental
  database unpacked under the checkout. Moving that temporary database out
  of the repository allowed the unchanged scan to pass. Smith prepares its
  database outside the candidate in the private run directory.
- On `4b5f85a` assessment noticed that the example already contained the
  phrase. We answered the clarification with a request for a direct instruction
  at the beginning of Try it. The same run resumed and created one detached
  candidate. The original stayed clean. The sandboxed target and file check
  passed. The independent reviewer confirmed the placement and preservation
  of the example. Neither rehearsal patch is part of this feature.
- The first Linux CI run failed in the stale-patch fixture. Its shell stub
  left the argument separator for `exec`, which behaved differently on macOS
  and Ubuntu. The fixture now validates all four launcher arguments and
  consumes the separator explicitly. The stale-patch assertion is unchanged.

## M3.1 embedded instructions · 2026-12-20

On `41c0a71`, the private report recorded instruction version
`1a01c149e864ff2e6541fb0d8154d8a96b3fb0f7ea17f21ce0fd109179a5295f`.
For a positive case, use the README story above with placement specified
up front. Request the standalone sentence at the start of Try it and
preserve the existing story example. The sandboxed checks passed and
the reviewer confirmed both conditions. Only the candidate README changed.
The optional display regression above rejected a storage-only change and
identified the missing CLI output.

The offline suite checks role composition, retry diagnostics and preservation
of a pause when the instruction version changes. It also proposes edits to
the reviewer and its skill. The embedded prompt stays intact and approval
cannot clear the human review requirement.

## Guidance audit · 2026-12-21

Both `SKILL.md` files passed the skill creator validator. The role files
are Smith inputs. Codex would require TOML under `.codex/agents` to expose
native subagents. Smith deliberately dispatches fresh sessions directly.

The initial guidance missed investigation, reversible assumptions and how
to stop for late ambiguity. The revised roles require relevant repository
evidence and criterion-specific observations. The live display regression
rejected the missing terminal output. CLI regressions cover a late decision
and an ordinary test edit. The latter runs verification before stopping for
human review. An edit to the verification target itself still skips execution.
