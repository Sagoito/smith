# M4.1 implementation plan

**Scope** Smith on private main at `cd1d789`. Feature 006 is M4.1 because
005 already belongs to the separate M5 proposal. [Spec](spec.md) ·
[Evidence](trials.md) · [Research](research.md) · [Contract](contracts/delivery.md)

## Summary

Deliver four independently reviewable changes. Start with version identification
and the CI split in parallel. Rehearse packaging against the version change.
Implement publication only after the combined candidate passes the complete
local and remote gates. The release PR merge remains a human action.

## Technical context and project structure

- **US1** Update `main.go`, `main_test.go`, usage and README. Use the existing
  dispatch style and standard library. Test default and injected builds, help,
  arguments and offline behavior. Retain the M4 executable until a verified
  replacement is available.
- **US2** Split `Makefile` into independently runnable leaves and per-tool
  installers. Keep `make test` as the entire offline suite. Use one shared
  selection for TestRun, TestResume and TestDelivery and its complement for
  race tests. Assert the three acceptance entry points exist. A no-match
  test invocation can exit successfully. Keep opt-in model tests excluded.
  Keep `make verify` self-contained with the original BIN and VULNDB overrides,
  pinned tools, offline sandbox and trusted Makefile copy. Update neither the
  original M4 spec nor its completion policy to accommodate the change.
- **US2** Run the leaves in six independent jobs in `.github/workflows/verify.yml`.
  Cross-compile both architectures per OS with CGO disabled. An Ubuntu worker
  can build both targets. Report cross-builds separately from native execution.
  Pin actions by reviewed commit. Preserve existing checkout credential restrictions.
  Check aggregation directly without running an untrusted script with write access.
- **US3** Add `.goreleaser.yaml` and `docs/release.md`. Use an isolated output
  directory. Test the four archives, native version, clean rebuild and a corrupt
  download. Validate release tooling in CI without introducing a network install
  inside Smith's sandbox. Review any new release configuration as a policy file.
  Explicitly cover it in `internal/run/baseline.go` and its tests before activation.
- **US4** Add release configuration, manifest, changelog and separate downstream
  proposal and publication jobs. Package without write credentials. Only the
  main-only proposal and publisher jobs receive scoped writes. Use the
  [release state rules](data-model.md). Require a second full rehearsal with
  the combined changes. Exercise credential and failure paths before enabling.

## Smith-first workflow

Each change starts as a [story](stories/). Use the pinned prior runner in a
clean disposable clone, preserve the candidate, then review the diff including
untracked files. Attach missing evidence independently. Integrate useful
changes on a fresh branch only after review. Explicitly record manual edits,
restarts and the PR owner. Rerun dependent stories with the predecessor commit
present. Avoid asking Smith to infer an unmerged contract from another branch.
No live model calls in mandatory PR checks.

## Constitution check

Original stories and intervention decisions are recorded. Keep the same
mandatory gates locally and in CI. The candidate cannot approve its own policy
or supply the publishing token. Human owners decide on settings, merges and
exception recovery. Missing permissions leave releases off. Check again before
activation that all release-affecting paths are protected, no PR has publishing
authority and no candidate has weakened original tests.

## Complexity and boundaries

Keep the Go CLI dependency-free. Use two release tools for proposal generation
and packaging. No scheduler, container registry or additional release service.
Enforced branch protection is a separate repository decision. Until then a
contributor with direct write access can bypass a review convention. Do not
claim enforcement or enable automatic publishing without owner acceptance.
