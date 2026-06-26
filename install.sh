#!/usr/bin/env bash
# safe-git one-command installer (Linux / macOS).
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/0rionix/safe-git/main/install.sh | bash
#
# Options (env vars):
#   VERSION   specific version/tag (default: latest release)
#   BINDIR    install directory (default: $HOME/.local/bin, or /usr/local/bin if writable)
#   REPO      github owner/repo (default: 0rionix/safe-git)
#
# Prefers a prebuilt release archive (no Go required). Falls back to
# `go install` of all four binaries if Go is available and no asset is found.
set -euo pipefail

REPO="${REPO:-0rionix/safe-git}"
VERSION="${VERSION:-latest}"
BINDIR="${BINDIR:-}"

err()  { printf "install: %s\n" "$*" >&2; }
note() { printf "install: %s\n" "$*"; }

# --- platform detection -------------------------------------------------------
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$OS" in
  linux)  OS=linux ;;
  darwin) OS=darwin ;;
  *) err "unsupported OS: $(uname -s)"; exit 1 ;;
esac
case "$ARCH" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  armv7l|armhf) ARCH=arm ;;
  *) err "unsupported arch: $ARCH"; exit 1 ;;
esac

# --- choose install dir -------------------------------------------------------
if [[ -z "$BINDIR" ]]; then
  if [[ -w /usr/local/bin ]]; then BINDIR="/usr/local/bin"
  else BINDIR="$HOME/.local/bin"; fi
fi
mkdir -p "$BINDIR"

ASSET="safe-git_${VERSION}_${OS}_${ARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/latest/download/${ASSET}"
# Note: the .../latest/download/... URL 302-redirects to the matching asset
# when a release tagged "latest" publishes that filename.

try_download() {
  command -v curl >/dev/null 2>&1 || return 1
  local tmp
  tmp="$(mktemp -d)"
  note "downloading $URL"
  if curl -fsSL "$URL" -o "$tmp/$ASSET"; then
    tar -xzf "$tmp/$ASSET" -C "$tmp"
    install -m 0755 "$tmp/safe-git" "$BINDIR/safe-git"
    install -m 0755 "$tmp/safe-gh" "$BINDIR/safe-gh"
    install -m 0755 "$tmp/sgit" "$BINDIR/sgit"
    install -m 0755 "$tmp/sgh" "$BINDIR/sgh"
    rm -rf "$tmp"
    return 0
  fi
  rm -rf "$tmp"
  return 1
}

fallback_go() {
  if ! command -v go >/dev/null 2>&1; then
    err "no release asset for $OS/$ARCH and Go not found; cannot install."
    err "build from source: https://github.com/${REPO}"
    return 1
  fi
  # Build from a local checkout if we're inside one; otherwise go install.
  if [[ -f "./cmd/safe-git/main.go" ]]; then
    note "building from local source."
    for cmd in safe-git safe-gh sgit sgh; do
      GOOS="$OS" GOARCH="$ARCH" go build -trimpath -o "$BINDIR/$cmd" "./cmd/$cmd" || return 1
    done
    return 0
  fi
  note "no prebuilt asset found; building with Go."
  local target="github.com/${REPO}/cmd/"
  GOOS="$OS" GOARCH="$ARCH" go install "${target}safe-git@latest" "${target}safe-gh@latest" "${target}sgit@latest" "${target}sgh@latest"
}

if ! try_download; then
  fallback_go
fi

note "installed to $BINDIR"
if ! echo ":$PATH:" | grep -q ":$BINDIR:"; then
  note "NOTE: add $BINDIR to your PATH."
fi
command -v safe-git >/dev/null 2>&1 && safe-git --help >/dev/null 2>&1 && note "safe-git is ready." || note "open a new shell to use safe-git."
