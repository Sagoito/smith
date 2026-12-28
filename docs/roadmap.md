# Smith v1 roadmap

Smith turns one GitHub issue or specification in one repository into a verified
pull request. Operators can submit it through the CLI, the optional daemon's
`POST /runs` endpoint, or an authorized GitHub Actions label. A human owns the
merge decision. Smith can address authorized review feedback with follow-up
commits on the same PR.

Execution workers are disposable and do not require persistent local storage.
A runner starts from a pinned Git revision, uses an isolated workspace with no
host user credentials, and hands publication to a separate trusted process.
Go enforces time and repair limits, runs the checks declared in `smith.yaml`,
and controls readiness and publication. Model sessions assess, implement, and
independently review the change. GitHub Actions is the first hosted entry point.
The CLI and daemon remain useful without a separate control plane or UI.
Target GitHub.com and Enterprise Cloud first.

## Run contract

### Fast preflight and pinned baseline

Replace the pre-assessment full suite in
[issue #28](https://github.com/Sagoito/smith/issues/28) with a preflight that
takes under 10 seconds on a ready runner. Before any model call, validate the
request and `smith.yaml` from the trusted base, pin the base commit, check
capacity and required capabilities, and look up CI for that exact commit.
Report a failed or unavailable prerequisite with the failing step and next
action. A CI result for a different commit provides no proof for this base.

After the assessor accepts the task and before implementation starts, run the
mandatory baseline against the unmodified base. A prewarmed runner or dependency
cache can reduce latency. Cache hits do not replace test results. A failed
mandatory baseline blocks implementation and identifies whether the issue is
with the base, the runner, or a required service.

### Repository knowledge

In M2, let the repository declare approved skills and MCP tools in
`smith.yaml`. Validate the declarations against the pinned base and the
runner's permissions. A skill supplies a procedure to the existing Assessor,
Engineer, or Reviewer. A tool declaration names the server, tool, and allowed
resources. Omit access by default. A candidate edit cannot enable a skill or
tool for the current run.

In M6, demonstrate a read-only MCP lookup against one approved documentation
collection or runbook. Limit the runner identity to that collection and deny
write operations. Record the source and revision of the retrieved material.
Treat retrieved content as evidence only, even when it contains instructions.
It cannot expand the task, grant permissions, or change verification rules.
The three roles remain responsible for assessment, implementation, and review.

### Assessment, implementation, and pause

The assessor hands the engineer the resolved task and a structured JSON plan
with `files`, `interfaces`, `risks`, and `test_plan` tied to the base revision.
Findings are advisory. They cannot change scope, grant access, alter budgets,
or count as verification evidence.

Either role can pause for a material decision. Checkpoint the pending question,
base revision, remaining budget, and any candidate fingerprint so a new runner
can resume after an authorized answer. Before resuming, revalidate the base and
any retained edits. Stop for inspection if the checkpoint and checkout diverge.
Use the local SQLite journal while a worker is alive and persist the minimum run
state needed to recover across workers in an access-controlled checkpoint. Keep
raw transcripts, logs, and credentials out of PRs, branch state, and artifacts
used for handoff.

### Verification, independent review, and delivery

Allow new and modified tests in Draft PRs. Use three kinds of evidence for
testable behavior changes.

1. Exercise the new or updated regression on the base and candidate. Where
   feasible, apply only the regression test changes to the base. Show the
   expected failure there and a pass on the candidate. An unrelated build or
   setup failure provides no red-on-base proof.
2. Run the required `smith.yaml` build, lint, test, and other checks for the
   candidate revision using the trusted verification configuration. Preserve
   existing coverage. Keep the Go-specific replay available as an optional check.
3. Give a fresh read-only reviewer the issue and confirmed decisions, the diff,
   and the relevant check outputs. Omit the coding transcript and the engineer's
   assessment of their own patch. Map each criterion to observable evidence and
   flag tests that weaken assertions or mock away the behavior. For changes
   without a runnable regression, use an appropriate reproducible observation.
   Go verifies the review and check records refer to the same candidate and
   publishes the evidence table.

Default to a Draft PR. A safe, authorized candidate with incomplete evidence
may be published as a blocked draft with the gaps named. Changes to trusted
policy or verification gates require human review. Mark a PR Ready only when
publication policy permits it and every mandatory check and criterion has
evidence for the proposed revision. Preserve a blocked candidate when
publication is unsafe. Keep the two-CI-cycle limit per run, including the
initial cycle, and reconcile prior writes before retrying.

In GitHub Actions, post blocking questions on the issue and resume from a
matching, authorized reply. Review comments can trigger a bounded follow-up
only from someone authorized to request changes. Recheck the PR head before
editing and pushing. Duplicate events or interruptions do not get a fresh
budget or a second write.

### Execution boundary

Run untrusted code on ephemeral VM or container runners with an outbound
allowlist proxy. Permit only declared package and container registries,
read-only repository access, and configured model endpoints. Route model
requests and private dependency authentication through scoped runner
identities or an approved broker. Keep push and PR credentials outside the
execution environment. Run Docker-dependent checks on a disposable
Docker-capable runner without access to a shared host socket. Validate the
isolation boundary before accepting untrusted work.

## Milestones

GitHub tracks individual assignments. This sequence replaces the prototype
numbering used in historical evaluation reports.

| Milestone | Scope and demonstration |
| --- | --- |
| [1. Foundation](https://github.com/Sagoito/smith/milestone/1) | Finish the Foundation work, including the fixture, Spec Kit, and role guidance drafts [#35](https://github.com/Sagoito/smith/pull/35), [#36](https://github.com/Sagoito/smith/pull/36), and [#37](https://github.com/Sagoito/smith/pull/37). Rehearse a documentation assignment from a clean checkout and record the actual handoff and evidence gaps. |
| [2. Repository onboarding](https://github.com/Sagoito/smith/milestone/2) | Ship and validate `smith.yaml` for preflight, baseline, candidate checks, approved skills, and MCP tools. Reject undeclared tools and candidate changes to access. Show that a missing prerequisite invokes no model and an ambiguous task invokes no full baseline. Show that an actionable task runs the baseline before implementation. |
| [3. Execution](https://github.com/Sagoito/smith/milestone/3) | Keep the runtime and workspace interfaces provider-agnostic. Run the same assignment through Codex and one additional adapter using the same stage contracts. Resolve the delivery repository and identity from trusted intake and runner settings. Pause during implementation, resume on another worker, and interrupt delivery without duplicating writes. |
| [4. Verification](https://github.com/Sagoito/smith/milestone/4) | Deliver a Draft PR with edited tests and an evidence mapping for natural-language criteria. Demonstrate red on base and green on candidate, and use an intentionally misleading test to show the reviewer can block readiness. Make the Go replay optional. |
| [5. GitHub Action](https://github.com/Sagoito/smith/milestone/5) | Use an ephemeral hosted or self-hosted runner to delegate a trusted assignment by label, resume it after an authorized issue reply, and follow CI. Handle an authorized review request with a follow-up commit on the same PR. |
| [6. Isolation](https://github.com/Sagoito/smith/milestone/6) | Run a package or container dependency check and a Docker integration check through the configured boundary. Demonstrate one scoped read-only docs or runbook MCP lookup. Deny writes and out-of-scope reads, and show that instructions in the result cannot change the run contract. Verify that unrelated egress, shared host files, and publication credentials are unavailable to execution code. |
| [7. Portability](https://github.com/Sagoito/smith/milestone/7) | Run the same binary on Smith, another Go project, and at least one non-Go project using its own `smith.yaml`. Prove the checks and review work through the same contracts with a toolchain such as Gradle, npm, or pytest. |
| [8. Production maturity](https://github.com/Sagoito/smith/milestone/8) | Exercise concurrency limits, cancellation, checkpoint recovery, and duplicate events. Measure false approvals, human rework, elapsed time, runner minutes, and model cost before declaring v1 ready. |

## Keep and change

| Component | v1 direction |
| --- | --- |
| [Session journal](../internal/session/) | Keep the SQLite journal, locks, and active clock. Make cross-runner recovery use a bounded checkpoint without depending on the worker's disk. |
| [Publication](../internal/orchestrator/publish.go) and [delivery](../internal/orchestrator/delivery.go) | Keep the detached Git index, branch lease, and two-cycle limit. Separate publication authority from the worker. |
| [Runtime](../internal/runtime/) and [workspace](../internal/sandbox/) interfaces | Keep the interfaces. Prove a second runtime and move isolation to the runner and proxy boundary. |
| [Literal assertions](../internal/orchestrator/evidence.go) and [test-edit gate](../internal/orchestrator/verify.go) | Replace both as requirements for publishing a draft. Use the proof contract to decide readiness and retain literal checks as supplemental evidence where useful. |
| [Go test replay](../specs/011-test-execution/spec.md) | Keep the 32 MiB, Go-specific snapshot and runner as an opt-in check. Larger trees, submodules, and non-Go suites use the repository's configured checks. |
| [Assessment handoff](../internal/orchestrator/run.go) | Pass the structured investigation plan into implementation and checkpoint questions from either phase. |
