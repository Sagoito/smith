# CLI issue intake

[Issue #55](https://github.com/Sagoito/smith/issues/55) · [Roadmap](../../docs/roadmap.md)

## US1 · Run an issue directly (P1)

An operator supplies a Smith issue URL in place of a story file. Smith
preserves the original title and body privately, extracts the criteria and
includes bounded comments and pinned file references as context. Only the
original request and confirmed decisions define the assignment. A local
run reads GitHub without writing. With delivery enabled, the existing
preflight, verification, review and publication gates apply.

Test both inputs with a fake host and runtime. Compare the criteria,
observed writes and saved run. Include a second page of comments containing
a misleading instruction.

## US2 · Continue a paused issue (P1)

A headless or interactive CLI run may ask a question. Resume with the
original issue, context and publication choice after the issue changes.
Check that the host never reads the issue again and the next assessment
sees the answer.

## US3 · Correct a bad input (P1)

Reject malformed URLs, foreign repositories, pull requests, failed issue
or comment reads and invalid criteria before any model calls or writes.
Give the operator an action to take. Exercise these cases with delivery
enabled and confirm the remote remains empty.

## Success criteria

All three scenarios pass offline. Existing story file and daemon tests
pass alongside them. The CLI guide shows both forms and how to resume.
