# Feature specification — Identify new regression tests

## User Scenarios & Testing

### US1 — Explain a test addition (P1)

When a feature adds a top-level test to an existing file or introduces
a new test file, the reviewing engineer can see which tests were added
and whether prior source was preserved. Replay both 009 cases.

### US2 — Keep ambiguous edits visible (P1)

A patch that also drops an assertion, changes setup or skips a test
must remain an ordinary test edit. Check mixed patches as a unit.

### Edge Cases

Treat deletions, unreadable files, build directives, renamed tests,
duplicate names, and changes to existing imports conservatively.

## Requirements

- FR1. Compare every changed test against the original revision.
- FR2. Identify only new standalone tests. Preserve every existing source
  byte outside the insertion, including comments and whitespace.
- FR3. Expose a private description to the reviewer and operator. Do not
  claim the new tests executed, proved behavior or are safe.
- FR4. Preserve all policy, evidence, budget and human review requirements.

## Success Criteria

Identify both observed additions, with zero positive classifications on
the negative controls. Approval alone never clears a test change.

## Assumptions

This milestone concerns structural evidence. Separate execution evidence
is required before considering any change to the review policy.
