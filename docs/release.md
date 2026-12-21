# Local release rehearsal

Use GoReleaser v2.20.6 and the Go version in `go.mod`, from the
repository root. With the tools already available, run:

```sh
goreleaser check
bash scripts/package.sh snapshot
```

Snapshot mode skips publication and does not require a Git tag or release
credentials. `--clean` removes previous output from the ignored `dist/`
directory. A private release uses the same build and archive configuration,
with a `v`-prefixed semantic version tag in place of the snapshot version.

## Check the release files

In `dist/`, expect exactly four `smith_vVERSION_OS_ARCH.tar.gz` archives,
one for each combination of `linux` and `darwin` with `amd64` and `arm64`,
and a `SHA256SUMS` manifest. GoReleaser also writes local build metadata
and intermediate binaries. Check the archive matrix and checksums from
`dist/`:

```sh
cd dist
version=$(basename smith_v*_linux_amd64.tar.gz _linux_amd64.tar.gz)
test "$(find . -maxdepth 1 -name '*.tar.gz' | wc -l | tr -d ' ')" = 4 || exit 1
for os in linux darwin; do
  for arch in amd64 arm64; do
    archive="${version}_${os}_${arch}.tar.gz"
    test -f "$archive" || exit 1
    tar -tzf "$archive" | grep -x smith || exit 1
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
