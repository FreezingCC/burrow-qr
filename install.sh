#!/bin/sh
# burrow-qr installer: downloads the matching prebuilt binary from the latest
# GitHub release and drops it into BINDIR (default /usr/local/bin).
#
#   curl -fsSL https://raw.githubusercontent.com/FreezingCC/burrow-qr/main/install.sh | sh
#   BINDIR=~/bin curl -fsSL .../install.sh | sh
set -e

REPO="FreezingCC/burrow-qr"
BINDIR="${BINDIR:-/usr/local/bin}"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "burrow-qr: unsupported arch '$arch'" >&2; exit 1 ;;
esac
case "$os" in
  linux|darwin) ;;
  *) echo "burrow-qr: unsupported OS '$os' (use the Windows binary from Releases)" >&2; exit 1 ;;
esac

asset="burrow-qr-${os}-${arch}"
url="https://github.com/${REPO}/releases/latest/download/${asset}"

echo "Downloading ${url} ..."
tmp=$(mktemp)
if ! curl -fsSL "$url" -o "$tmp"; then
  echo "burrow-qr: download failed (no release asset for ${os}/${arch}?)" >&2
  rm -f "$tmp"; exit 1
fi
chmod +x "$tmp"

dest="${BINDIR%/}/burrow-qr"
if [ -w "$BINDIR" ] || mkdir -p "$BINDIR" 2>/dev/null && [ -w "$BINDIR" ]; then
  mv "$tmp" "$dest"
else
  echo "Need sudo to write ${dest}"
  sudo mv "$tmp" "$dest"
fi

echo "Installed: ${dest}"
"$dest" --version 2>/dev/null || true
