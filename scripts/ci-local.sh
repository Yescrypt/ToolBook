#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# Runs the Go side of CI exactly as GitHub does: on a fresh clone of the last
# COMMIT, so anything that only works because of untracked or generated files
# on your machine (e.g. internal/icons/simpleicons, internal/coredata/files)
# fails here, before the push, instead of in CI.
#
# Usage: scripts/ci-local.sh [REF]   (default: the current HEAD; commit first — uncommitted changes are not tested)
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  echo "note: you have uncommitted changes — they are NOT part of this check." >&2
fi

REF="$(git rev-parse "${1:-HEAD}")"
T="$(mktemp -d "${TMPDIR:-/tmp}/toolbook-ci.XXXXXX")"
trap 'rm -rf "$T"' EXIT
git clone -q --no-hardlinks . "$T/repo"
cd "$T/repo"
git checkout -q "$REF"

step() { printf '\n==> %s\n' "$1"; }
step "headers";   bash scripts/check-headers.sh
step "gofmt";     test -z "$(gofmt -l cmd internal)" || { gofmt -l cmd internal; echo "gofmt: files above need formatting"; exit 1; }
step "go vet";    go vet ./...
if command -v golangci-lint >/dev/null 2>&1; then step "golangci-lint"; golangci-lint run ./...; else echo "(golangci-lint not installed, skipped)"; fi
step "go build";  go build ./...
step "go test -race"; go test -race -short ./...
step "go test (whole-data)"; go test -run 'TestRealDataRoundTrips|TestRunFullSync' ./internal/importer ./internal/sync
step "validate data"; go run ./cmd/toolbook validate data
printf '\n✔ CI-equivalent Go checks passed on a clean clone of %s\n' "$(git rev-parse --short HEAD)"
