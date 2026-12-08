#!/usr/bin/env bash
# Usage: build-release.sh <version> <output dir>
# Asset names carry no version so install.sh can use GitHub's releases/latest/download redirect.
set -euo pipefail

version=$1
output=$2
targets=(linux/amd64 linux/arm64 darwin/amd64 darwin/arm64)

rm -rf "$output"
mkdir -p "$output"
staging=$(mktemp -d)
trap 'rm -rf "$staging"' EXIT

for target in "${targets[@]}"; do
  os=${target%/*}
  arch=${target#*/}
  mkdir -p "$staging/$os-$arch"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build \
    -trimpath \
    -ldflags "-s -w -X github.com/RevEngAI/cli/internal/cli.version=$version" \
    -o "$staging/$os-$arch/reveng" \
    ./cmd/reveng
  tar -czf "$output/reveng_${os}_${arch}.tar.gz" -C "$staging/$os-$arch" reveng
done

(cd "$output" && if command -v sha256sum >/dev/null; then sha256sum ./*.tar.gz; else shasum -a 256 ./*.tar.gz; fi) |
  sed 's| \./| |' >"$output/checksums.txt"
