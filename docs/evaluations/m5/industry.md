# What makes an autonomous change reviewable?

Smith should first measure whether a reviewer can reproduce the requested
behavior from the proposed revision. The following reports describe individual
systems. They give us cases to test and provide no estimate of Smith's success rate.

## Published practice

- [Stripe Minions](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2)
  assigns implementation and CI diagnosis to agents. Code runs linters and
  pushes the branch. After the first CI run, an unresolved failure gets one
  repair opportunity before human handoff. Stripe explains the cap in terms
  of time and cost. It supplies no guarantee that replaying an interrupted
  push is safe.
- [Spotify Honk](https://engineering.atspotify.com/2025/12/feedback-loops-background-coding-agents-part-3)
  runs mandatory verifiers before opening a PR. A separate model judgment
  compares the original request with the diff to catch scope drift, including
  disabled flaky tests. Spotify had yet to evaluate judge accuracy at publication.
  Its veto frequency tells us how often the judge intervened, leaving missed
  defects and false alarms unknown.
- [OpenAI's harness engineering team](https://openai.com/index/harness-engineering/)
  made the application runnable per worktree, recorded a failing user journey
  and repeated it after the fix. Agents requested additional reviews and
  could merge changes. The authors explicitly tie that autonomy to their
  repository and tooling. Stripe retained human review.
- [Anthropic's long-running agent experiment](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents)
  instructed the implementer to update only each feature's pass status.
  This protects intent by convention. [SWE-bench Verified](https://openai.com/index/introducing-swe-bench-verified/)
  illustrates a stronger evaluation design for bug fixes. The evaluator runs
  predetermined tests that expose the original bug alongside existing tests
  expected to pass on both revisions. A live story lacks that benchmark's
  already resolved issue and reference tests.

## Proposed Smith rehearsal

Keep the [current review boundary](../../architecture.md#trust-boundary) and
[delivery limits](../../../specs/004-deliver-story/spec.md) during the experiment.

1. Choose a CLI bug with an agreed input, expected output and exit status.
   Fix the probe outside the candidate before implementation. Run it against
   both builds in the sandbox. Record the command, revision and observed
   difference per criterion. A build failure cannot demonstrate the bug.
2. Compare a genuine fix adding a regression test with a patch that skips
   the failing assertion and leaves the bug intact. Run the unchanged
   baseline suite against the fix as well as the candidate suite. Route
   both test edits to human review. A new test can itself alter execution
   through package initialization. File additions alone cannot establish safety.
3. Give a fresh read-only reviewer the resolved story, diff and observations.
   Withhold the engineer's account. Record whether it catches the weakened
   test and explains the valid addition. Separate sessions can share the
   same mistaken assumption. The independent probe checks that risk directly.
4. Exercise a repairable failure, an unrelated diagnostic and a lost push
   response. Recheck a repair from scratch. For the other two, preserve
   the candidate and last known remote state for inspection without retry.
   Report missed defects, unnecessary stops and repeated writes separately.
   Only a human decides whether to merge.
