# Feature Specification — Independent behavior checks

## User Scenarios & Testing

### US1 — Exercise the requested behavior (P1)

An engineer submits an ordinary story. Where a matching reviewed check
exists, Smith shows the behavior on the untouched base and after the edit.
Check saved duration output and missing-tool diagnostics in separate trials.

### US2 — Repair a demonstrated failure (P1)

When a proposed patch misses the outcome or changes a neighboring operation,
the engineer gets a concrete diagnostic and the same workspace. After a fix,
repeat the check and full verification. A setup error must stop automation.

### Edge Cases

Cover no match, invalid selection, baseline already passing, missing runtime,
invalid check, modified check, stale output and a model that approves a bad patch.

## Requirements

- FR1. Offer only checks present in the committed base. A task or model may
  select a listed identifier, never supply executable code or a command.
- FR2. Execute against isolated base and candidate builds with bounded time,
  synthetic inputs and the existing verification sandbox. Bind results to revision.
- FR3. Route a demonstrated defect to the existing correction loop. Never
  treat setup or launcher errors as evidence of a behavior change.
- FR4. Keep current criteria, test protections, independent review and delivery
  gates intact. A selected check supplies additional evidence. It cannot certify
  arbitrary prose, authorize test edits or lift a policy blocker.

## Success Criteria

- Reject the unchanged display, storage-only, shared-printer and missing-zero
  cases. Accept the isolated display change. Test doctor with every subset of
  installed tools and detect early exit and missing guidance.
- A scripted repair changes a failed observation to a pass without a new
  model assignment. Changing the probe cannot change the run's authority.
- Preserve operation for repositories without checks and all existing gates.

## Assumptions

Trusted Go pilot repositories. Prefer an executable project test over more
English matching rules. No network service, configuration language or new
model stage. Trusted mapping of complete criteria and additive test review
remain separate delivery requirements.
