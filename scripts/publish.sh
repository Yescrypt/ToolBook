#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
#
# One command after adding tools or icons in the app:
#   app data → repo data/ → validate → commit → CI (clean clone) → push → release.
#
# New tools/workflows and uploaded icons are taken by default.
# --include-added-commands also appends app-created commands to existing tools.
# Works on a copy of the app's database, so the running app is not touched.
#
# Uncommitted code changes are committed first (you are asked for a message,
# or pass -m "..."). web/AGENTS.md (written by `next dev`) is never committed.
#
# Usage: scripts/publish.sh [--preview] [-y] [--pr] [--wait] [--include-added-commands] [-m "commit message"] [vX.Y.Z]
#   --preview  export and validate a temporary copy using locally known tags
#   -y  don't ask before pushing   (default version: next patch)
#   --pr  publish through a PR and tag its merge commit (requires gh and protected PR checks)
#   --wait  follow the GitHub release workflow through publication (requires gh)
#   TOOLBOOK_DATA_DIR=...  app data dir (default: ~/.config/ToolBook)
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

yes=0
preview=0
wait_for_release=0
via_pr=0
include_added_commands=0
msg=""
die() { echo "publish: $*" >&2; exit 1; }
while [ $# -gt 0 ]; do
  case "$1" in
    -y) yes=1; shift ;;
    --preview) preview=1; shift ;;
    --wait) wait_for_release=1; shift ;;
    --pr) via_pr=1; shift ;;
    --include-added-commands) include_added_commands=1; shift ;;
    -m) [ $# -ge 2 ] && [ -n "$2" ] || die '-m requires a commit message'; msg="$2"; shift 2 ;;
    -*) die "unknown option: $1" ;;
    *) break ;;
  esac
done
[ $# -le 1 ] || die "expected one release version"
requested_version="${1:-}"
version_pattern='^v[0-9]+\.[0-9]+\.[0-9]+$'
[[ -z "$requested_version" || "$requested_version" =~ $version_pattern ]] || die "version must look like v1.2.3, got $requested_version"
SRC="${TOOLBOOK_DATA_DIR:-$HOME/.config/ToolBook}"

[ -f "$SRC/toolbook.db" ] || die "no ToolBook data in $SRC (set TOOLBOOK_DATA_DIR)"
command -v sqlite3 >/dev/null || die "sqlite3 is needed (sudo apt install sqlite3)"
command -v python3 >/dev/null || die "python3 is needed to generate catalogue release metadata"

latest_release() {
  git tag --merged "$1" --list 'v*' --sort=-v:refname |
    awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ && !found {print; found=1}'
}

export_catalogue() {
  local destination="$1" export_args=(--data-dir "$tmp/app")
  mkdir -p "$tmp/app"
  sqlite3 "$SRC/toolbook.db" ".backup '$tmp/app/toolbook.db'"
  if [ -d "$SRC/uploads" ]; then cp -r "$SRC/uploads" "$tmp/app/"; fi
  if [ "$include_added_commands" = 1 ]; then export_args+=(--include-added-commands); fi
  go run ./cmd/toolbook export "${export_args[@]}" "$destination"
  go run ./cmd/toolbook validate "$destination"
}

if [ "$preview" = 1 ]; then
  [ "$wait_for_release" = 0 ] || die "--wait cannot be used with --preview"
  base=HEAD
  if git show-ref --verify --quiet refs/remotes/origin/main; then base=origin/main; fi
  last="$(latest_release "$base")"
  [ -n "$last" ] || die "no previous release tag on $base"
  ver="${requested_version:-$(awk -F. -v OFS=. '{$NF++; print}' <<<"$last")}"
  git rev-parse -q --verify "refs/tags/$ver" >/dev/null && die "tag $ver already exists"
  tmp="$(mktemp -d "${TMPDIR:-/tmp}/toolbook-preview.XXXXXX")"
  trap 'rm -rf "$tmp"' EXIT
  mkdir -p "$tmp/release" "$tmp/baseline"
  cp -R data "$tmp/release/data"
  git archive "$last" data | tar -x -C "$tmp/baseline"
  echo "==> previewing $last → $ver using locally known refs"
  export_catalogue "$tmp/release/data"
  python3 scripts/catalogue-changes.py "$last" "$ver" --data "$tmp/release/data"
  python3 scripts/catalogue-stats.py --data "$tmp/release/data"
  echo "==> candidate catalogue changes"
  diff_status=0
  (cd "$tmp" && diff -qr baseline/data release/data) || diff_status=$?
  [ "$diff_status" -le 1 ] || die "could not compare release data"
  echo "==> pending project changes"
  git status --short -- . ':!data' ':!web/AGENTS.md'
  exit 0
fi

[ "$(git branch --show-current)" = main ] || die "switch to the main branch first"

repo="$(git remote get-url --push origin)"
case "$repo" in
  https://github.com/*) repo="${repo#https://github.com/}" ;;
  git@github.com:*) repo="${repo#git@github.com:}" ;;
  ssh://git@github.com/*) repo="${repo#ssh://git@github.com/}" ;;
  *) repo="" ;;
