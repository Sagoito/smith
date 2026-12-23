# Feature specification — Show test execution evidence

## User Scenarios & Testing

### US1 — Preserve original tests (P1)

When a feature adds tests, the reviewer can compare the original named
tests and subtests on the base and on the production edits alone.
A missing test, failure or new skip must remain visible.

### US2 — Replay the additions (P1)

A reviewer can tell which new tests ran, whether each failed on the
base and whether each passed on the candidate. A named failure alone
does not establish the reason for the failure.

### Edge Cases

Cover absent tests, skipped children, compile failures, setup failures,
malformed or incomplete events, stale inputs and unsupported source trees.

## Requirements

- FR1. Use isolated source views of the base and the exact fingerprinted
  changes. Keep the worktree and index unchanged.
- FR2. Compare package-qualified named outcomes for the original suite.
- FR3. Run additions independently of original tests on both revisions.
  Report only observed outcomes. Keep bounded diagnostics private.
- FR4. Preserve make verify, independent review, runtime limits, existing
  policy and the human test blocker. Never retry inconclusive observations.

## Success Criteria

Both pilot patches retain all original named results and demonstrate
named failures on base and passes on candidate. Negative controls cannot
produce the same positive summary. No test edit is auto-approved.

## Assumptions

Start with ordinary files in a Go module and additions in one package
per patch. Other edits retain manual review with an explanation.
