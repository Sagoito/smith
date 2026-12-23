# Decisions and alternatives

[Codex and Aider source comparison](../../docs/agent-handoff-research.md)
supports targeted investigation and an explicit transfer between stages.
It provides no evidence of savings on Smith. Compare against the existing
runner. A separate planning model would add a call and confound that test.

Use the existing assessment summary. A schema change or permanent knowledge
store is unnecessary for observations tied to one base. The engineer can
reject a bad observation. The independent reviewer sees fresh evidence.

The [earlier workflow assessment](../../docs/feature-workflow-review.md)
explains why a correct display patch can still require review. The previous
verification proposal on branch `codex/005-verify-behavior` at `b6658e1`
addresses that separate problem. Keep the gates unchanged for this trial.

Use one optional [Loki summary](../../docs/run-metrics.md) per selected
terminal report. This measures timing and usage without an SDK, resident
collector or access to the agent transcript. Correctness still needs an
independent check. Hosted review response is a future asynchronous workflow.
