# Offline rehearsal

From the repository root with Go, Git and Make installed, run

```sh
go test ./internal/orchestrator -run 'TestCoverage|TestProbeObservations'
go test . -run 'TestRun/(version|regression)' -count=1
make test
make verify
```

Compare the two CLI runs. The unit test passes both times. Check the
short output and the original version command in the private report.
A changed original output must leave a contradiction and prevent approval.
Check that the public summaries omit raw output and story text.