esac
repo="${repo%.git}"
if [ "$wait_for_release" = 1 ] || [ "$via_pr" = 1 ]; then
  [ -n "$repo" ] || die "--pr and --wait require a GitHub origin"
  command -v gh >/dev/null || die "install GitHub CLI to use --pr or --wait"
  gh repo view "$repo" --json nameWithOwner >/dev/null || die "connect GitHub CLI with gh auth login"
fi

wait_for_github() {
  local version="$1" commit="$2" run_id="" release_url=""
  echo "==> waiting for the GitHub release workflow for $version"
  for ((attempt=0; attempt<36; attempt++)); do
    if run_id=$(gh run list --repo "$repo" --workflow release.yml --event push --commit "$commit" \
      --json databaseId,headBranch --jq ".[] | select(.headBranch == \"$version\") | .databaseId" | sed -n '1p') \
      && [ -n "$run_id" ]; then
      break
    fi
    sleep 5
  done
  [ -n "$run_id" ] || die "tag $version is on GitHub but its release workflow has not appeared"
  gh run watch "$run_id" --repo "$repo" --exit-status || die "release workflow failed: https://github.com/$repo/actions/runs/$run_id"
  release_url=$(gh release view "$version" --repo "$repo" --json url,isDraft --jq 'select(.isDraft | not) | .url')
  [ -n "$release_url" ] || die "GitHub does not report a published release for $version"
  echo "✔ Released $version — $release_url"
}

release_pr() {
  local version="$1" commit="$2" branch="publish/$1" number pr_state sha actual body attempt checks
  number=$(gh pr list --repo "$repo" --head "$branch" --base main --state all \
    --json number,headRefOid --jq ".[] | select(.headRefOid == \"$commit\") | .number" | sed -n '1p') \
    || die "could not look up the release PR"
  if [ -z "$number" ]; then
    git push -q origin "$commit:refs/heads/$branch" || die "could not push release branch $branch"
    body=$(mktemp)
    printf 'Prepare ToolBook %s. The tag is published after this PR merges.\n' "$version" > "$body"
    if ! number=$(gh pr create --repo "$repo" --base main --head "$branch" \
      --title "chore: release $version" --body-file "$body"); then
      rm -f "$body"
      die "could not open the release PR. Run again with --pr to resume"
    fi
    rm -f "$body"
  fi

  pr_state=$(gh pr view "$number" --repo "$repo" --json state --jq .state)
  if [ "$pr_state" = OPEN ]; then
    echo "==> waiting for required checks on release PR $number"
    checks=""
    for ((attempt=0; attempt<30; attempt++)); do
      # GitHub can take a moment to attach checks after the PR opens.
      checks=$(gh pr checks "$number" --repo "$repo" --required --json name --jq '.[].name' 2>/dev/null || true)
      [ -z "$checks" ] || break
      sleep 4
    done
    [ -n "$checks" ] || die "GitHub has not attached the required checks to PR $number yet"
    gh pr checks "$number" --repo "$repo" --required --watch --fail-fast --interval 10 \
      || die "required checks did not pass for release PR $number"
    gh pr merge "$number" --repo "$repo" --merge --match-head-commit "$commit" \
      || die "release PR $number could not be merged. Run again with --pr after resolving the blocker"
    pr_state=$(gh pr view "$number" --repo "$repo" --json state --jq .state)
  fi
  [ "$pr_state" = MERGED ] || die "release PR $number is $pr_state. Run again with --pr once it merges"

  sha=$(gh pr view "$number" --repo "$repo" --json mergeCommit --jq '.mergeCommit.oid')
  [ -n "$sha" ] || die "GitHub PR did not report a merge commit"
  git fetch -q origin main
  git merge-base --is-ancestor "$sha" origin/main || die "release merge commit is missing from origin/main"
  git merge-base --is-ancestor "$commit" "$sha" || die "release PR must use a merge commit to preserve the checked history"
  actual=$(git ls-remote --refs origin "refs/tags/$version" | awk '{print $1}') || die "could not verify the remote tag"
  if [ -z "$actual" ]; then
    git push -q origin "$sha:refs/tags/$version" || die "tag push failed. Run again with --pr to resume"
  elif [ "$actual" != "$sha" ]; then
    die "tag $version already points to another commit"
  fi
  if ! git rev-parse -q --verify "refs/tags/$version" >/dev/null; then
    git tag "$version" "$sha"
  fi
  if [ "$wait_for_release" = 1 ]; then
    wait_for_github "$version" "$sha"
  else
    echo "✔ Pushed $version from merged release PR $number"
  fi
}

