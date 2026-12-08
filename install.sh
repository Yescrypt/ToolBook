#!/usr/bin/env bash
# ToolBook — https://github.com/Yescrypt/ToolBook
# Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
#
# Builds ToolBook from source and installs the `toolbook` command.
# Nothing is started unless you pass --run. Your data (~/.config/ToolBook) is never touched.
#
# Needs: Go (version in go.mod), Node.js 22+, pnpm (via corepack), make.
#
# Usage: ./install.sh [--run] [--no-open] [--port N]
#   --run       start ToolBook right after installing
#   --no-open   with --run: do not open the browser
#   --port N    port for --run and for the address shown at the end (default 7777)

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

PORT="${TOOLBOOK_PORT:-7777}"
OPEN_BROWSER=1
RUN_AFTER=0

while [ $# -gt 0 ]; do
  case "$1" in
    --run) RUN_AFTER=1 ;;
    --no-open) OPEN_BROWSER=0 ;;
    --port) PORT="${2:?--port needs a number}"; shift ;;
    -h|--help) sed -n '2,14p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "unknown option: $1 (try --help)" >&2; exit 1 ;;
  esac
  shift
done

# ---------------------------------------------------------------- colors ----
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ] && [ "${TERM:-dumb}" != "dumb" ]; then
  B=$'\033[1m'; D=$'\033[2m'; R=$'\033[0m'
  MAG=$'\033[1;95m'; GRN=$'\033[1;92m'; CYN=$'\033[1;96m'; YEL=$'\033[1;93m'; RED=$'\033[1;91m'
  LINK=$'\033[4;96m'
else
  B=""; D=""; R=""; MAG=""; GRN=""; CYN=""; YEL=""; RED=""; LINK=""
fi

banner() {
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
}

LOG="$(mktemp "${TMPDIR:-/tmp}/toolbook-install.XXXXXX")"
trap 'rm -f "$LOG"' EXIT
STEP=0
TOTAL=4

step() { STEP=$((STEP + 1)); printf '%s[%d/%d]%s %s\n' "$CYN" "$STEP" "$TOTAL" "$R" "$1"; }
ok()   { printf '      %s✓%s %s\n' "$GRN" "$R" "$1"; }
note() { printf '      %s•%s %s\n' "$YEL" "$R" "$1"; }

# run a command quietly; on failure show where it broke and the tail of its output
quiet() {
  local what="$1"; shift
  if ! "$@" >"$LOG" 2>&1; then
    printf '\n%s✗ %s failed.%s Last lines of the output:\n\n' "$RED" "$what" "$R"
    tail -n 25 "$LOG" | sed 's/^/    /'
    printf '\n  Fix the problem above and run %s./install.sh%s again.\n\n' "$B" "$R"
    exit 1
  fi
}

# ----------------------------------------------------------- requirements ---
pkg_hint() { # $1 = apt package, $2 = brew formula, $3 = note
  if command -v apt-get >/dev/null 2>&1; then echo "sudo apt install $1"
  elif command -v dnf >/dev/null 2>&1; then echo "sudo dnf install $1"
  elif command -v pacman >/dev/null 2>&1; then echo "sudo pacman -S $1"
  elif command -v brew >/dev/null 2>&1; then echo "brew install $2"
  else echo "$3"; fi
}

check_requirements() {
  local missing=() hints=() node_major
  command -v make >/dev/null 2>&1 || { missing+=("make"); hints+=("$(pkg_hint make make 'install make (build-essential / Xcode tools)')"); }
  command -v go >/dev/null 2>&1   || { missing+=("go (version from go.mod)"); hints+=("https://go.dev/dl/  (distro packages are often too old)"); }
  if command -v node >/dev/null 2>&1; then
    node_major=$(node -p 'process.versions.node.split(".")[0]')
    if [ "$node_major" -lt 22 ]; then
      missing+=("Node.js 22+ (found $(node -v))"); hints+=("https://nodejs.org/  or  nvm install 22")
    fi
  else
    missing+=("Node.js 22+"); hints+=("https://nodejs.org/  or  nvm install 22")
  fi
  if ! command -v pnpm >/dev/null 2>&1 && ! command -v corepack >/dev/null 2>&1; then
    missing+=("pnpm"); hints+=("npm install -g pnpm   (or install Node.js 22+, it bundles corepack)")
  fi

  if [ "${#missing[@]}" -gt 0 ]; then
    printf '%sA few tools are missing.%s Install them, then run %s./install.sh%s again:\n\n' "$YEL" "$R" "$B" "$R"
    local i
    for i in "${!missing[@]}"; do
      printf '  %s✗%s %-28s %s→%s %s\n' "$RED" "$R" "${missing[$i]}" "$D" "$R" "${hints[$i]}"
    done
    printf '\n'
    exit 1
  fi
}

