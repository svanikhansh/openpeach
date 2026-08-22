#!/bin/sh
set -eu

# Security note: this script is intended to be fetched via HTTPS and reviewed
# before execution. Do not pipe directly from an untrusted source.

REPO="svanikhansh/OpenPeach"
PACKAGE="openpeach"
TMP_DIR=""
PM=""

cleanup() {
  if [ -n "${TMP_DIR:-}" ] && [ -d "$TMP_DIR" ]; then
    rm -rf "$TMP_DIR"
  fi
}

trap cleanup EXIT

command_exists() {
  command -v "$1" >/dev/null 2>&1
}

make_temp_dir() {
  if command_exists mktemp; then
    mktemp -d
  else
    dir="/tmp/openpeach-install-$$"
    mkdir -p "$dir"
    echo "$dir"
  fi
}

download() {
  url="$1"
  output="$2"
  if command_exists curl; then
    curl -fsSL "$url" -o "$output"
  elif command_exists wget; then
    wget -q "$url" -O "$output"
  else
    echo "Error: curl or wget is required to download the GitHub fallback tarball."
    return 1
  fi
}

detect_package_manager() {
  if command_exists npm; then
    echo "npm"
  elif command_exists pnpm; then
    echo "pnpm"
  elif command_exists yarn; then
    echo "yarn"
  else
    echo ""
  fi
}

install_global() {
  spec="$1"
  if [ "$PM" = "yarn" ]; then
    yarn_major=$(yarn --version | cut -d. -f1)
    if [ "$yarn_major" = "1" ]; then
      yarn global add "$spec"
    else
      echo "Error: Yarn $yarn_major does not support global installation. Use npm or pnpm instead."
      return 1
    fi
  else
    "$PM" install -g "$spec"
  fi
}

echo "OpenPeach Installer"
echo "===================="

if ! command_exists node; then
  echo "Error: Node.js is required but not installed."
  echo "Install Node.js >= 18 from https://nodejs.org/ and try again."
  exit 1
fi

NODE_MAJOR=$(node -v | sed 's/^v\([0-9]*\).*/\1/')
if [ "$NODE_MAJOR" -lt 18 ]; then
  echo "Error: Node.js >= 18 is required (found $(node -v))."
  exit 1
fi

echo "Node.js $(node -v) detected."

PM=$(detect_package_manager)
if [ -z "$PM" ]; then
  echo "Error: npm, pnpm, or yarn is required but none were found."
  exit 1
fi

echo "Using package manager: $PM"

install_from_registry() {
  echo "Trying registry ($PACKAGE) via $PM..."
  install_global "$PACKAGE"
}

install_from_github_pm() {
  echo "Trying GitHub via $PM (github:$REPO)..."
  install_global "github:$REPO"
}

install_from_github_tarball() {
  echo "Trying direct GitHub tarball download..."

  TMP_DIR=$(make_temp_dir)
  TARBALL="$TMP_DIR/openpeach.tar.gz"

  if ! download "https://github.com/$REPO/archive/refs/heads/main.tar.gz" "$TARBALL"; then
    return 1
  fi

  if ! tar -xzf "$TARBALL" -C "$TMP_DIR"; then
    echo "Error: failed to extract tarball."
    return 1
  fi

  EXTRACTED="$TMP_DIR/OpenPeach-main"
  if [ ! -d "$EXTRACTED" ]; then
    echo "Error: extracted directory not found."
    return 1
  fi

  echo "Installing from downloaded source..."
  (cd "$EXTRACTED" && install_global .)
}

INSTALLED=false

if install_from_registry; then
  INSTALLED=true
elif install_from_github_pm; then
  INSTALLED=true
elif install_from_github_tarball; then
  INSTALLED=true
fi

if [ "$INSTALLED" != "true" ]; then
  echo ""
  echo "Error: installation failed."
  echo "Please check your network connection and try again, or install manually:"
  echo "  npm install -g $PACKAGE"
  echo "  pnpm install -g $PACKAGE"
  echo "  yarn global add $PACKAGE"
  echo "  npm install -g github:$REPO"
  exit 1
fi

if command_exists peach; then
  echo ""
  echo "OpenPeach installed successfully."
  echo "Run it with: peach"
else
  echo ""
  echo "Installation complete, but the 'peach' command is not in your PATH."
  echo "You may need to reload your shell or add your global npm bin to PATH."
fi

# Optional: fetch charmbracelet/gum next to the openpeach binaries so the CLI
# commands can style their output on a TTY. Never fails the install; the CLI
# falls back to plain text when gum is absent.
install_gum() {
  if command_exists gum; then
    echo "gum already installed: $(gum --version 2>/dev/null)"
    return 0
  fi
  if [ -n "${OPENPEACH_NO_GUM:-}" ]; then
    echo "Skipping gum (OPENPEACH_NO_GUM is set)."
    return 0
  fi

  case "$(uname -s)" in
    Linux) GUM_OS="Linux" ;;
    Darwin) GUM_OS="Darwin" ;;
    *) echo "Skipping gum: unsupported OS $(uname -s)."; return 0 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) GUM_ARCH="x86_64" ;;
    aarch64|arm64) GUM_ARCH="arm64" ;;
    *) echo "Skipping gum: unsupported architecture $(uname -m)."; return 0 ;;
  esac

  BIN_DIR="$(dirname "$(command -v peach 2>/dev/null || command -v openpeach 2>/dev/null)" 2>/dev/null)"
  if [ -z "$BIN_DIR" ] || [ "$BIN_DIR" = "." ]; then
    BIN_DIR="$(npm config get prefix)/bin"
  fi
  if [ ! -w "$BIN_DIR" ]; then
    echo "Skipping gum: $BIN_DIR is not writable."
    return 0
  fi

  echo "Fetching gum (optional CLI styling)..."
  GUM_TAG=""
  if command_exists curl; then
    GUM_TAG=$(curl -fsSL --max-time 20 https://api.github.com/repos/charmbracelet/gum/releases/latest | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"v\([^"]*\)".*/\1/p' | head -1)
  elif command_exists wget; then
    GUM_TAG=$(wget -qO- --timeout=20 https://api.github.com/repos/charmbracelet/gum/releases/latest | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"v\([^"]*\)".*/\1/p' | head -1)
  fi
  if [ -z "$GUM_TAG" ]; then
    echo "Skipping gum: could not determine the latest release."
    return 0
  fi

  GUM_URL="https://github.com/charmbracelet/gum/releases/download/v${GUM_TAG}/gum_${GUM_TAG}_${GUM_OS}_${GUM_ARCH}.tar.gz"
  GUM_TMP="$(make_temp_dir)"
  if download "$GUM_URL" "$GUM_TMP/gum.tar.gz" && tar -xzf "$GUM_TMP/gum.tar.gz" -C "$GUM_TMP"; then
    if [ -f "$GUM_TMP/gum" ]; then
      chmod +x "$GUM_TMP/gum"
      if mv -f "$GUM_TMP/gum" "$BIN_DIR/gum" 2>/dev/null; then
        echo "gum ${GUM_TAG} installed to $BIN_DIR/gum"
      else
        echo "Skipping gum: could not write to $BIN_DIR/gum."
      fi
    else
      echo "Skipping gum: archive did not contain the gum binary."
    fi
  else
    echo "Skipping gum: download or extraction failed (CLI still works in plain text)."
  fi
  rm -rf "$GUM_TMP"
}

install_gum
