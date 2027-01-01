# Offline rehearsal

```sh
go test . -run 'TestResume|TestRun' -count=1
go test ./internal/session ./internal/orchestrator ./cmd/smithd -count=1
make test
make verify
```

Check terminal and headless answers, EOF, repeated questions, changed
candidate and tool inputs, exhausted budgets and daemon review. Inspect
the final checks and approval for the finished candidate.
