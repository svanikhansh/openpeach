#!/bin/bash
set -euo pipefail

# OpenPeach installer — downloads the correct platform binary from GitHub
# releases. No npm, no Node.js runtime, no compile step needed.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/svanikhansh/OpenPeach/main/install.sh | sh
#
# The npm package is still published as openpeach@latest, but it is now a thin
# wrapper: `npm install -g openpeach` runs this script on postinstall to fetch
# the prebuilt binary. Existing npm users get the Go binary transparently.

VERSION="${OPENPEACH_VERSION:-v1.0.0}"
REPO="svanikhansh/OpenPeach"
INSTALL_DIR="${OPENPEACH_INSTALL_DIR:-$HOME/.local/bin}"

# Detect platform
case "$(uname -s)" in
  Darwin)  OS="darwin" ;;
  Linux)   OS="linux" ;;
  *)       echo "Unsupported OS: $(uname -s)" >&2; exit 1 ;;
esac

case "$(uname -m)" in
  arm64|aarch64)  ARCH="arm64" ;;
  x86_64|amd64)   ARCH="amd64" ;;
  *)              echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

BINARY="peach-${OS}-${ARCH}"
URL="https://github.com/${REPO}/releases/download/${VERSION}/${BINARY}"

echo "OpenPeach installer"
echo "  Platform: ${OS}/${ARCH}"
echo "  Install to: ${INSTALL_DIR}"

mkdir -p "${INSTALL_DIR}"
echo "  Downloading ${URL}..."

# Download and install
TMP="$(mktemp)"
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "${URL}" -o "${TMP}"
elif command -v wget >/dev/null 2>&1; then
  wget -q "${URL}" -O "${TMP}"
else
  echo "Need curl or wget to download the binary." >&2
  exit 1
fi

chmod +x "${TMP}"
mv "${TMP}" "${INSTALL_DIR}/peach"

# Symlink openpeach → peach so both command names work
ln -sf "${INSTALL_DIR}/peach" "${INSTALL_DIR}/openpeach"

echo "  Installed: ${INSTALL_DIR}/peach"
echo "  Symlinked: ${INSTALL_DIR}/openpeach"

# Verify she's working
"${INSTALL_DIR}/peach" --version

echo ""
echo "OpenPeach installed successfully! Run 'peach' to launch the TUI or 'peach --help' to see commands."