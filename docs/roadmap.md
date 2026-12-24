# Smith roadmap

An engineer assigns a change with acceptance criteria. Smith returns a draft
pull request with evidence, or explains what stopped the work and how to
continue. A human reviews and merges. Only an explicit request starts work
or delegates a revision.

## How teams will run Smith

A repository supplies `smith.yaml` and a GitHub Actions workflow. The workflow
runs the same Go binary as the local CLI on a hosted or self-hosted runner.
The daemon stays optional. Target GitHub.com and Enterprise Cloud first.

Before the first model call, Smith checks authorization and capacity, prepares
the workspace and runs the required baseline from the trusted base revision.
A failure stops the run and identifies the next action. The agent investigates
the code and writes the change. Go controls mandatory checks, retries, review
and publication. Agents receive focused diagnostics. Raw logs remain private.

If a required service fails after implementation, preserve useful changes.
Publish a blocked draft only when safe and authorized. Identify every missing
check. A retry on a new runner must reconcile prior writes before publishing.

## Milestones

GitHub tracks individual assignments and completion criteria. These milestones
replace the early prototype numbering used in historical evaluations.

| Milestone | Demonstration |
| --- | --- |
| [1. Foundation](https://github.com/Sagoito/smith/milestone/1) | Follow the quickstart in a clean checkout. Rehearse an authorized documentation assignment. |
| [2. Repository onboarding](https://github.com/Sagoito/smith/milestone/2) | Break a prerequisite and confirm zero model calls. Restore it and run the configured checks. |
| [3. Execution](https://github.com/Sagoito/smith/milestone/3) | Run one assignment without a daemon. Interrupt delivery and retry without duplicate writes. |
| [4. Verification](https://github.com/Sagoito/smith/milestone/4) | Deliver a feature with regression tests and evidence for each criterion. Catch a misleading test. |
| [5. GitHub Action](https://github.com/Sagoito/smith/milestone/5) | Delegate by label, follow CI and explicitly request a revision on the same PR. |
| [6. Isolation](https://github.com/Sagoito/smith/milestone/6) | Deny direct internet, unrelated files and production credentials inside the workspace. Expose only approved tools. |
| [7. Portability](https://github.com/Sagoito/smith/milestone/7) | Run the same binary on Smith, another Go project and a different toolchain. |
| [8. Production maturity](https://github.com/Sagoito/smith/milestone/8) | Exercise concurrency limits and cancellation. Measure false approvals, human rework, time and cost. |

Keep early trials on trusted assignments. Validate isolation before accepting
untrusted work. Add other intake sources through the same assignment format
when teams need them.