# ------------------------------------------------------------------- main ---
banner

step "Checking requirements"
check_requirements
ok "go $(go env GOVERSION 2>/dev/null | sed 's/^go//'), node $(node -v), make"

step "Installing web dependencies"
if ! command -v pnpm >/dev/null 2>&1; then
  quiet "enabling pnpm" corepack enable pnpm
  note "pnpm enabled through corepack"
fi
quiet "installing web dependencies" bash -c 'cd web && pnpm install --frozen-lockfile'
ok "dependencies ready"

step "Building ToolBook (web UI + built-in tool data + Go binary)"
quiet "the build" make build
ok "built ./toolbook ($(du -h toolbook | cut -f1))"

step "Installing the toolbook command"
if [ -n "${TOOLBOOK_BIN_DIR:-}" ]; then BIN_DIR="$TOOLBOOK_BIN_DIR"
elif [ "$(id -u)" -eq 0 ]; then BIN_DIR=/usr/local/bin
else BIN_DIR="$HOME/.local/bin"; fi
mkdir -p "$BIN_DIR"
install -m 0755 toolbook "$BIN_DIR/toolbook"
ln -sf toolbook "$BIN_DIR/tbook"   # short alias
ok "installed to $BIN_DIR/toolbook (alias: tbook)"
if [ "$(uname -s)" = Linux ]; then "$BIN_DIR/toolbook" desktop >/dev/null 2>&1 && ok "added ToolBook to the application menu" || true; fi
ON_PATH=1
case ":$PATH:" in *":$BIN_DIR:"*) ;; *) ON_PATH=0 ;; esac

URL="http://127.0.0.1:${PORT}"
line="${D}────────────────────────────────────────────────────────────${R}"

printf '\n%s\n' "$line"
printf '  %s✔ ToolBook is ready.%s\n\n' "$GRN" "$R"
if [ "$ON_PATH" -eq 0 ]; then
  printf '  %s! First add the command to your PATH%s (once):\n' "$YEL" "$R"
  printf '      %sexport PATH="%s:$PATH"%s    %s# put this line in ~/.bashrc or ~/.zshrc%s\n\n' "$B" "$BIN_DIR" "$R" "$D" "$R"
fi
printf '  %sStart it:%s            %stoolbook%s\n' "$B" "$R" "$GRN" "$R"
printf '  %sThen open:%s           %s%s%s   %s(it opens by itself)%s\n' "$B" "$R" "$LINK" "$URL" "$R" "$D" "$R"
printf '  %sDifferent port:%s      toolbook serve --port 8080\n' "$B" "$R"
printf '  %sUpdate later:%s        git pull && ./install.sh   %s(or sudo apt update, if you use the apt repo)%s\n' "$B" "$R" "$D" "$R"
printf '  %sYour data:%s           ~/.config/ToolBook   %s(kept on every update; daily copies in backups/)%s\n' "$B" "$R" "$D" "$R"
printf '  %sAll commands:%s        %stoolbook help%s   %s(or inside the app → Settings → Help)%s\n' "$B" "$R" "$GRN" "$R" "$D" "$R"
printf '%s\n\n' "$line"

if [ "$RUN_AFTER" -eq 1 ]; then
  printf '%sStarting ToolBook…%s  (Ctrl+C to stop)\n\n' "$CYN" "$R"
  OPEN_FLAG=(--open)
  [ "$OPEN_BROWSER" -eq 1 ] || OPEN_FLAG=()
  exec "$BIN_DIR/toolbook" serve --port "$PORT" ${OPEN_FLAG[@]+"${OPEN_FLAG[@]}"}
fi
