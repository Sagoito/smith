#!/usr/bin/env bash
# Only used on Linux x86_64 hosted runners.
set -euo pipefail
cd "$RUNNER_TEMP"
curl -fsSL https://github.com/goreleaser/goreleaser/releases/download/v2.20.6/goreleaser_Linux_x86_64.tar.gz -o release.tar.gz
echo '73322553fcadde34cb79b8f889d97f08065d9eb33d54aa99a14500fd3c3def02  release.tar.gz' | sha256sum -c -
tar -xzf release.tar.gz goreleaser
echo "$RUNNER_TEMP" >> "$GITHUB_PATH"
