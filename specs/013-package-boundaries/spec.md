# Issue 1 — Separate Smith workflow responsibilities

As a maintainer I can change execution drivers without changing the decisions
that authorize retries, review and delivery. As an operator I can resume
existing reports and retain the candidate after failure or cancellation.

- AC1. Separate session persistence, sandbox operations, runtime calls and
  orchestration. Keep authenticated delivery outside the sandbox.
- AC2. Ordinary Go tests reject forbidden dependencies with repair instructions.
- AC3. Run, resume, timeout and delivery pass offline with fake Codex and gh.
  Preserve report JSON, gates, diagnostics, active budgets and exit codes.
