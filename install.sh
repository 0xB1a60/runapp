#!/usr/bin/env bash
set -euo pipefail

REPO="0xB1a60/runapp"
VERSION="${RUNAPP_VERSION:-latest}"
INSTALL_DIR="${RUNAPP_INSTALL_DIR:-/usr/local/bin}"

fail() {
  echo "runapp install: $*" >&2
  exit 1
}

command -v curl >/dev/null 2>&1 || fail "curl is required"

OS="$(uname -s)"
case "$OS" in
  Linux) OS="linux" ;;
  Darwin) OS="darwin" ;;
  *) fail "unsupported operating system: $OS (supported: Linux, macOS)" ;;
esac

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64 | amd64) ARCH="amd64" ;;
  aarch64 | arm64) ARCH="arm64" ;;
  *) fail "unsupported architecture: $ARCH (supported: amd64, arm64)" ;;
esac

ASSET="runapp-${OS}-${ARCH}"
if [ "$VERSION" = "latest" ]; then
  BASE_URL="https://github.com/${REPO}/releases/latest/download"
else
  BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
fi

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Downloading ${ASSET} (${VERSION})..."
curl -fsSL --proto '=https' --tlsv1.2 "${BASE_URL}/${ASSET}" -o "${TMP_DIR}/runapp" ||
  fail "download failed: ${BASE_URL}/${ASSET}"

if curl -fsSL --proto '=https' --tlsv1.2 "${BASE_URL}/checksums.txt" -o "${TMP_DIR}/checksums.txt" 2>/dev/null; then
  EXPECTED="$(awk -v asset="$ASSET" '$2 == asset || $2 == "*" asset { print $1 }' "${TMP_DIR}/checksums.txt")"
  [ -n "$EXPECTED" ] || fail "no checksum for ${ASSET} in checksums.txt"

  if command -v sha256sum >/dev/null 2>&1; then
    ACTUAL="$(sha256sum "${TMP_DIR}/runapp" | awk '{ print $1 }')"
  else
    ACTUAL="$(shasum -a 256 "${TMP_DIR}/runapp" | awk '{ print $1 }')"
  fi
  [ "$EXPECTED" = "$ACTUAL" ] || fail "checksum mismatch for ${ASSET}: expected ${EXPECTED}, got ${ACTUAL}"
  echo "Checksum verified"
fi

chmod +x "${TMP_DIR}/runapp"
"${TMP_DIR}/runapp" version >/dev/null 2>&1 || fail "the downloaded binary does not run on this system"

WRITABLE_DIR="$INSTALL_DIR"
while [ ! -d "$WRITABLE_DIR" ]; do
  WRITABLE_DIR="$(dirname "$WRITABLE_DIR")"
done

SUDO=""
if [ ! -w "$WRITABLE_DIR" ]; then
  if [ "$(id -u)" -ne 0 ]; then
    command -v sudo >/dev/null 2>&1 || fail "${INSTALL_DIR} is not writable and sudo is not available"
    SUDO="sudo"
  fi
fi

$SUDO mkdir -p "$INSTALL_DIR"
$SUDO install -m 0755 "${TMP_DIR}/runapp" "${INSTALL_DIR}/runapp"

echo "Installed runapp $("${INSTALL_DIR}/runapp" version) to ${INSTALL_DIR}/runapp"

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *) echo "Note: ${INSTALL_DIR} is not in your PATH" ;;
esac
