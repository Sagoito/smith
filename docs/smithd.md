# Run smithd

Use a trusted, clean checkout of current main with the same repository,
tools and stored host credentials as [delivery](delivery.md).
Build the daemon outside the checkout. The default socket lives under
the user's configuration directory in `smith/smithd.sock`. To choose a
shorter path in a private directory, start it with the following commands.
The first two commands warm the Go module cache. Each worker prepares its
own tools from the pinned base before assessment. A setup failure stops
the run before model use or publication.

```sh
go mod download
make tools
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/smithd" ./cmd/smithd
"$HOME/.local/bin/smithd" -socket "$HOME/.smithd.sock"
```

From another terminal, replace `ISSUE_NUMBER` with the number of the
intended issue and submit it, or replace `issue_url` with
`prompt` and a story. Submitting a run authorizes model usage, a branch
push, a draft PR and a verification comment. Keep the socket private.
The daemon leaves the PR in draft for a human. Set the
[target and publishing login](delivery.md#authorize-a-target) in the daemon's
environment. Match the repository in the request and issue URL. Workers
check the saved target again on recovery.

```sh
curl --unix-socket "$HOME/.smithd.sock" http://localhost/runs \
  -H 'Content-Type: application/json' \
  -d '{"repo":"Sagoito/smith","issue_url":"https://github.com/Sagoito/smith/issues/ISSUE_NUMBER"}'
id=REPLACE_WITH_RETURNED_SESSION_ID
curl --unix-socket "$HOME/.smithd.sock" "http://localhost/runs/$id"
```

To cancel an active run, send a separate request.

```sh
curl --unix-socket "$HOME/.smithd.sock" -X POST "http://localhost/runs/$id/stop"
```

A successful submission returns HTTP 202 and `session_id`. GET returns
the private report including `Outcome`, `Evidence`, `Checks` and `Delivery`.
Stop is terminal. It bypasses the worker lock and cancels the command group.
Restart the daemon in the original checkout to recover unfinished runs,
or use `"$HOME/.local/bin/smithd" -worker "$id"` to wake a single interrupted worker.
Recovery preserves the original 30-minute deadline. Inspect any uncertain
external writes before taking further action.

Use the [story format](cli.md#run-a-story) for independently checkable criteria.
A plain prompt becomes one criterion. Unsupported assertions still require
a human. Issue intake includes the title, body, paginated comments and
referenced text files at the base commit. The brief records unavailable
files. Intake allows 256 KiB for the issue and comments, up to 32 file
references and 64 KiB per text file. Unattended verification uses an
isolated source snapshot with the same limits as test replay. Review rules
come from the base Git tree. Protected changes produce
`REQUIRES_HUMAN_REVIEW` and block publication.

Keep the private run directory outside Git. It contains the authoritative
SQLite journal in `events.db`, a JSON export and any retained candidate.
The existing CLI is a local development wrapper with its own interactive
clarification and delivery options.
