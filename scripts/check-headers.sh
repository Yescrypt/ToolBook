#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

# Checks that every tracked source file (SPEC §19.5: Go, TS/TSX, CSS, shell,
# SQL, YAML, plus JS/MJS config files — JSON is excluded) starts with the
# ToolBook authorship header. Used by `make lint` and CI.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

NAME_MARKER="ToolBook — https://github.com/Yescrypt/ToolBook"
COPYRIGHT_MARKER="Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License."

missing=0

while IFS= read -r file; do
  # Tool-generated files we never hand-author: skip them.
  case "$(basename "$file")" in
    next-env.d.ts|pnpm-lock.yaml) continue ;;
  esac
  head="$(head -n 5 -- "$file")"
  if ! grep -qF "$NAME_MARKER" <<<"$head" || ! grep -qF "$COPYRIGHT_MARKER" <<<"$head"; then
    echo "missing authorship header: $file"
    missing=$((missing + 1))
  fi
done < <(git ls-files -- '*.go' '*.ts' '*.tsx' '*.css' '*.sh' '*.sql' '*.yml' '*.yaml' '*.js' '*.mjs' '*.ps1')

if [ "$missing" -gt 0 ]; then
  echo "$missing file(s) missing the authorship header (SPEC §19.5)."
  exit 1
fi

echo "check-headers: all good."
