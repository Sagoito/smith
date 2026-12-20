# Implementation Plan: Clarify and resume

## Summary

Extend the Go CLI and its private report. A saved pause means the last
read-only assessment asked a question. Resume under a single writer lock.
Revalidate the same clean Git checkout and apply a nonblank answer atomically
before calling Codex. Both modes use the same path.

## Technical Context

Go standard library on macOS and Linux, local Git and Codex. One 30-minute
active budget, at most three questions and unchanged M1 correction limits.
Use fixture repositories with scripted agents for offline tests and one
disposable clone for live acceptance.

## Constitution Check

Before and after design, preserve user intent and criteria, require observable
evidence, enforce limits outside the model, reuse report persistence and keep
raw answers private. No governance exception required.

## Project Structure

CLI in main.go and cli.go. State, resume guards and prompt assembly in internal/run.
See [research](research.md), [fields](data-model.md), [contract](contracts/cli.md)
and [validation](quickstart.md).
