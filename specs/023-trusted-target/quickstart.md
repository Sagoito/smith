# Offline rehearsal

```sh
go test ./internal/host ./internal/orchestrator ./cmd/smithd -count=1
go test . -run TestResume -count=1
make test
make verify
```

Check the exact issue, CI, branch, draft, comment and readiness destinations
for both authorized repositories. Inspect the fake write log for refusals.
