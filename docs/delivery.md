# Deliver a story

Use a clean checkout of current `main` with the public HTTPS origin
`https://github.com/Sagoito/smith.git`. The [local demo](cli.md#run-a-story) removes its
origin, so use a separate clone. Follow the [CLI prerequisites](cli.md#run-a-story)
and run `go mod download` and `make tools` in the delivery checkout. Sign in
to GitHub CLI with `gh auth login`. Smith uses that login for HTTPS pushes
and GitHub requests.
The host needs permission to push branches, manage and comment on PRs,
and read and rerun Actions. Host GitHub CLI calls use the stored login and
honor `GH_CONFIG_DIR` and `XDG_CONFIG_HOME`. Smith keeps both settings out
of agent and sandbox environments and does not forward token variables.

Build the CLI outside the checkout and substitute your story path. Use the
printed run ID for `show`.

```sh
demo=$(mktemp -d) || exit 1
go build -o "$demo/smith" . || exit 1
gh auth status
"$demo/smith" run --deliver /path/to/story.md
id=REPLACE_WITH_PRINTED_RUN_ID
"$demo/smith" show "$id"
```

## Authorize a target

The default repository is `Sagoito/smith` and the publishing login is
`Sagoito`. To authorize another public repository, set both variables in
the operator's environment before launching Smith or smithd. Use the exact
GitHub owner, repository name and active login. For example

```sh
export SMITH_REPOSITORY=Example-Team/notes
export SMITH_PUBLISHER=release-bot
gh api --hostname github.com user --jq .login
git remote get-url --all origin
git remote get-url --push --all origin
```

The example requires one fetch URL and one push URL, both
`https://github.com/Example-Team/notes.git`. Use the same repository in
issue URLs and daemon submissions. The host settings supply authority.
The issue, story and candidate configuration supply task context.

Submit only changes intended for public review. Smith checks the repository,
account, fork status and main revision before model use, on resume and before
each write. A mismatch, missing credentials or changed repository or account
ID stops delivery. Inspect the private report and any existing draft before
retrying. Keep the same settings for the lifetime of the run.

Preflight requires a successful Verify push
run for the exact main SHA, including all seven required jobs from the same
attempt. The lookup consumes no delivery cycle. Assumptions and diagnostics
stay in the local report.

This choice survives clarification. After local checks and review Smith pushes a new
`codex/smith-<id>` branch, opens a draft and waits for Verify. A recognized
network interruption can trigger one rerun. A diagnostic on a changed file
can instead trigger repair with fresh checks and independent review. Both
paths share a hard limit of two CI cycles. A diagnostic outside the changed
files stops automation even if a network error appears in the same log.

Smith can include ordinary added or edited tests after confirming their
regression evidence and preserved coverage. A safe candidate missing proof
can reach a blocked draft. Smith reports the missing criterion IDs and
returns `needs_review` even if CI passes. A rejected review, weakened tests,
unsafe changes or failed local checks keep the candidate local. Inspect the
private report and resolve the blocker before starting another delivery.

Smith verifies file criteria against the proposed Git tree before pushing
through the validated `origin` remote. Ignored files cannot supply evidence.
After CI passes, Smith posts a criterion table for the exact revision.
Only complete, approved CLI evidence can request readiness. Daemon runs
retain draft status. The PR description remains editable.

If delivery stops, inspect the reported branch, revision and PR before taking
action. A reserved cycle can mean a write was interrupted. Smith never replays
an uncertain write. Use the private report to compare exact criteria and
decisions with the check IDs in the PR. See the [M4 rehearsal](../specs/004-deliver-story/quickstart.md).
