#!/usr/bin/env bash
# Validate locally built files. Never execute an archive in a publisher job.
set -euo pipefail
version=$1
revision=$2
source_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$3"
expected=()
for os in linux darwin; do
  for arch in amd64 arm64; do
    archive="smith_${version}_${os}_${arch}.tar.gz"
    expected+=("$archive")
    test "$(tar -tzf "$archive" | LC_ALL=C sort)" = "$(printf '%s\n' LICENSE NOTICE smith)"
    for file in LICENSE NOTICE; do
      tar -xzOf "$archive" "$file" | cmp - "$source_dir/$file"
    done
  done
done
diff <(printf '%s\n' "${expected[@]}" | sort) <(printf '%s\n' *.tar.gz | sort)
diff <(printf '%s\n' "${expected[@]}" | sort) <(awk '{print $2}' SHA256SUMS | sort)
test "$(grep -Ec '^[0-9a-f]{64}  smith_[a-zA-Z0-9._-]+\.tar\.gz$' SHA256SUMS)" = 4
shasum -a 256 -c SHA256SUMS
case $(uname -s) in Linux) os=linux;; Darwin) os=darwin;; *) exit 1;; esac
case $(uname -m) in x86_64) arch=amd64;; arm64|aarch64) arch=arm64;; *) exit 1;; esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tar -xzf "smith_${version}_${os}_${arch}.tar.gz" -C "$tmp"
test "$("$tmp/smith" version)" = "smith $version ($revision)"
