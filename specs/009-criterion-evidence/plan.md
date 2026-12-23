# Plan — Attribute behavioral evidence

## Summary

Extend the existing Python probes with optional structured success output.
Use the report's check history for matching, preserving the original check
and the 008 correction protocol. Do not have a model infer coverage.

## Technical Context

Go standard library, Python 3, Git, existing Codex sandbox. No service,
database or operator configuration. [Protocol](contracts/observations.md).

## Constitution Check

Keep deterministic evidence and the approved base as authority. Preserve
all other review gates and private run data. Recheck after implementation
with negative controls and full verification.

## Project Structure

Implement mapping in internal/run. Keep project knowledge in testdata/smith.
Test behavior with scripts and offline CLI fixtures. See [research](research.md)
and [validation](quickstart.md).