# Only the script's own release commit can be rolled back. Keep the staged
# catalogue so the next attempt can include it and any further edits.
undo_release() {
  local commit="$1"
  [ "$(git branch --show-current)" = main ] || die "switch back to main before retrying the release"
  git diff --quiet "$commit" -- CHANGELOG.md README.md README.uz.md \
    && git diff --cached --quiet "$commit" -- CHANGELOG.md README.md README.uz.md \
    || die "Release documentation changed after preparing the release; preserve those edits before retrying"
  git update-ref -m 'publish: reopen unpublished release' refs/heads/main "$(git rev-parse "$commit^1")" "$commit" \
    || die "main moved since the release was prepared"
  git restore --source=HEAD --staged --worktree -- CHANGELOG.md README.md README.uz.md
}

echo "==> fetching main and tags"
git fetch -q --tags origin main
prepared_version="$(git log -1 --format='%(trailers:key=ToolBook-Release,valueonly)' HEAD)"
if [ "$via_pr" = 1 ] && [[ "$prepared_version" =~ $version_pattern ]] \
  && ! git rev-parse -q --verify "refs/tags/$prepared_version" >/dev/null; then
  [ -z "$requested_version" ] || [ "$prepared_version" = "$requested_version" ] \
    || die "resume the prepared $prepared_version release before choosing a new version"
  prepared_commit="$(git rev-parse HEAD)"
  release_branch="$(git ls-remote --heads origin "refs/heads/publish/$prepared_version" | awk '{print $1}')" \
    || die "could not inspect the release branch"
  if [ "$prepared_commit" != "$release_branch" ] && ! git merge-base --is-ancestor "$prepared_commit" origin/main; then
    scripts/ci-local.sh "$prepared_commit" || die "the prepared release did not pass CI"
  fi
  release_pr "$prepared_version" "$prepared_commit"
  exit 0
fi
if [[ "$prepared_version" =~ $version_pattern ]] && ! git merge-base --is-ancestor HEAD origin/main; then
  echo "==> reopening the unpublished $prepared_version release"
  undo_release "$(git rev-parse HEAD)"
fi

# Uncommitted code: tracked changes plus new files in the source folders.
source_dirs=(.github assets ci cmd docs internal scripts schema web/e2e web/scripts web/src)
pending="$(
  git status --porcelain --untracked-files=no -- . ':!data' ':!web/AGENTS.md'
  git status --porcelain --untracked-files=all -- "${source_dirs[@]}" | grep '^??' || true
)"
if [ -n "$pending" ]; then
  echo "==> uncommitted changes:"
  printf '%s\n' "$pending" | sed -n 1,40p
  if [ -z "$msg" ]; then
    [ "$yes" = 1 ] && die 'with -y, give a commit message: -m "..."'
    read -r -p "Commit message for these changes: " msg
    [ -n "$msg" ] || die "no commit message, stopped"
  fi
  git add -- "${source_dirs[@]}"
  git commit -q -m "$msg" -- . ':!data' ':!web/AGENTS.md'
  echo "    committed: $msg"
fi

echo "==> rebasing on origin/main"
# Keep local data edits for the release commit, including edits to tracked files.
git rebase -q --autostash origin/main
[ -z "$(git diff --name-only --diff-filter=U)" ] || die "resolve conflicts in the restored changes before publishing"

echo "==> exporting from $SRC"
tmp="$(mktemp -d "${TMPDIR:-/tmp}/toolbook-publish.XXXXXX")"
trap 'rm -rf "$tmp"' EXIT
export_catalogue data

