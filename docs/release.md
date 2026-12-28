# Local release rehearsal

Use GoReleaser v2.20.6 and the Go version in `go.mod`, from the
repository root. With the tools already available, run:

```sh
make snapshot
```

The packaging script runs `goreleaser check` before building. Snapshot mode
skips publication and does not require a Git tag or release
credentials. `--clean` removes previous output from the ignored `dist/`
directory. A public release uses the same build and archive configuration,
with a `v`-prefixed semantic version tag in place of the snapshot version.

## Check the release files

In `dist/`, expect exactly four `smith_vVERSION_OS_ARCH.tar.gz` archives,
one for each combination of `linux` and `darwin` with `amd64` and `arm64`,
and a `SHA256SUMS` manifest. GoReleaser also writes local build metadata
and intermediate binaries. Each archive contains the `smith` binary, `LICENSE`,
and `NOTICE`. The release verifier checks the packaged license and notices
against the checkout. Before publishing, confirm the release also provides
the corresponding source for the exact tagged revision. Refresh `NOTICE`
when Go, the linked dependencies, or the checked-in Spec Kit files change.

Check the archive matrix and checksums from `dist/`.

```sh
cd dist
version=$(basename smith_v*_linux_amd64.tar.gz _linux_amd64.tar.gz)
test "$(find . -maxdepth 1 -name '*.tar.gz' | wc -l | tr -d ' ')" = 4 || exit 1
for os in linux darwin; do
  for arch in amd64 arm64; do
    archive="${version}_${os}_${arch}.tar.gz"
    test -f "$archive" || exit 1
    test "$(tar -tzf "$archive" | LC_ALL=C sort)" = "$(printf '%s\n' LICENSE NOTICE smith)" || exit 1
    test "$(awk -v name="$archive" '$2 == name {n++} END {print n+0}' SHA256SUMS)" = 1 || exit 1
  done
done
test "$(wc -l < SHA256SUMS | tr -d ' ')" = 4 || exit 1
shasum -a 256 -c SHA256SUMS
```

On Linux, `sha256sum -c SHA256SUMS` is an alternative to `shasum`.
Every archive must pass. Run these checks again after each rehearsal.

## Native version smoke test

Still in `dist/`, extract the archive matching the host into a temporary
folder and run its CLI:

```sh
case $(uname -s) in Linux) os=linux;; Darwin) os=darwin;; *) exit 1;; esac
case $(uname -m) in x86_64) arch=amd64;; arm64|aarch64) arch=arm64;; *) exit 1;; esac
smoke=$(mktemp -d)
tar -xzf "${version}_${os}_${arch}.tar.gz" -C "$smoke"
"$smoke/smith" version
git rev-parse HEAD
```

Expect the version in the archive name (including the leading `v`) and
the full SHA printed by Git. The script runs this check on the native
archive and appends a byte to a temporary copy of the Linux amd64 archive
to check that verification fails. Run again to check a clean rebuild.
Other architectures require matching hosts or emulation for execution.

## Rehearse the workflow

Use `make test` and `make verify` with Python 3 and the [contributor tools](../CONTRIBUTING.md#development-setup).
`make release-test` isolates the offline GitHub fixtures. `make snapshot`
runs the same additional rehearsal as the Linux CI job. Preinstall GoReleaser
outside the Smith sandbox. No model or GitHub token is needed for these steps.

To test proposal generation using the library version in the pinned action,
install it outside the checkout. The fixture uses synthetic commits and a
fake repository. It checks the initial feature, following fix and docs-only case.

```sh
tools=$(mktemp -d)
npm install --prefix "$tools" --no-audit --ignore-scripts release-please@17.3.0
NODE_PATH="$tools/node_modules" node testdata/release/history.cjs
```

## Activation requires an owner decision

Only the public `Sagoito/smith` repository can publish. Review branch
protection and require trusted changes to the workflow, release scripts and
manifest. Without protection a direct writer can bypass the review convention.
The built-in token needs permission to create PRs. The repository setting
also permits approvals, which this workflow never performs. Review that tradeoff
before enabling it. An alternative bot identity requires a separate code review.

Only after approval, an owner can set the repository variable `RELEASE_ENABLED`
to `true`. Remove the variable to disable subsequent runs. Inspect active runs
and any partial draft before making further changes. No tag-triggered follow-up
workflow is required.

1. Squash eligible work with a conventional title such as `feat: identify builds`.
   After Verify passes on main, Release Please opens or updates the proposal.
   Approve any pending bot workflow runs and check the six jobs plus `verify`.
2. Review the bot, branch, version and generated CHANGELOG.md. The first
   proposal should be 0.1.0. Only the changelog and root manifest may change.
   A human merges it. Keep main still until the push workflow finishes.
3. The read-only package job builds the verified SHA using a local tag.
   The publisher checks the public repository, main tip, human merge, tag,
   notes and remote asset digests. It publishes the release
   only after all five uploads match. It adds
   `autorelease: tagged` and removes `autorelease: pending`.

## Recover a stopped run

Inspect the exact Verify run, attempt, release PR, main SHA, tag target and
draft. For temporary failures with unchanged main, rerun failed jobs in that
same run. If a verification job failed, rerun **all** jobs together so all
seven results belong to one attempt. A draft records the original artifact
ID. Even a full rerun uses that original bundle from the same run. Matching
uploads are retained. Completed releases with identical bytes need no writes
except outstanding label updates.

Stop if main advanced, the bundle expired, permissions are missing, the tag
is annotated or points elsewhere, or any asset, note or identity conflicts.
Preserve the draft and have the owner inspect it. Never move a tag, replace
an upload, delete a draft or clear a pending label just to unblock a retry.

## Public download check

After a human-approved release, use a read-only checkout.
Set `tag` to the reviewed version and `sha` to the full verified merge commit.

```sh
downloads=$(mktemp -d)
gh release download "$tag" --dir "$downloads"
bash scripts/check-release-assets.sh "$tag" "$sha" "$downloads"
```

Record the release URL, verified commit and native platform here. No live
release has been tested yet.
