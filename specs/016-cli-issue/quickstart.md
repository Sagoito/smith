# Offline rehearsal

From the repository root with Go, Git and Make installed, run

```sh
go test ./internal/orchestrator -run 'TestIssue|TestDelivery/(issue|local|pause)' -count=1
go test . -run 'TestResume/issue' -count=1
make test
make verify
```

Check the [contract](contracts/cli.md) against the fake host calls.
Expect one issue fetch across clarification, a second comment page and
a base-pinned file request. The local run leaves the remote empty.
Delivery exercises the existing branch and PR gates. Rejected inputs
stop before assessment. Use the [CLI guide](../../docs/cli.md) for a
live run.
