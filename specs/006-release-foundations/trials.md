# Smith-first trial log · 2026-12-21

## Outcome

Four stories, five local runs, four assessment answers and one implementation
restart. No story reached autonomous completion. All four produced some useful
work. This is a feasibility sample on a single baseline. No release or workflow
was activated, and the initial planning commit included no candidate patches. See integration below.

| Story | First stop | Intervention | Final Smith result | Active time |
| --- | --- | --- | --- | ---: |
| [Version](stories/01-version.md) | Asked for readable repository files | Confirmed read access and populated the ignored active-feature pointer | Local checks passed. Reviewer uncertain, no trusted command assertion. | 116 s |
| [CI](stories/02-ci.md) | Asked whether jobs divide the gates | Confirmed partition and named offline scenarios. Then confirmed permission to inspect files. | Candidate retained. Policy gate on workflow changes. Review call failed. | 135 s |
| [Package](stories/03-package.md) | Changed protected .gitignore | Checked config and combined the version and packaging candidates separately | Needs human review, reviewer uncertain. | 85 s |
| [Release, first attempt](stories/04-release-initial.md) | Asked mid-implementation if missing dependencies were in scope | Could not resume an implementation question. Rewrote the prerequisite contract. | Needs review. No patch. | 39 s |
| [Release, retry](stories/04-release.md) | Asked if release work extends M4 | Confirmed new scope and existing main push trigger | Implementation call failed with partial files. | 88 s |

The two failed calls reported only `turn failed`. Their causes are unknown.
A fresh checkout had no `.specify/feature.json`. Its absence is observable but
does not establish why the assessor requested read access. The earlier M4
spec still describes the old scope. Implementation runs should carry the
approved M4.1 spec into each base before assessment.

## Independent observations

- **Version**. A separate local build printed `smith dev (unknown)` and a
  linker-injected build printed `smith v0.1.0 (abc1234)`. Both help flags
  listed the command. An extra argument returned 2.
- **CI**. actionlint 1.7.12 accepted the workflow. The candidate aggregate
  script passed a positive case, four non-success values at each of six
  positions and a missing argument. This does not prove hosted job behavior.
  The patch also edited the prior M4 spec. Keep that history intact.
- **Packaging**. In a separate disposable clone, combined the candidate CLI
  and tests with the proposed GoReleaser config. GoReleaser 2.20.6 first
  rejected the missing remote. Setting a placeholder GitHub origin with
  transports disabled allowed config validation and a no-publish snapshot.
  All four archive checksums matched. The Darwin arm64 binary reported the
  snapshot version and full local build SHA. Altering the exact named archive
  failed checksum validation. Other binaries were not executed.
- **Integration**. The packaging instructions used `smith --version`, which
  returned 2. The actual command `smith version` returned 0. The draft release
  workflow passed a bare version into its asset checker. Against the actual
  snapshot the checker failed without the leading v and passed with it.
  Correct both interfaces and add a combined test before promotion.
- **Release**. The partial workflow passed actionlint but would cancel an
  in-flight main release, used a floating action tag and lacked complete
  retry reconciliation. Do not activate it. Both CI and release edited the
  same workflow from the same base. Re-run release work after CI and packaging
  land instead of applying these two patches together.

## Reproduction and follow-up

Runner and clones used `cd1d789`, Go 1.27.5, Codex CLI 0.179.0, default
assignments and local headless runs. Initial clones had no remote. Verification
tools came from the existing pinned installation. The experiments used
temporary digest-checked tool downloads for external validation. The retained
patches were checked for applicability against the original base.
Record a new trial when the baseline changes. Keep reports private.

Prioritize version first. Reuse its candidate after review. Improve how Smith
discovers local instructions, avoid permission questions for read-only inspection,
report actionable failure categories, support a safe late clarification and
make independent command checks available. Treat policy review as expected.

## Integration on PR #7

The four original clones used cd1d789, the 004 pointer and matching copies of
all three .smith/bin tools (compared byte for byte). The integration checkout
uses the 006 pointer on the reviewed planning commit 4179826. Codex owns the
integration edits and draft PR. Historical spec edits from the candidates
were excluded. The version candidate passed make test with an additional
full-SHA linker test executed outside the checkout.

### Integrated rehearsal

The first three changes passed local verification and two no-publish snapshot
runs. Commit 5cf3784 produced four matching checksums, a native Darwin arm64
version with the full SHA, and a negative corruption test. The additional
acceptance listing prevents an empty selection. The hosted jobs cross-build
both targets on Ubuntu.

For T012 a disposable clone named its local branch main at 5cf3784, removed
the remote, copied the 006 pointer and identical tools, then ran the original
M4 runner on the unchanged corrected release story. After 36 seconds Smith
reported the prerequisites present but left the worktree clean. Verification
failed with no changes. No clarification, retry, delivery or remote authority.
This is the sixth trial, with zero autonomous completions. Repeat on actual
merged main when available. The integration below is manual.

[Verify 50865124298](https://github.com/Sagoito/smith/actions/runs/50865124298)
passed all six jobs and the aggregate on 5cf3784. An isolated stable rehearsal
used a local-only v0.1.0 tag in a disposable clone with Git transports disabled.
All checksums and the Darwin arm64 version passed. No tag was pushed.

The pinned action uses Release Please 17.3.0. Its Manifest API with fixture
history produced one 0.1.0 proposal for a feature, 0.1.1 for a subsequent
fix and none for a docs-only change. The initial-version setting applies
only without a previous version. The first proposal creates CHANGELOG.md.

Independent review reproduced a draft conflict on reruns with a new artifact
ID. The publisher now retrieves the original same-run bundle. The entry-point
regression exposed stale labels in the fake API, which now tracks label writes.
Offline tests cover conflicts, missing authority, incomplete checks, stale pushes,
interruption, duplicate events and label recovery. The main release path has
not run against a live private release.

Combined checks passed locally with make test, make verify, make snapshot,
actionlint 1.7.12 and the history fixture. Repository inspection found
read-only default permissions, bot PR creation disabled, main unprotected,
no release switch and no tags or releases. No settings changed. Activation
and live downloads remain open. See [recovery](../../docs/release.md).
