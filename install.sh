#!/usr/bin/env bash
# Installs the reveng CLI from GitHub releases.
#
#   curl -fsSL https://raw.githubusercontent.com/RevEngAI/cli/main/install.sh | bash
#
# Environment:
#   REVENG_VERSION      release tag to install, e.g. v0.2.0 (default: latest)
#   REVENG_INSTALL_DIR  directory to install into (default: /usr/local/bin if writable, else ~/.local/bin)
set -euo pipefail

repository="RevEngAI/cli"
workdir=""

fail() {
  echo "reveng install: $*" >&2
  exit 1
}

detect_os() {
  case "$(uname -s)" in
    Linux) echo linux ;;
    Darwin) echo darwin ;;
    *) fail "unsupported operating system $(uname -s); supported: Linux, macOS" ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64 | amd64) echo amd64 ;;
    arm64 | aarch64) echo arm64 ;;
    *) fail "unsupported architecture $(uname -m); supported: x86_64, arm64" ;;
  esac
}

sha256() {
  if command -v sha256sum >/dev/null; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

default_install_dir() {
  if [ -w /usr/local/bin ]; then
    echo /usr/local/bin
  else
    echo "$HOME/.local/bin"
  fi
}

# Wrapped in a function so a partially downloaded script never runs.
main() {
  command -v curl >/dev/null || fail "curl is required"
  command -v tar >/dev/null || fail "tar is required"

  local os arch asset base_url install_dir expected actual
  os=$(detect_os)
  arch=$(detect_arch)
  asset="reveng_${os}_${arch}.tar.gz"
  if [ -n "${REVENG_VERSION:-}" ]; then
    base_url="https://github.com/$repository/releases/download/$REVENG_VERSION"
  else
    base_url="https://github.com/$repository/releases/latest/download"
  fi
  install_dir=${REVENG_INSTALL_DIR:-$(default_install_dir)}

  workdir=$(mktemp -d)
  trap 'rm -rf "$workdir"' EXIT

  echo "Downloading $asset..."
  curl -fsSL -o "$workdir/$asset" "$base_url/$asset" || fail "downloading $base_url/$asset failed"
  curl -fsSL -o "$workdir/checksums.txt" "$base_url/checksums.txt" || fail "downloading checksums failed"

  expected=$(awk -v asset="$asset" '$2 == asset { print $1 }' "$workdir/checksums.txt")
  [ -n "$expected" ] || fail "no checksum for $asset"
  actual=$(sha256 "$workdir/$asset")
  [ "$expected" = "$actual" ] || fail "checksum mismatch for $asset"

  tar -xzf "$workdir/$asset" -C "$workdir"
  mkdir -p "$install_dir"
  install -m 0755 "$workdir/reveng" "$install_dir/reveng"

  echo "Installed $("$install_dir/reveng" --version) to $install_dir/reveng"
  case ":$PATH:" in
    *":$install_dir:"*) ;;
    *) echo "Add $install_dir to your PATH to run reveng." ;;
  esac
  echo "Run 'reveng login' to get started."
}

main "$@"
