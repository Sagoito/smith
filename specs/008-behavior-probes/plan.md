# Implementation Plan — Independent behavior checks

## Summary

Check one narrowly matched interface before the full gate. Keep checks owned
by the project and snapshot the selected program from the base Git object.
The assessor may select a name from committed probes. No additional inference
call or new story format. Passing a supplemental check alone never grants
readiness.

## Technical Context

Go 1.27.5, standard library, trusted Go CLI repositories on Linux and macOS.
Use the existing Codex sandbox for builds and execution. Python 3 is already
a Smith development prerequisite. [Protocol](contracts/probe.md).

## Constitution Check

Keep original criteria, permissions, model choices and correction limits.
Fail closed on absent evidence. Never adopt a proposed test as a trusted
probe in the same run. Retain private diagnostics and human merge ownership.
Design check passes with the same protections after integration.

## Project Structure

Use internal/run for discovery and execution, agents for the selection rule
and testdata/smith for reviewed project checks. Reuse Check and the existing
correction path. [Research](research.md) and [validation](quickstart.md).
