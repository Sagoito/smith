# Smith's product vision

An engineer delegates one well-described enhancement, issue or user story
in one repository and returns to a pull request they can review.
Smith investigates the request, implements it, tests the behavior
where a user or caller experiences it, and follows the change through CI.
The reviewer can see what changed, how to try it, what passed and what remains
uncertain. A human decides whether to merge.

Stripe Minions is the reference for this experience. Comparable unattended
delivery would be a success. The goal applies across languages and repositories.
We will start with feature development in Smith itself.

This document describes the destination. The [README](../README.md) describes
what works today. The [constitution](../.specify/memory/constitution.md) governs
Smith. The [architecture](architecture.md) records implementation decisions and
links the evidence behind them.

## One feature from request to review

1. **Establish scope.** Look for answers in the project first. Proceed on
   reversible engineering choices and record consequential assumptions.
   Ask a focused question when a missing decision affects the outcome,
   compatibility, permissions or data. Decline unbounded work, explain why
   and offer a smaller testable proposal. Wait for the engineer to accept it.
2. **Investigate and plan.** Follow the affected interfaces to the relevant
   code, conventions and tests. Stop exploring when the next decision has
   enough evidence. Carry those findings, file references and base revision
   into a short plan of changes, risks and checks. Expand the plan for
   consequential changes. Reopen questions when new evidence warrants it.
3. **Implement and exercise the feature.** Use the project's conventions.
   Where feasible, show that a regression test fails for the expected reason
   on the base and passes on the candidate. Start only the services needed
   to observe the outcome. A CLI might require only a compiled binary.
4. **Use feedback deliberately.** Run focused checks early, then all required
   checks. Give a correction attempt concrete evidence to act on. Keep
   publication, permissions, retry limits and completion decisions in code.
5. **Hand off a reviewable change.** Link each criterion to observations for
   the proposed revision. Run independent review and required CI. Missing
   mandatory evidence blocks readiness. On a stop, preserve the work and
   explain the smallest next decision.

For example, a request to show elapsed time in the terminal calls for checking
the terminal output and preserving the stored report format. A passing test
of the stored value alone leaves the user-visible requirement open.

## Fit the repository

Use the project's existing ways to build, test and run the software. Read
applicable instructions, including nested guidance where the change lives.
Use relevant skills and established agent procedures when their requirements
fit the task. In a Spec Kit project, consult the constitution, active spec,
plan and tasks. Follow the workflow the project requires. The presence of an
installed tool alone does not call for a new planning cycle.

Smith owns the run. A local agent definition can describe how to review a
database migration. It cannot grant credentials, launch additional workers
without authorization, waive a check or change the merge policy. Surface
incompatible requirements before taking the affected action.

Prefer existing commands, CI definitions and configuration. If discovery
repeatedly fails, consider one small optional repository file for the missing
information. No new configuration format is selected. Try another project
before generalizing from Smith's Makefile.

Use approved tools or MCP connections for external information when needed.
Make research configurable, scope access to the task and keep private
context out of public queries. A repository can describe a needed capability.
The operator and execution environment control access.

## One repository per run

A caller supplies the target repository and a well-described task with
acceptance criteria. The current caller is the CLI. A future GitHub App
could receive requests and expose progress, questions, blockers and PR
links. A UI could present the same information. Keep execution usable
without either integration or a mandatory Smith configuration file.

When a feature depends on another repository, report the dependency and
what must be established there. A separate coordinating service could
investigate the wider request, agree on scope with the engineer, split it
into single-repository tasks and call Smith for each one. The coordinator
would own ordering, parallelism and cross-repository validation. Building
that service is outside the current scope.

## Review feedback

An independent local review checks the candidate before publication.
A separately configured GitHub reviewer may comment on a PR. The desired
follow-up is bounded and selective. Check each finding against the current
revision and the request, group related defects, fix substantiated in-scope
problems and explain disagreements or unresolved decisions. Verify every
revised patch. Stop when the budget is spent or no progress is possible.
A comment cannot expand the task or authorize a merge.

Handle later reviews asynchronously. A hosted review can arrive after the
worker exits. Recheck the author, head and authorization before acting on
a comment. Deduplicate events and account for earlier CI cycles. A trigger
that requires a ready PR would deadlock a draft waiting for review.

## Learn from actual work

When a test fails, distinguish a new defect from a broken baseline, missing
setup or an unavailable dependency. Compare with the base when useful.
Fix an in-scope cause and report it. For an unrelated problem, preserve the
diagnostic and tell the maintainer what would unblock the check. Avoid
repeating the same command under unchanged conditions without a reason.

A recurring setup failure might justify fixing a bootstrap command or adding
one line to the project's instructions. A recurring false approval calls for
a regression case. Keep durable improvements in reviewed code or guidance.
There is no need for a background process that continually searches for ways
to improve itself.

## How we will judge progress

Compare representative features with the engineer's usual workflow. Track
correctness, false approvals, human intervention and review time, elapsed
time and model usage. Count justified stops separately from avoidable ones.
A green build or a large number of PRs alone cannot establish value.

The immediate focus is a bounded feature with explicit acceptance criteria
and regression coverage. Bug fixes can follow. Informal intake and remote execution can wait.
Routine dependency updates can stay with existing automation.

## Deferred decision — draft PRs for test additions

Keep test edits local for human review, including runs with `--deliver`.
Revisit whether Smith may open a draft and run CI when the sole blocker
is a purely additive test change, every criterion has independent evidence,
the original suite is preserved, the added tests fail on base and pass
on the candidate, and independent review approves. The proposed draft
would stay a draft until a human evaluates the tests.

Use the [live Doctor result and unrelated setup control](../specs/012-replay-diagnostics/results.md)
when revisiting this decision. Both produced the same test outcomes.
A reviewer needs to check why the base failed. The proposal is deferred
and grants no new publication authority.
