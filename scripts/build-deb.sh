#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# Builds toolbook_<version>_<arch>.deb from an already built binary.
# Usage: scripts/build-deb.sh <version> <arch: amd64|arm64> <binary> <outdir>
set -euo pipefail
VERSION="${1:?version, e.g. 0.2.0}"; ARCH="${2:?arch}"; BIN="${3:?binary}"; OUT="${4:?outdir}"
VERSION="${VERSION#v}"

root="$(mktemp -d)"; trap 'rm -rf "$root"' EXIT
install -D -m 0755 "$BIN" "$root/usr/bin/toolbook"
ln -s toolbook "$root/usr/bin/tbook"   # short alias
install -D -m 0644 LICENSE "$root/usr/share/doc/toolbook/copyright"
install -D -m 0644 internal/app/icon.svg "$root/usr/share/icons/hicolor/scalable/apps/toolbook.svg"
install -D -m 0644 /dev/stdin "$root/usr/share/applications/toolbook.desktop" <<'DESKTOP'
[Desktop Entry]
Type=Application
Name=ToolBook
GenericName=Command reference
Comment=Local, copy-only pentest command reference
Exec=toolbook start --app
Icon=toolbook
Terminal=false
Categories=System;Security;Utility;
Keywords=pentest;security;cheatsheet;nmap;
DESKTOP
mkdir -p "$root/DEBIAN" "$OUT"
cat > "$root/DEBIAN/control" <<CTRL
Package: toolbook
Version: ${VERSION}
Section: utils
Priority: optional
Architecture: ${ARCH}
Maintainer: Omadbek Xusanboyev (Yescrypt) <noreply@users.noreply.github.com>
Homepage: https://github.com/Yescrypt/ToolBook
Description: local, copy-only command reference for pentest and CLI tools
 ToolBook serves a searchable cheat-sheet of tool commands on 127.0.0.1.
 It never executes commands and sends no telemetry. Run: toolbook
CTRL
dpkg-deb --root-owner-group --build "$root" "$OUT/toolbook_${VERSION}_${ARCH}.deb" >/dev/null
echo "$OUT/toolbook_${VERSION}_${ARCH}.deb"
