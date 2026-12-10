#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# One command after adding tools or icons in the app:
#   app data → repo data/ → validate → commit → CI (clean clone) → push → release.
#
# Only NEW tools/workflows and new or changed uploaded icons are taken; the
# repo's existing tool JSON is never overwritten (edit those files directly).
# Works on a copy of the app's database, so the running app is not touched.
#
# Uncommitted code changes are committed first (you are asked for a message,
# or pass -m "..."). web/AGENTS.md (written by `next dev`) is never committed.
#
# Usage: scripts/publish.sh [-y] [-m "commit message"] [vX.Y.Z]
#   -y  don't ask before pushing   (default version: next patch)
#   TOOLBOOK_DATA_DIR=...  app data dir (default: ~/.config/ToolBook)
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

yes=0
msg=""
while [ $# -gt 0 ]; do
  case "$1" in
    -y) yes=1; shift ;;
    -m) msg="${2:-}"; shift 2 ;;
    *) break ;;
  esac
done
SRC="${TOOLBOOK_DATA_DIR:-$HOME/.config/ToolBook}"

die() { echo "publish: $*" >&2; exit 1; }
[ -f "$SRC/toolbook.db" ] || die "no ToolBook data in $SRC (set TOOLBOOK_DATA_DIR)"
command -v sqlite3 >/dev/null || die "sqlite3 is needed (sudo apt install sqlite3)"
[ "$(git branch --show-current)" = main ] || die "switch to the main branch first"
# Uncommitted code: tracked changes plus new files in the source folders.
pending="$(
  git status --porcelain --untracked-files=no -- . ':!data' ':!web/AGENTS.md'
  git status --porcelain --untracked-files=all -- cmd internal web/src scripts schema ci | grep '^??' || true
)"
if [ -n "$pending" ]; then
  echo "==> uncommitted changes:"
  printf '%s\n' "$pending" | sed -n 1,40p
  if [ -z "$msg" ]; then
    [ "$yes" = 1 ] && die 'with -y, give a commit message: -m "..."'
    read -r -p "Commit message for these changes: " msg
    [ -n "$msg" ] || die "no commit message, stopped"
  fi
  git add -- cmd internal web/src scripts schema ci
  git commit -q -m "$msg" -- . ':!data' ':!web/AGENTS.md'
  echo "    committed: $msg"
fi

echo "==> pulling main"
# Keep local data edits for the release commit, including edits to tracked files.
git pull -q --rebase --autostash origin main
[ -z "$(git diff --name-only --diff-filter=U)" ] || die "resolve conflicts in the restored changes before publishing"

echo "==> exporting from $SRC"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/toolbook-publish.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT
sqlite3 "$SRC/toolbook.db" ".backup '$tmp/toolbook.db'"   # consistent copy even while the app runs
if [ -d "$SRC/uploads" ]; then cp -r "$SRC/uploads" "$tmp/"; fi
go run ./cmd/toolbook export --data-dir "$tmp" data
go run ./cmd/toolbook validate data

changes="$(git status --porcelain --untracked-files=all -- data)"
new="$(grep -cE '^(\?\?|A.) data/(tools|workflows)/' <<<"$changes" || true)"
icons="$(grep -c ' data/icons/' <<<"$changes" || true)"
last="$(git tag -l 'v*' --sort=-v:refname | head -1)"
# Nothing new from the app and no commits since the last release: nothing to do.
if [ -z "$changes" ] && [ "$(git rev-parse HEAD)" = "$(git rev-parse "$last^{commit}")" ]; then
  echo "Nothing new to publish (no app changes, no commits since $last)."; exit 0
fi
ver="${1:-$(awk -F. -v OFS=. '{$NF++; print}' <<<"$last")}"
[[ "$ver" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "version must look like v1.2.3, got $ver"
git rev-parse -q --verify "refs/tags/$ver" >/dev/null && die "tag $ver already exists"

echo
git status --short --untracked-files=all -- data | sed -n 1,40p
echo "... $new new tools/workflows, $icons icon files changed; release $last → $ver"
if [ "$yes" = 0 ]; then
  read -r -p "Commit, push and release $ver? [y/N] " a
  [[ "$a" =~ ^[Yy]$ ]] || { echo "Stopped. data/ changes are left for you to review."; exit 1; }
fi

# CHANGELOG: everything under [Unreleased] plus a library line becomes $ver.
cp CHANGELOG.md "$tmp/CHANGELOG.md"
python3 - "$ver" "$new" "$icons" <<'PY'
import datetime, sys
ver, new, icons = sys.argv[1][1:], sys.argv[2], sys.argv[3]
s = open("CHANGELOG.md", encoding="utf-8").read()
head, rest = s.split("## [Unreleased]\n", 1)
lib = f"\n### Library\n- {new} new tools/workflows and {icons} new or updated tool icons.\n" if new != "0" or icons != "0" else ""
s = f"{head}## [Unreleased]\n\n## [{ver}] - {datetime.date.today()}\n{lib}{rest}"
open("CHANGELOG.md", "w", encoding="utf-8").write(s)
PY

git add -A data CHANGELOG.md
git commit -q -m "chore: release $ver ($new new tools/workflows, $icons icons)" -- data CHANGELOG.md

echo "==> CI checks on a clean clone"
if ! scripts/ci-local.sh; then
  git reset -q --soft HEAD~1
  cp "$tmp/CHANGELOG.md" CHANGELOG.md
  git add -- CHANGELOG.md
  die "CI failed — release commit undone (changes are still staged); fix and run again"
fi

git tag "$ver"
git push -q origin main
git push -q origin "$ver"
echo
echo "✔ Released $ver — the build runs at https://github.com/Yescrypt/ToolBook/actions"
