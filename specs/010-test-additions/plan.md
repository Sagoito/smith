# Plan — Identify new regression tests

## Summary and technical context

Use Go's parser and byte offsets. Inspect the base blob and candidate
inside the existing verification stage after make verify. Require a
regular file and unchanged mode. Report bounded test names in the existing
blocker. No added agent, service, configuration or changes to delivery.

## Constitution check

Keep deterministic verification, fresh review and human merge authority.
An addition is a description, never an exemption. Check again with both
real patches and adversarial fixtures.

## Project structure

Keep classification and focused tests in internal/run. Exercise the
handoff through run_test.go and testdata/fake-codex. See [research](research.md),
[model](data-model.md), [contract](contracts/review.md) and [validation](quickstart.md).
