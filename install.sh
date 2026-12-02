#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026 outis (Yescrypt). MIT License.
#
# Builds ToolBook from source, installs the `toolbook` command and runs it (loopback only, SPEC §16).
# Requires: Go (see go.mod for the version), Node.js 22+, pnpm, make.
#
# Usage: ./install.sh [--no-open] [--port N]

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

PORT="${TOOLBOOK_PORT:-7777}"
OPEN_BROWSER=1

while [ $# -gt 0 ]; do
  case "$1" in
    --no-open) OPEN_BROWSER=0 ;;
    --port) PORT="$2"; shift ;;
    *) echo "unknown option: $1" >&2; exit 1 ;;
  esac
  shift
done

require() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "error: '$1' not found in PATH. $2" >&2
    exit 1
  fi
}

require go "Install Go (see go.mod for the required version): https://go.dev/dl/"
require make "Install make (usually via your OS's build-essential/Xcode-tools package)."
require node "Install Node.js 22+: https://nodejs.org/"

node_major=$(node -p 'process.versions.node.split(".")[0]')
if [ "$node_major" -lt 22 ]; then
  echo "error: Node.js 22+ required, found $(node -v)" >&2
  exit 1
fi

if ! command -v pnpm >/dev/null 2>&1; then
  echo "==> pnpm not found, enabling it via corepack..."
  require corepack "Install Node.js 22+ (bundles corepack) or pnpm manually: https://pnpm.io/installation"
  corepack enable pnpm
fi

echo "==> Installing web dependencies..."
(cd web && pnpm install --frozen-lockfile)

echo "==> Building ToolBook (web export + Go binary)..."
make build

# Install the binary so a plain `toolbook` works from anywhere. The tool data
# is embedded in it; your own entries live in the data dir and survive updates.
if [ "$(id -u)" -eq 0 ]; then BIN_DIR=/usr/local/bin; else BIN_DIR="$HOME/.local/bin"; fi
mkdir -p "$BIN_DIR"
install -m 0755 toolbook "$BIN_DIR/toolbook"
echo "==> Installed: $BIN_DIR/toolbook"
case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) echo "    note: $BIN_DIR is not in your PATH. Add this to your shell rc:"
     echo "      export PATH=\"$BIN_DIR:\$PATH\"" ;;
esac

echo "==> From now on just run:  toolbook   (re-run ./install.sh only to update)"
OPEN_FLAG=--open
[ "$OPEN_BROWSER" -eq 1 ] || OPEN_FLAG=
# shellcheck disable=SC2086
exec "$BIN_DIR/toolbook" serve --port "$PORT" $OPEN_FLAG
