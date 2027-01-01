# Decisions

The CLI already handles explicit answers, EOF, terminal input and stale
numbers. Reuse its session lock and journal. An implementation answer
continues the saved plan and partial worktree. Reassessing a dirty tree
would violate the read-only assessment contract.

Preparation discards its temporary files on exit. Compare stable identities
of the prepared verification inputs across processes. Check the existing
candidate before consuming an answer. Missing or divergent local state
requires inspection.

A question spends the call that asked it. Charge the next dispatch once.
Reuse the existing correction and CI limits, including after a failed CI
cycle. Only a completed candidate can enter verification.
