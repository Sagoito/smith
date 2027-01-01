# Implementation clarification

[Issue #62](https://github.com/Sagoito/smith/issues/62)

## US1 · Answer the engineer

When the engineer needs a material decision, retain the partial worktree
and ask the next numbered question through the local CLI. Accept an answer
on the terminal or in a later process. EOF and headless execution leave a
private pause. Unattended workers stop for human review.

## US2 · Resume safely

Validate the pending question, history, original checkout, pinned base,
trusted inputs and partial edits before dispatch. Preserve the plan,
models, decisions, original assertions and remaining budgets. Charge the
next engineer call to the existing attempt limit. Exclude waiting time.
Stop for inspection on drift or invalid state.

## Success criteria

Exercise restart, EOF, duplicate answers, drift and exhausted limits.
Require fresh checks and independent review of the finished candidate
before publication. Document the operator flow.
