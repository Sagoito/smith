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

## Publish verified main pushes

The public `Sagoito/smith` repository publishes each successful push to
`main` when `RELEASE_ENABLED` is `true`. Remove the variable to disable
publication on subsequent runs. Review workflow changes before merging.
The main workflow queues up to 100 pending runs. Pull requests run Verify
with read-only access and cannot publish.

The planner requires all seven successful Verify jobs on the same push
and attempt. The version is `v0.1.N`, where N is the number of commits
reachable from that revision in a full checkout. This increases with
each fast-forward of main and stays fixed on retries. The existing
`v0.1.0` draft is separate.

The read-only package job builds the four archives and checksums. The
publisher checks the revision is still in main history, validates the
bundle and creates a tag and draft for that exact SHA. It verifies all
five remote asset digests before publishing. The release links to the
source commit. A delayed run cannot replace a newer build as latest.

## Recover a stopped run

Inspect the Verify run, attempt, SHA, tag and draft. For a transient
failure, rerun all jobs in the same run so all seven successes belong
to one attempt, even if only publication failed. A draft
records the original artifact ID and retains matching uploads.

Stop if the revision is outside main, the bundle expired, permissions
are missing or a tag, asset or release conflicts. Preserve the draft
for inspection. Never move a tag or replace an upload to unblock a retry.
If a later push changes workflow files, GitHub may require workflow
write permission to release an older revision. Keep the token scoped
and inspect the failed run.

## Public download check

From a clean checkout of the tagged revision, download the latest build
and check the four archives and native binary.

```sh
tag=$(gh release view --json tagName --jq .tagName)
sha=$(git rev-parse "refs/tags/$tag^{commit}")
downloads=$(mktemp -d)
gh release download "$tag" --dir "$downloads"
bash scripts/check-release-assets.sh "$tag" "$sha" "$downloads"
```
