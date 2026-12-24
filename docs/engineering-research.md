# Unattended feature development

Research note for discussion. The proposed goal is to take a bounded feature
from a request to a PR that a human can review without having supervised the
implementation. An engineer should be able to see what changed, how to try it,
which checks ran and what uncertainty remains.

Smith currently takes [one story per run](../README.md#run-a-story).
What should it learn once, and what must it check again?

## Primary evidence

- **Planning.** [OpenAI’s harness engineering account](https://openai.com/index/harness-engineering/)
  describes a short repository guide pointing to versioned plans. For complex
  work, the team records progress and decisions alongside the code. It also
  runs the application per worktree so agents can observe behavior directly.
- **Local guidance.** [Goose’s hint loader](https://github.com/aaif-goose/goose/blob/5e5728c80f64f8e89188adf3be82a3765d0f0f6f/crates/goose/src/hints/load_hints.rs#L10-L80)
  finds guidance such as `AGENTS.md` along paths inferred from tool arguments.
  It excludes global files and deduplicates results within a call. A command
  with no recognizable path can yield no local guidance.
- **Execution.** [Stripe’s Minions blueprints](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2)
  assign implementation and CI diagnosis to agents. Code runs linters and
  pushes changes. The workflow can therefore require a step even when the
  agent considers its own work complete.
- **Review.** [Spotify’s Honk](https://engineering.atspotify.com/2025/12/feedback-loops-background-coding-agents-part-3)
  runs applicable checks before opening a PR. A further model compares the
  diff with the original request to catch unrelated work, including disabling
  tests. Spotify reports veto frequency but had yet to evaluate the judge’s
  accuracy at publication.
- **Follow-up work.** [Ramp’s Inspect](https://engineering.ramp.com/post/why-we-built-our-background-agent)
  prepares images with dependencies installed, then snapshots the sandbox
  after edits. A follow-up can restore that state if the sandbox has exited.
  Ramp also describes showing screenshots and live previews for UI changes.
- **Workspace reuse.** In [Symphony’s Elixir implementation](https://github.com/openai/symphony/blob/be10a1b79df723d6d7612b5651c8522704dafb2e/elixir/lib/symphony_elixir/workspace.ex#L15-L52),
  an existing local directory returns a false creation flag.
  [Setup and cleanup](https://github.com/openai/symphony/blob/be10a1b79df723d6d7612b5651c8522704dafb2e/elixir/lib/symphony_elixir/workspace.ex#L289-L317)
  use that flag to skip the creation hook on reuse and limit cleanup after
  hook failure to new workspaces. This flag alone says nothing about which
  Git revision the directory contains.

## Where Smith loses information

The [assessor](../agents/assessor/instructions.md) investigates the current
behavior, relevant tests and possible evidence. When the request is actionable,
[perform](../internal/orchestrator/run.go) passes the resolved story to implementation.
The [engineer prompt](../agents/prompts.go) receives no investigation findings.
A second session has to locate the same entry points. We have no measurement
of how much of that repeated work is avoidable.

## Proposed experiment

Replay the [elapsed time story](../specs/002-clarify-resume/quickstart.md)
on its historical base with the same confirmed unit in both runs. The first
recorded attempt changed stored durations while leaving the terminal unchanged.
That makes it useful for testing whether the engineer understands the interface.

1. Compare today's handoff with a short note from assessment identifying the
   requested interface, relevant code and tests, compatibility obligations,
   and an observation that would distinguish success from a plausible mistake.
   Tie file references to the base revision. Keep the note advisory.
2. Check that the terminal displays the requested unit and the stored report
   retains its existing format. Where practical, exercise the new check on
   the base first and confirm it fails for the expected reason.
3. Give the reviewer the resolved request, patch and fresh check results.
   Include a storage-only change as a negative control. An assessor's prediction
   cannot establish that the candidate works.
4. Compare repeated file exploration, active human time, model usage and
   independently observed correctness. A single pair can expose a failure.
   Repeat across other stories before drawing conclusions about productivity.

## Keeping the workflow portable

For a CLI, the observation might require just a binary and captured output.
For a web feature, it might require a service, seeded records and a browser.
Use existing project commands when available. If essential setup is unclear,
record the missing capability before claiming readiness. Try a second project
before standardizing a configuration format.

Within a run, share cited facts about the base. Across runs, retain reviewed
decisions and reusable checks in Git. Recheck behavior on the candidate.
Under [Smith’s existing rules](../.specify/memory/constitution.md), missing
evidence blocks readiness and a human owns the merge.

## Project instructions and tool access

[Stripe's account of rule files and MCP](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2)
describes reusing developers' scoped guidance and selecting a small set of
tools from a shared MCP service. Its account does not specify a required
Minions repository manifest or a hierarchy of agents for cross-repository
changes. Both remain design choices for Smith.

[Codex's instruction discovery](https://developers.openai.com/codex/guides/agents-md/)
walks from the project root to the working directory. Starting at the root
does not by itself establish that instructions under every edited directory
were read. [Spec Kit](https://github.com/github/spec-kit) provides versioned
planning artifacts and explicit workflow commands. Smith can consult the
artifacts without starting a second workflow.

[Codex configuration](https://developers.openai.com/codex/config-reference/)
supports selecting tools per MCP server. [Smith's adapter](../internal/codex/exec.go)
passes `--ignore-user-config`. Do not assume that a desktop integration is
available to a Smith run. Test actual tool availability and denied actions
before relying on a connector. Tool selection alone does not restrict what
the underlying service account can do.
