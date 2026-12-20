# Smith

Smith is a Go CLI for delegating one engineering story at a time. The target is a
draft pull request with evidence for each acceptance criterion and a human merge decision.

**M1** runs one local Markdown story using Codex in a trusted, disposable
Smith checkout. Review the patch yourself. Smith never commits or publishes it.

## Try it

From the repository root, run `make doctor`. It checks whether Go, Git, Codex and
Spec Kit are on PATH. It does not authenticate, start a model or change a repository.
Use `make test` for the fast unit suite.

For a new machine, install Git, Make, the Go version in [go.mod](go.mod), Codex CLI
and uv. The Spec Kit project files are already checked in. Install the matching CLI
and pinned verification tools once.

```sh
export PATH="$HOME/.local/bin:$PATH"
uv tool install --python 3.12 'git+https://github.com/github/spec-kit.git@v1.5.1'
make doctor
make tools
make verify
```

Verification runs formatting, build, vet, tests, lint, reachable vulnerability
analysis and a working-directory secret scan. The vulnerability database requires
network access. Tools live in the ignored `.smith/bin/` directory.

## Run a story

Use an authenticated Codex CLI. A live run consumes model usage. Build the runner
outside the target checkout, use a fresh clone and keep your story file outside
the clone or committed. Run from the repository root after installing the tools.

```sh
demo=$(mktemp -d)
go build -o "$demo/smith" .
git clone --no-local . "$demo/repo"
cd "$demo/repo" || exit 1
git remote remove origin
make tools
"$demo/smith" run testdata/stories/help.md
```

Write a short description, a `## Acceptance criteria` heading and one dash
bullet per criterion. See [help](testdata/stories/help.md) and
[documentation](testdata/stories/docs.md). The pilot checks the two help
assertions and literal file requirements like `README.md contains "Install Go first".`
Criteria outside these forms need human review. Changes to tests, verification
or policy also trigger review. Inspect the retained checkout in every case.

Smith calls GPT-6 Luna for assessment and GPT-6.2 Sol for implementation, with
up to three corrections and one 30-minute deadline. Set `SMITH_MODEL` for both
or override individually with `SMITH_ASSESS_MODEL` and `SMITH_IMPLEMENT_MODEL`.
Spec Kit supports development. It is not invoked during a run.

| Exit | Result |
| --- | --- |
| 0 | All criteria verified locally |
| 1 | Failed or needs review. Inspect the reason and next action |
| 2 | Invalid input |
| 3 | Clarification needed. Revise the story and start a new run |
| 4 | Scope declined. Consider the smaller proposal |
| 124 / 130 | Deadline reached / interrupted |

Each started run prints a private JSON report path under the user configuration
directory in `smith/runs/<id>/`. Elapsed durations are in nanoseconds. Token
counts depend on provider events. Unavailable costs are null. Reports can include
local paths, check diagnostics and story text. Keep them private.

**Trust boundary.** Only use a trusted disposable project. Codex uses read-only
assessment and workspace-write implementation. Build commands, tests and the
candidate executable run on your host. Avoid unfamiliar code or sensitive workspaces.
Offline tests use a scripted executable and a small independent fixture project.
The [live rehearsal](specs/001-run-story/quickstart.md) is separate.

## Engineering evaluations

The [M1 live evaluation](docs/evaluations/m1/README.md) records six stories,
token usage, an unsuccessful run and a verification regression. Follow its
replay guide when comparing future versions. A file assertion that already
matched before editing needs review unless the change adds another occurrence.

## Roadmap

| Milestone | Outcome |
| --- | --- |
| M0 · Bootstrap | Development tools, specification, governance and checks |
| M1 · [Run one story](specs/001-run-story/spec.md) | Local result with scope decision, bounded execution and evidence |
| M2 · Clarification | Ask, pause and resume the same run in interactive or headless mode |
| M3 · Verification | Managed worktrees, sandboxed execution and independent review |
| M4 · Delivery | Draft PR, bounded CI repair and human review |

Use Smith for its own development as each capability becomes reliable.
Read the [architecture](docs/architecture.md) and [constitution](.specify/memory/constitution.md)
before proposing changes.
