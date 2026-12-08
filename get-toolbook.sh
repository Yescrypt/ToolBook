#!/bin/sh
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# One-line installer for Linux and macOS:
#
#   curl -fsSL https://raw.githubusercontent.com/Yescrypt/ToolBook/main/get-toolbook.sh | sh
#
# Downloads the latest release for your system, checks its SHA-256 against the release's
# SHA256SUMS and installs it as `toolbook` (no sudo: ~/.local/bin, or /usr/local/bin as root).
# Your data (~/.config/ToolBook) is never touched, so running it again just updates.
#
# Options (environment variables):
#   TOOLBOOK_VERSION   install this version instead of the latest (e.g. 0.1.0)
#   TOOLBOOK_BIN_DIR   install folder

set -eu

REPO="Yescrypt/ToolBook"

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  B=$(printf '\033[1m'); D=$(printf '\033[2m'); R=$(printf '\033[0m')
  MAG=$(printf '\033[1;95m'); GRN=$(printf '\033[1;92m'); CYN=$(printf '\033[1;96m')
  YEL=$(printf '\033[1;93m'); RED=$(printf '\033[1;91m'); LINK=$(printf '\033[4;96m')
else
  B=""; D=""; R=""; MAG=""; GRN=""; CYN=""; YEL=""; RED=""; LINK=""
fi

die() { printf '\n%sToolBook was NOT installed:%s %s\n\n' "$RED" "$R" "$1" >&2; exit 1; }
step() { printf '%s[%s/3]%s %s\n' "$CYN" "$1" "$R" "$2"; }
ok() { printf '      %s✓%s %s\n' "$GRN" "$R" "$1"; }

need() { command -v "$1" >/dev/null 2>&1 || die "'$1' is required but not installed."; }
need curl; need uname; need mktemp; need sed; need awk

printf '%s' "$MAG"
cat <<'ART'
 _____           _ ____              _
|_   _|__   ___ | | __ )  ___   ___ | | __
  | |/ _ \ / _ \| |  _ \ / _ \ / _ \| |/ /
  | | (_) | (_) | | |_) | (_) | (_) |   <
  |_|\___/ \___/|_|____/ \___/ \___/|_|\_\
ART
printf '%s' "$R"
printf '  %sLocal, copy-only command reference for pentest & CLI tools%s\n' "$D" "$R"
printf '  %sby Omadbek Xusanboyev / Yescrypt  ·  MIT  ·  authorized use only%s\n\n' "$D" "$R"

case "$(uname -s)" in
  Linux)  OS=linux ;;
  Darwin) OS=darwin ;;
  *) die "this installer is for Linux and macOS. On Windows use install.ps1 (see the README)." ;;
esac
case "$(uname -m)" in
  x86_64|amd64)  ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) die "unsupported CPU: $(uname -m) (supported: amd64, arm64)." ;;
esac

step 1 "Finding the release"
VERSION="${TOOLBOOK_VERSION:-}"
if [ -z "$VERSION" ]; then
  VERSION=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" 2>/dev/null \
    | sed -n 's/.*"tag_name": *"v\{0,1\}\([^"]*\)".*/\1/p' | head -n 1) || true
  [ -n "$VERSION" ] || die "could not read the latest release from GitHub. Check your internet connection; if there is no release yet, build from source (see the README)."
fi
VERSION="${VERSION#v}"
ASSET="toolbook_${VERSION}_${OS}_${ARCH}"
BASE="https://github.com/$REPO/releases/download/v$VERSION"
ok "version $VERSION ($OS/$ARCH)"

step 2 "Downloading and verifying"
TMP=$(mktemp -d "${TMPDIR:-/tmp}/toolbook-get.XXXXXX")
trap 'rm -rf "$TMP"' EXIT
trap 'exit 130' INT TERM
curl -fsSL -o "$TMP/$ASSET" "$BASE/$ASSET" || die "download failed. Is version $VERSION published? https://github.com/$REPO/releases"
curl -fsSL -o "$TMP/SHA256SUMS" "$BASE/SHA256SUMS" || die "could not download SHA256SUMS."
WANT=$(awk -v a="$ASSET" '$2 == a { print $1 }' "$TMP/SHA256SUMS")
[ -n "$WANT" ] || die "SHA256SUMS has no entry for $ASSET."
if command -v sha256sum >/dev/null 2>&1; then GOT=$(sha256sum "$TMP/$ASSET" | awk '{print $1}')
elif command -v shasum >/dev/null 2>&1; then GOT=$(shasum -a 256 "$TMP/$ASSET" | awk '{print $1}')
elif command -v openssl >/dev/null 2>&1; then GOT=$(openssl dgst -sha256 "$TMP/$ASSET" | awk '{print $NF}')
else die "no sha256sum, shasum or openssl found to verify the download."; fi
[ "$GOT" = "$WANT" ] || die "checksum mismatch for $ASSET - the download was discarded. Do not run it."
ok "checksum OK"

step 3 "Installing"
if [ -n "${TOOLBOOK_BIN_DIR:-}" ]; then DIR="$TOOLBOOK_BIN_DIR"
elif [ "$(id -u)" -eq 0 ]; then DIR=/usr/local/bin
else DIR="$HOME/.local/bin"; fi
mkdir -p "$DIR" || die "cannot create $DIR."
# write next to the target, then rename: replaces a running toolbook safely
cp "$TMP/$ASSET" "$DIR/.toolbook.new" && chmod 0755 "$DIR/.toolbook.new" && mv -f "$DIR/.toolbook.new" "$DIR/toolbook" \
  || die "cannot write to $DIR (try TOOLBOOK_BIN_DIR=... or run as root)."
[ "$OS" = darwin ] && xattr -d com.apple.quarantine "$DIR/toolbook" 2>/dev/null || true
ln -sf toolbook "$DIR/tbook" 2>/dev/null || true   # short alias
ok "installed $DIR/toolbook (alias: tbook)"
if [ "$(uname -s)" = Linux ]; then "$DIR/toolbook" desktop >/dev/null 2>&1 && ok "added ToolBook to the application menu" || true; fi

LINE="${D}────────────────────────────────────────────────────────────${R}"
printf '\n%s\n  %s✔ ToolBook is ready.%s\n\n' "$LINE" "$GRN" "$R"
case ":$PATH:" in
  *":$DIR:"*) ;;
  *) printf '  %s! First add the command to your PATH%s (once):\n      %sexport PATH="%s:$PATH"%s    %s# put this line in ~/.bashrc or ~/.zshrc%s\n\n' "$YEL" "$R" "$B" "$DIR" "$R" "$D" "$R" ;;
esac
printf '  %sStart it:%s        %stoolbook%s\n' "$B" "$R" "$GRN" "$R"
printf '  %sThen open:%s       %shttp://127.0.0.1:7777%s   %s(it opens by itself)%s\n' "$B" "$R" "$LINK" "$R" "$D" "$R"
printf '  %sUpdate later:%s    run the same install line again   %s(your data is kept)%s\n' "$B" "$R" "$D" "$R"
printf '  %sYour data:%s       ~/.config/ToolBook\n' "$B" "$R"
printf '  %sAll commands:%s    %stoolbook help%s   %s(or inside the app → Settings → Help)%s\n' "$B" "$R" "$GRN" "$R" "$D" "$R"
printf '%s\n\n' "$LINE"
