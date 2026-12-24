# M4.1 decisions and dependencies

## Baseline

At `cd1d789` the [workflow](../../.github/workflows/verify.yml) runs a single
Ubuntu job on PRs and main pushes. [Smith](../../internal/orchestrator/ci.go) looks for
a successful job named `verify` in the attempt for the matching PR head.
[Make](../../Makefile) is the local gate. The [snapshot](../../internal/sandbox/worktree/baseline.go)
copies the Makefile and installed tools, not arbitrary dependencies of the Makefile.

Read-only GitHub checks on 2026-12-21 returned a private repository, unprotected
main, no tags or releases, read-only default workflow permissions and
`can_approve_pull_request_reviews=false`. No settings were changed.
The aggregate gates Smith readiness. The repository currently does not enforce
it against direct merges. Keep this distinction explicit.

## Decisions

1. **One Verify workflow with parallel jobs.** Separate workflows would require
   Smith to discover and correlate several runs. Preserve the existing filename
   and job identity. GitHub [skips dependent jobs by default](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax#jobsjob_idneeds).
   Always evaluate the aggregate and require six explicit successes. Keep
   release jobs downstream of it and restricted to main pushes.
2. **Version injection.** Use two initialized string variables in the root
   package. Link them with [Go's -X option](https://pkg.go.dev/cmd/link).
   Avoid dependence on a Git checkout at runtime. Use a single v-prefixed
   tag for the CLI and archive names. The manifest stores bare SemVer.
3. **Release Please manages proposals only.** Use its [manifest mode and
   skip-github-release](https://github.com/googleapis/release-please-action#action-inputs)
   to separate the proposal from publishing. A reviewed release merge is the
   release decision. Releasing every successful feature merge would remove that
   decision and generate versions for incidental changes. Use conventional
   squash titles for future changes. Test the first release and a following fix
   with a fixture history. Set the first target explicitly to 0.1.0, bound the
   initial history, and remove any one-time override after bootstrap.
4. **Repository token first, with a precondition.** The current repository
   setting blocks automatic PR creation with the built-in token. An owner
   must decide whether to [allow Actions to create PRs](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository#preventing-github-actions-from-creating-or-approving-pull-requests).
   Keep automation disabled meanwhile. Never approve or merge through the bot.
   [GitHub event rules](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow)
   mean bot PR checks may require approval and a workflow-created tag does not
   reliably start another workflow. If unattended bot PR checks are required,
   consider a dedicated GitHub App installation token instead of a personal token.
5. **Build before remote publication.** Use [GoReleaser](https://goreleaser.com/customization/builds/)
   v2 with publishing disabled, a local tag on the verified SHA for stable builds,
   and [snapshot mode](https://goreleaser.com/customization/snapshots/) for rehearsals.
   Publish validated files only. Confirm all assets before closing the draft.
   After success reconcile the release PR labels because [pending labels can
   block subsequent proposals](https://github.com/googleapis/release-please#step-2-ensure-no-autorelease-pending-or-autorelease-triggered-label-in-an-old-pr).
   Never cancel a publisher midway to make room for a newer push.

See the [Smith trials](trials.md) for experiments, incompatible assumptions and
limits. The draft now implements the workflow. Repository settings remain unchanged.
