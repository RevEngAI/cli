#!/usr/bin/env bash
# Usage: build-release.sh <version> <goos> <goarch> <output dir>
# Asset names carry no version so install.sh can use GitHub's releases/latest/download redirect.
set -euo pipefail

version=$1
goos=$2
goarch=$3
output=$4

binary=reveng
[ "$goos" = windows ] && binary=reveng.exe

staging=$(mktemp -d)
trap 'rm -rf "$staging"' EXIT
mkdir -p "$output"

CGO_ENABLED=0 GOOS=$goos GOARCH=$goarch go build \
  -trimpath \
  -ldflags "-s -w -X github.com/RevEngAI/cli/internal/cli.version=$version" \
  -o "$staging/$binary" \
  ./cmd/reveng

if [ "$goos" = windows ]; then
  (cd "$staging" && zip -q "reveng_${goos}_${goarch}.zip" "$binary")
  mv "$staging/reveng_${goos}_${goarch}.zip" "$output/"
else
  tar -czf "$output/reveng_${goos}_${goarch}.tar.gz" -C "$staging" "$binary"
fi
