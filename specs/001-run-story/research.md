# Phase 0 · Execution choices

## Who decides whether work ran?

**Decision.** Smith calls Codex directly from Go. Spec Kit remains the development
framework for requirements, planning and task decomposition. The following probe
explains why we dropped the runtime wrapper.

**Evidence.** In a temporary Git repository, I ran Spec Kit 1.5.1 three times with closed stdin. The first step returned a JSON decision. An `if` step tested `steps.assess.output.data.decision == 'actionable'`. Only the matching branch appended a marker.

| Injected decision | Marker count | Spec Kit status | Expected Smith result |
| --- | ---: | --- | --- |
| actionable | 1 | completed | Requires evidence |
| clarify | 0 | completed | Needs clarification |
| declined | 0 | completed | Declined |

A workflow can finish without implementing anything. The earlier [gate experiment](../../docs/architecture.md#spec-kit-feasibility-check)
also demonstrated that a pause can exit zero. The [bundled workflow](../../.specify/workflows/speckit/workflow.yml)
requires two reviews. A custom shell workflow would still delegate dispatch, result
validation and retries back to Smith. Two direct calls remove that extra cycle.

## Which models should we start with?

**Decision, 2026-12-20.** Use GPT-6 Luna for assessment and GPT-6.2 Sol for
implementation and corrections. When independent review arrives in M3, start with
Sol in a fresh session. Keep deterministic checks model-free.

**Rationale.** [OpenAI's selection guide](https://developers.openai.com/api/docs/guides/model-selection)
recommends Luna for routine triage and Sol for typical Codex tasks. The
[Codex model guide](https://developers.openai.com/codex/models/) includes Sol for review.
Both identifiers appeared in the local catalog. No live entitlement or quality test
was performed. These are starting choices for Smith, subject to evaluation on our stories.

**Alternatives.** A classifier for choosing models would add another model call.
[Uber's benchmark](https://www.uber.com/us/en/blog/uber-swe-benchmark/) supports
revisiting defaults with task-specific outcome and cost evidence.

## How can Smith retain model usage and typed results?

**Decision.** Invoke Codex with JSON events and a separate schema-constrained result.

**Rationale.** The v1.5.1 [prompt](https://github.com/github/spec-kit/blob/v1.5.1/src/specify_cli/workflows/step/prompt/__init__.py#L290-L296) and [command](https://github.com/github/spec-kit/blob/v1.5.1/src/specify_cli/workflows/step/command/__init__.py#L356-L365) handlers disable JSON events. The [shell handler](https://github.com/github/spec-kit/blob/v1.5.1/src/specify_cli/workflows/step/shell/__init__.py#L100-L192) supports structured results. Local Codex help and the [noninteractive guide](https://developers.openai.com/codex/noninteractive/) describe separate event and final-output channels.

**Alternatives.** Parsing prose makes missing fields ambiguous. A second SDK adds a runtime. Count CLI invocations and report supplied usage. Neither the number of internal inference requests nor a billed price follows from an invocation count.

## How do we stop a run?

**Decision.** Start each direct Codex or verification child in its own Unix process group. The parent owns one deadline and cancels the group on expiry or interruption. Bound pipe cleanup, wait for the child and distinguish cancellation from launch or command failure.

**Rationale.** [Go CommandContext](https://pkg.go.dev/os/exec#CommandContext) kills only the direct process by default. Override cancellation with a signal to the child group, never the caller's group. Verify with a sleeping grandchild on both target platforms.

**Alternatives.** A timeout per attempt multiplies total runtime. A process deliberately leaving the group requires stronger isolation. M1 only supports trusted disposable repositories.

## What counts as evidence?

**Decision.** Require a clean Git baseline, a stable HEAD, a real diff and a passing project check. Link every criterion to an observed result from the final attempt. Use [Git porcelain v1](https://git-scm.com/docs/git-status) with NUL separators to include untracked files and paths containing spaces. Preserve partial work.

**Rationale.** A passing suite can miss the new behavior. For the pilot, an acceptance test must exercise the rendered help and existing flags. A human can inspect the test, observed result and patch.

**Alternatives.** A model's assertion alone cannot establish that a check ran. An independent semantic reviewer belongs to M3. M1 validates provenance and coverage of references, with human judgment still required for relevance.
