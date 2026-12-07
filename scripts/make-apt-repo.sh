#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# Builds a signed, flat-layout apt repository from .deb files, ready to
# publish on GitHub Pages. Needs: dpkg-scanpackages, apt-ftparchive, gpg.
# Usage: scripts/make-apt-repo.sh <debs-dir> <out-dir> <gpg-key-id|-> 
#   key "-" skips signing (local testing only).
set -euo pipefail
DEBS="${1:?dir with .deb files}"; OUT="${2:?output dir}"; KEY="${3:--}"
mkdir -p "$OUT"
cp "$DEBS"/*.deb "$OUT/"
cd "$OUT"
dpkg-scanpackages --multiversion . /dev/null > Packages
gzip -9kf Packages
apt-ftparchive release . > Release
if [ "$KEY" != "-" ]; then
  gpg --batch --yes --local-user "$KEY" --clearsign -o InRelease Release
  gpg --batch --yes --local-user "$KEY" -abs -o Release.gpg Release
  gpg --batch --yes --export "$KEY" > toolbook.gpg   # binary keyring for signed-by=
fi
