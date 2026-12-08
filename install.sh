#!/usr/bin/env bash
# Installs the latest reveng CLI release on Linux, macOS, or Windows (Git Bash).
#
#   curl -fsSL https://raw.githubusercontent.com/RevEngAI/cli/main/install.sh | bash
#
# Environment:
#   REVENG_INSTALL_DIR  directory to install into
#                       (default: /usr/local/bin if writable, else ~/.local/bin; ~/bin on Windows)
set -euo pipefail

download_url="https://github.com/RevEngAI/cli/releases/latest/download"
workdir=""

fail() {
  echo "reveng install: $*" >&2
  exit 1
}

detect_os() {
  case "$(uname -s)" in
    Linux) echo linux ;;
    Darwin) echo darwin ;;
    MINGW* | MSYS* | CYGWIN*) echo windows ;;
    *) fail "unsupported operating system $(uname -s); supported: Linux, macOS, Windows" ;;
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
  if [ "$1" = windows ]; then
    echo "$HOME/bin"
  elif [ -w /usr/local/bin ]; then
    echo /usr/local/bin
  else
    echo "$HOME/.local/bin"
  fi
}

extract() {
  local archive=$1 destination=$2
  case "$archive" in
    *.tar.gz) tar -xzf "$archive" -C "$destination" ;;
    *.zip)
      if command -v unzip >/dev/null; then
        unzip -q "$archive" -d "$destination"
      else
        powershell.exe -NoProfile -Command "Expand-Archive -Force '$(cygpath -w "$archive")' '$(cygpath -w "$destination")'"
      fi
      ;;
  esac
}

# Wrapped in a function so a partially downloaded script never runs.
main() {
  command -v curl >/dev/null || fail "curl is required"

  local os arch asset binary install_dir expected actual
  os=$(detect_os)
  arch=$(detect_arch)
  if [ "$os" = windows ]; then
    asset="reveng_${os}_${arch}.zip"
    binary=reveng.exe
  else
    asset="reveng_${os}_${arch}.tar.gz"
    binary=reveng
  fi
  install_dir=${REVENG_INSTALL_DIR:-$(default_install_dir "$os")}

  workdir=$(mktemp -d)
  trap 'rm -rf "$workdir"' EXIT

  echo "Downloading $asset..."
  curl -fsSL -o "$workdir/$asset" "$download_url/$asset" || fail "downloading $download_url/$asset failed"
  curl -fsSL -o "$workdir/checksums.txt" "$download_url/checksums.txt" || fail "downloading checksums failed"

  expected=$(awk -v asset="$asset" '$2 == asset { print $1 }' "$workdir/checksums.txt")
  [ -n "$expected" ] || fail "no checksum for $asset"
  actual=$(sha256 "$workdir/$asset")
  [ "$expected" = "$actual" ] || fail "checksum mismatch for $asset"

  extract "$workdir/$asset" "$workdir"
  mkdir -p "$install_dir"
  install -m 0755 "$workdir/$binary" "$install_dir/$binary"

  echo "Installed $("$install_dir/$binary" --version) to $install_dir/$binary"
  case ":$PATH:" in
    *":$install_dir:"*) ;;
    *) echo "Add $install_dir to your PATH to run reveng." ;;
  esac
  echo "Run 'reveng login' to get started."
}

main "$@"
