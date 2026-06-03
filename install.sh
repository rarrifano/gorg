#!/bin/sh
# install.sh — download and install the latest gorg release
# Usage: curl -fsSL https://raw.githubusercontent.com/rarrifano/gorg/main/install.sh | sh
# Or with a custom prefix: PREFIX=/usr/local sh install.sh

set -e

REPO="rarrifano/gorg"
PREFIX="${PREFIX:-/usr/local}"
BIN_DIR="${PREFIX}/bin"
MAN_DIR="${PREFIX}/share/man/man1"

# Detect OS and architecture
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "Unsupported architecture: $ARCH" >&2
    exit 1
    ;;
esac

case "$OS" in
  linux|darwin) ;;
  *)
    echo "Unsupported OS: $OS" >&2
    exit 1
    ;;
esac

ASSET="gorg-${OS}-${ARCH}"
BASE_URL="https://github.com/${REPO}/releases/latest/download"

echo "Installing gorg (${OS}/${ARCH}) to ${BIN_DIR}..."

# Download binary
mkdir -p "$BIN_DIR"
curl -fsSL "${BASE_URL}/${ASSET}" -o "${BIN_DIR}/gorg"
chmod +x "${BIN_DIR}/gorg"

# Install man page (optional — skip if no write access)
mkdir -p "$MAN_DIR" 2>/dev/null && \
  curl -fsSL "${BASE_URL}/gorg.1.gz" -o "${MAN_DIR}/gorg.1.gz" 2>/dev/null && \
  echo "Man page installed to ${MAN_DIR}/gorg.1.gz" || true

echo ""
echo "gorg installed to ${BIN_DIR}/gorg"
echo "Run: gorg --version"

# Warn if bin dir is not in PATH
case ":${PATH}:" in
  *":${BIN_DIR}:"*) ;;
  *)
    echo ""
    echo "Note: ${BIN_DIR} is not in your PATH."
    echo "Add this to your shell profile:"
    echo "  export PATH=\"${BIN_DIR}:\$PATH\""
    ;;
esac