changes="$(git status --porcelain --untracked-files=all -- data)"
last="$(latest_release origin/main)"
[ -n "$last" ] || die "no previous release tag on origin/main"
# Nothing new from the app and no commits since the last release: nothing to do.
if [ -z "$changes" ] && [ "$(git rev-parse HEAD)" = "$(git rev-parse "$last^{commit}")" ] \
  && [[ -z "$requested_version" || "$requested_version" = "$last" ]]; then
  if [ "$wait_for_release" = 1 ]; then
    wait_for_github "$last" "$(git rev-parse HEAD)"
    exit 0
  fi
  echo "Nothing new to publish (no app changes, no commits since $last)."; exit 0
fi
ver="${requested_version:-$(awk -F. -v OFS=. '{$NF++; print}' <<<"$last")}"
git rev-parse -q --verify "refs/tags/$ver" >/dev/null && die "tag $ver already exists"
new="$(
  git diff --name-only --no-renames --diff-filter=A "$last" -- data/tools data/workflows
  git ls-files --others --exclude-standard -- data/tools data/workflows
)"
icons="$(
  git diff --name-only --no-renames "$last" -- data/icons
  git ls-files --others --exclude-standard -- data/icons
)"
new="$(awk 'NF {n++} END {print n+0}' <<<"$new")"
icons="$(awk 'NF {n++} END {print n+0}' <<<"$icons")"

echo
git log --oneline origin/main..HEAD
git status --short --untracked-files=all -- data
if [ "$include_added_commands" = 1 ]; then git --no-pager diff HEAD -- data/tools; fi
echo "... $new new tools/workflows, $icons icon files changed; release $last → $ver"
if [ "$yes" = 0 ]; then
  read -r -p "Commit, push and release $ver? [y/N] " a
  [[ "$a" =~ ^[Yy]$ ]] || { echo "Stopped. data/ changes are left for you to review."; exit 1; }
fi

python3 scripts/catalogue-changes.py "$last" "$ver"

# Keep the release documentation recoverable until the release commit exists.
release_docs=(CHANGELOG.md README.md README.uz.md)
cp -- "${release_docs[@]}" "$tmp/"
python3 scripts/catalogue-stats.py --write-readmes

# CHANGELOG: everything under [Unreleased] plus a library line becomes $ver.
python3 - "$ver" "$new" "$icons" <<'PY'
import datetime, sys
ver, new, icons = sys.argv[1][1:], sys.argv[2], sys.argv[3]
s = open("CHANGELOG.md", encoding="utf-8").read()
head, rest = s.split("## [Unreleased]\n", 1)
lib = f"\n### Library\n- {new} new tools/workflows and {icons} new or updated tool icons.\n" if new != "0" or icons != "0" else ""
s = f"{head}## [Unreleased]\n\n## [{ver}] - {datetime.date.today()}\n{lib}{rest}"
open("CHANGELOG.md", "w", encoding="utf-8").write(s)
PY

git add -A data "${release_docs[@]}"
if ! git commit -q -m "chore: release $ver ($new new tools/workflows, $icons icons)" \
  -m "ToolBook-Release: $ver" -- data "${release_docs[@]}"; then
  for doc in "${release_docs[@]}"; do cp "$tmp/$doc" "$doc"; done
  git add -- "${release_docs[@]}"
  die "could not create the release commit"
fi
release_commit="$(git rev-parse HEAD)"

echo "==> CI checks on a clean clone"
if ! scripts/ci-local.sh "$release_commit"; then
  undo_release "$release_commit"
  die "CI failed — release commit undone (changes are still staged); fix and run again"
fi

if [ "$via_pr" = 1 ]; then
  release_pr "$ver" "$release_commit"
  exit 0
fi

echo "==> pushing main and $ver together"
if ! git push -q --atomic origin "$release_commit:refs/heads/main" "$release_commit:refs/tags/$ver"; then
  if ! remote_tag="$(git ls-remote --refs origin "refs/tags/$ver" | awk '{print $1}')"; then
    die "could not verify the push; run this command again after reconnecting"
  fi
  if [ "$remote_tag" != "$release_commit" ]; then
    undo_release "$release_commit"
    die "push rejected — release commit undone (changes are still staged); run again after fixing the push error"
  fi
fi
git tag "$ver" "$release_commit"
echo
if [ "$wait_for_release" = 1 ]; then
  wait_for_github "$ver" "$release_commit"
else
  echo "✔ Pushed $ver — the GitHub release workflow builds the packages"
fi
