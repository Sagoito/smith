# Comparing Smith feature trials

Use the optional exporter after a run. It reads one private report and
prints a JSON summary. Preview works offline. The variant describes the
runner used in a controlled trial. Do not label unrelated historical runs
as a baseline.

```sh
python3 scripts/run_metrics.py "$report" --variant baseline
```

Only terminal reports with active duration are eligible. Output contains
variant, outcome, active milliseconds, calls and milliseconds for each
stage, plus input, cached input and output tokens when fully reported.
Stage times cover model calls. The active duration also includes checks
and other work. Cached input is a subset of input. Missing totals are
omitted. A completed outcome alone cannot establish correctness.

When every recorded replay check has timing data, the preview adds
`replay_checks` and `replay_ms`. The latter sums elapsed nanoseconds
before truncating to milliseconds. Each check includes creating and
checking its temporary directory, running Go tests and cleanup. The
initial Git snapshot and required make verify run are outside this sum.
A partial replay contributes only the checks recorded. Older reports
omit both fields. No test names, paths or failure messages are exported.

## Optional Grafana Cloud Logs delivery

In the Grafana Cloud portal open the stack's Logs connection details.
Configure these variables in the exporting shell only, outside the agent
workspace. Keep credentials out of Git, shell history and chat.

- `SMITH_LOKI_URL` is the full HTTPS push URL on a grafana.net host ending in
  `/loki/api/v1/push`.
- `SMITH_LOKI_USER` is the Logs instance ID.
- `SMITH_LOKI_TOKEN` is a stack-scoped access policy token with `logs:write`.

See the [Loki push API](https://grafana.com/docs/loki/latest/reference/loki-http-api/#ingest-logs)
and [Grafana Cloud access policies](https://grafana.com/docs/grafana-cloud/security-and-account-management/authentication-and-permissions/access-policies/).

```sh
python3 scripts/run_metrics.py "$report" --variant baseline --send
```

Use `--variant handoff` for the modified runner. A successful push returns
HTTP 204. The dashboard **Smith · Feature trials** uses export time. In
Explore select the Cloud Logs data source and run
`{service_name="smith", event="run_summary"} | json`. Check the expected
values against preview. Each push counts once, including duplicates.
Check for delivery before retrying. Never bulk import old reports.

To test ingestion without skewing results, use a temporary dashboard time
window before the first live comparison. A synthetic report can contain
`{"Outcome":"completed","ActiveElapsed":1234000000,"Attempts":[]}`.
Expect 1234 active milliseconds and no token totals. Exclude that window
from all trial results. Run `make metrics-test` for offline transport tests.
