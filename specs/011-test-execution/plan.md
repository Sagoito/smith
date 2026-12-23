# Plan — Show test execution evidence

## Summary and technical context

Capture ordinary base blobs and changed bytes through the existing
fingerprint scanner. Build four disposable directories. Run uncached
Go tests in the existing sandbox with separate working directories.
Use complete JSON events for comparison before bounding diagnostics.
Keep one package of additions per run and the existing run deadline.

## Constitution check

Use deterministic observations only. Preserve all authority boundaries
and verify the candidate again after execution. No new dependencies.

## Project structure

Use internal/run for source views, event interpretation and private
checks. Add a working directory option in internal/process. See
[research](research.md), [model](data-model.md), [contract](contracts/checks.md)
and [validation](quickstart.md).
