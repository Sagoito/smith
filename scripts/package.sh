#!/usr/bin/env bash
set -euo pipefail
revision=$(git rev-parse HEAD)
goreleaser check
if [[ $1 == snapshot ]]; then
    goreleaser release --snapshot --clean --skip=publish
    set -- dist/smith_*_linux_amd64.tar.gz
    version=${1#dist/smith_}
    version=${version%_linux_amd64.tar.gz}
    [[ $version == v*-SNAPSHOT-* ]]
else
    version=$1
    [[ $version =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
    if ! git show-ref --verify --quiet "refs/tags/$version"; then
        git tag "$version" "$revision"
    fi
    test "$(git rev-parse "refs/tags/$version^{commit}")" = "$revision"
    goreleaser release --clean --skip=publish
fi
bash scripts/check-release-assets.sh "$version" "$revision" dist
if [[ $version == *-SNAPSHOT-* ]]; then
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    cp dist/*.tar.gz dist/SHA256SUMS "$tmp"
    printf x >> "$tmp/smith_${version}_linux_amd64.tar.gz"
    if (cd "$tmp" && shasum -a 256 -c SHA256SUMS >/dev/null 2>&1); then
        echo 'Corrupt archive passed checksum verification' >&2
        exit 1
    fi
fi
