# Contributing to Smith

Read [AGENTS.md](AGENTS.md) and the [constitution](.specify/memory/constitution.md)
before making changes. Run these commands from the repository root.

## Development setup

Install Git, Make, Python 3 and the Go version in [go.mod](go.mod). The
offline suite uses fake Codex and GitHub clients. The [quickstart](README.md#run-a-story)
lists the additional requirements for live runs.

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

## Tooling and callers

The [Makefile](Makefile) and [Verify workflow](.github/workflows/verify.yml)
define the shared checks. The following scripts have distinct callers.

| Caller | Entry points |
| --- | --- |
| [Smith probe runner](internal/orchestrator/probe.go) | Runs a selected base script in `testdata/smith/` with `python3 -I`. The two probes check Doctor and saved duration output. |
| `make test` and `make quality` | Run `testdata/release/test_release.py`, `testdata/test_run_metrics.py` and `testdata/test_probes.py`. These exercise the release helper, metrics exporter and both probes against offline controls. |
| `make quality` and CI | `testdata/verify-aggregate.sh` exercises success and failure cases for `scripts/verify-aggregate.sh`. CI uses the latter to enforce the six job results. |
| [Daemon tests](cmd/smithd/worker_test.go) and [delivery tests](internal/orchestrator/delivery_test.go) | Use `testdata/delivery/gh` to simulate GitHub. |
| [Release workflow](docs/release.md) | Linux CI installs GoReleaser with `scripts/install-goreleaser.sh`. `make snapshot` and release builds call `scripts/package.sh`, which checks the configuration and calls `scripts/check-release-assets.sh`. The release jobs call `scripts/release.py` for planning, proposal, selection and publication. |
| [Optional metrics](docs/run-metrics.md) | An operator runs `scripts/run_metrics.py` after a trial. Only export approved summaries. |
| [Spec Kit skills](.agents/skills/) | In `.specify/scripts/bash/`, specification, planning and task skills call `create-new-feature.sh`, `setup-plan.sh` and `setup-tasks.sh`. Other skills use `check-prerequisites.sh` or `resolve-template.sh`. These scripts source `common.sh`, which uses `markdown_sections.py` for template sections. |

Release rehearsals also use Bash and GoReleaser. The optional release history
check uses Node.js and npm. The release workflow and metrics exporter run
outside Smith's agent sessions.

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
