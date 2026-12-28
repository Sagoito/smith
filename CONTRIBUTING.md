# Contributing to Smith

Read [AGENTS.md](AGENTS.md) and the [constitution](.specify/memory/constitution.md)
before making changes. Run these commands from the repository root.

## Development setup

For routine development, install Git, Make, Python 3 and the Go version in
[go.mod](go.mod). Install the pinned verification tools once.

```sh
make tools
make test
make verify
```

Verification runs formatting, build, vet, tests, lint, reachable vulnerability
analysis and a working-directory secret scan. The vulnerability database requires
network access. Tools live in the ignored `.smith/bin/` directory.

Rehearse the [local quickstart](README.md#try-it) with
`python3 -B testdata/test_quickstart.py` from the repository root.

For substantial designs, install Spec Kit with uv. The project already
contains the templates, scripts and skills. Run `make doctor` to see which
tools are on PATH.

```sh
export PATH="$HOME/.local/bin:$PATH"
uv tool install --python 3.12 'git+https://github.com/github/spec-kit.git@v1.5.1'
```

## Change how Smith works

| Responsibility | Where to edit |
| --- | --- |
| Decide whether to proceed, clarify or decline | [Assessor](agents/assessor/instructions.md) |
| Implement the story and respond to a failed check | [Engineer](agents/engineer/instructions.md) and [corrections](agents/engineer/correction.md) |
| Judge the patch and explain the verdict | [Reviewer](agents/reviewer/instructions.md) |
| Trace observable behavior during implementation and review | [Behavioral verification](skills/behavioral-verification/SKILL.md) |
| Inspect the diff and evaluate evidence | [Code review](skills/code-review/SKILL.md) |
| Enforce permissions, budgets and completion rules | [Go workflow](internal/orchestrator/) |

[Common instructions](agents/common.md) apply to all three roles. Smith embeds
the Markdown at build time. Rebuild the runner after an instruction change.
Each report records `InstructionVersion`. Resume a paused story with the
original binary if the instructions have changed. Candidate edits to roles
or skills require human review.

When changing guidance, include a case that demonstrates the behavior.
See the [review regression](specs/003-verify-story/quickstart.md#reproduce-the-display-regression).

## Reproducing Verify

After `make tools`, run `make quality`, `make tests`, `make security`,
`make build-linux`, `make build-macos` or `make acceptance` separately.
`make verify` runs all six. Tests and acceptance partition the race suite.
Both build jobs cross-compile from Ubuntu. The Linux job also runs the
[distribution rehearsal](docs/release.md) with pinned GoReleaser via `make snapshot`.
Smith requires six successes and the aggregate `verify` in the same attempt.
