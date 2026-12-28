# Smith

Smith takes one engineering story at a time in a separate Git worktree.
Use the [local CLI](docs/cli.md) to inspect a patch and its evidence.
Use [smithd](docs/smithd.md) for unattended runs over a private Unix socket.
A human decides whether to merge.

## Try it

On macOS or Linux, install Git and the [Go version in go.mod](go.mod).
Build the CLI in a fresh clone. The first build may need network access for
Go modules. Run the commands from the root of a trusted Smith checkout or
set `source` to `https://github.com/Sagoito/smith.git` for a new checkout.

```sh
source=.
demo=$(mktemp -d) || exit 1
git clone --no-local "$source" "$demo/repo" || exit 1
cd "$demo/repo" || exit 1
go build -o "$demo/smith" . || exit 1
"$demo/smith" version || exit 1
"$demo/smith" --help
```

Expect `smith dev (unknown)` followed by usage for `doctor`, `run`, `show`
and `resume`. This check needs no model credentials and starts no story.

## Run a story

After `make tools`, run `make quality`, `make tests`, `make security`,
`make build-linux`, `make build-macos` or `make acceptance` separately.
`make verify` runs all six. Tests and acceptance partition the race suite.
Both build jobs cross-compile from Ubuntu. The Linux job also runs the
[distribution rehearsal](docs/release.md) with pinned GoReleaser via `make snapshot`.
Smith requires six successes and the aggregate `verify` in the same attempt.

## License

Smith is licensed under the [GNU Affero General Public License, version 3 only](LICENSE).
Commercial use is permitted under the license. If you modify Smith and let
users interact with that version over a network, you must offer those users
the corresponding source. Third-party components retain their own licenses.
See [NOTICE](NOTICE) for copyright and third-party notices.
For a live run, add Make, Python 3 and an authenticated Codex CLI with
workspace sandbox support. Use a clean checkout with Git, Go and the
standard Unix shell tools on PATH. Follow the [local walkthrough](docs/cli.md#run-a-story)
to cache Go modules, install the three verification tools with `make tools`
and run the sample story. Smith downloads the Go vulnerability database
before sandboxed verification.

Both entry points require a committed [smith.yaml](smith.yaml). Smith
validates the file from the pinned base before calling a model. A change
to that file in a candidate requires human review.

Live runs consume model usage. By default GPT-6 Luna assesses the story,
GPT-6.2 Sol implements it and a fresh read-only session reviews it with
the implementation model. See [model overrides and run limits](docs/cli.md#run-a-story).

The CLI keeps changes local unless you pass `--deliver`. Submitting a
prompt or issue to smithd authorizes delivery. Both [delivery](docs/delivery.md)
and smithd require a clean, current `main` checkout of `Sagoito/smith`,
Git push access and an authenticated GitHub CLI. Smith can push a branch,
open a public draft PR and post verification evidence.

## Current limitations

- Use trusted projects and assignments only. Worktrees share Git metadata.
  The sandbox restricts writes but can read files outside the worktree.
  Keep sensitive data off the host. Keep reports and the daemon socket private.
- The pilot checks specific help assertions and literal file requirements.
  Unsupported criteria and changes to tests, verification or policy need
  human review. See [evidence and review](docs/cli.md#exercise-the-built-cli).
- The [roadmap](docs/roadmap.md) covers planned GitHub Actions support,
  stronger isolation and other repositories.

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup and verification.
