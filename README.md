# Smith

Smith is a Go CLI for delegating one engineering story at a time. The target is a
draft pull request with evidence for each acceptance criterion and a human merge decision.

**Available today** — a tool check, Spec Kit with Codex skills, the first story specification
and local verification shared with GitHub Actions. Story execution is still in design.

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
