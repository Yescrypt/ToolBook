<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026 outis (Yescrypt). MIT License.
-->

# CLAUDE.md — ToolBook

ToolBook is a **local, copy-only** command reference web app for pentest / bug bounty / everyday CLI tools.
Single Go binary (Go + SQLite/FTS5) that embeds a Next.js static export. Author: **outis / Yescrypt**. MIT.

- **Source of truth:** `SPEC.md`. Read the relevant section before coding. If code and SPEC disagree, SPEC wins.
  Changing SPEC requires an explicit "SPEC change" note in the PR.
- **Kickoff / phases / model policy:** `PROMPT.md`.
- Talk to the owner (outis) in **Uzbek**. Code, identifiers, commits, code comments in **English**.

## Non-negotiables (never break)

1. Never execute user commands. No `exec` of command data. Only `internal/sync` may run `git` with fixed args, no shell.
2. Server binds loopback only (`127.0.0.1`). Host header check (421), CSRF header on every mutation, strict CSP with hashes, no CORS.
3. No telemetry, no CDNs, no external fonts/scripts. Everything embedded.
4. Targets, domains.txt, history, favorites, settings, tokens are **local-only**: never exported to `data/`, never synced, never logged.
5. No `dangerouslySetInnerHTML`. All text rendered as text; markdown via `react-markdown` with `skipHtml`. Backend sanitizes on write.
6. Every source file starts with the authorship header (SPEC §19). JSON excluded.
7. No direct pushes to `main`. One branch + PR per phase.
8. Quality over quantity in `data/`: no permutation junk; examples use `example.com` / `10.0.0.1` only.
9. No new dependencies outside SPEC §4.3 / §4.4 without justification in the PR.
10. UI colors/sizes only through tokens in `web/src/styles/tokens.css` — no hex codes in components.
11. No hardcoded user-facing strings — use `web/src/i18n/{uz,en}.json` (same key set in both).

## Model / agent policy (save tokens)

- **Main session = Opus 5.5 (`claude-opus-5-5`)**: architecture, contracts, security-critical code, ALL design/UI work,
  hard bugs, and review + fix of every subagent's output. Commits and PRs are made only by the main session.
- `builder` (Sonnet 5.5): medium implementation against a contract Opus wrote.
- `data-seeder` (Sonnet 5.5): command entries in `data/tools/*.json`.
- `tester` (Sonnet 5.5): write and run tests.
- `micro` (Haiku 5.5): translations, single JSON entries, i18n keys, lint/format fixes, headers, renames.
- `reviewer` (Opus 5.5): fresh-context review of a whole phase diff, once per phase.
- Don't delegate tasks under ~30 lines you already have context for. Do delegate bulk/repetitive work. Run independent agents in parallel.
- Use the brief template in PROMPT.md §B.2. After each agent: read the diff, run the relevant tests, fix or return once.

## Layout (see SPEC §5)

`cmd/toolbook` CLI · `internal/{app,server,api,store,model,validate,sanitize,placeholder,importer,exporter,sync,icons,version}` ·
`web/` Next.js (App Router, TS strict, Tailwind v4, `output: 'export'`, query-param routes like `/tool?slug=nmap`) ·
`data/tools/<slug>.json`, `data/workflows/<slug>.json` · `schema/*.v1.json` · `ci/` validator lists.

## Commands

```bash
make dev        # Go server (:7777, --data-dir-repo .) + Next dev (:3000, /api proxied)
make build      # web export + csp hashes + go build (single binary)
make test       # go test -race ./... && pnpm -C web test
make lint       # gofmt, go vet, golangci-lint, pnpm -C web lint typecheck
make validate   # go run ./cmd/toolbook validate data/
```

While fixing failures, re-run only the failing package/test. Full suite at the end of a phase.

## Conventions

- Go: stdlib `net/http`, `log/slog`, errors wrapped with `%w`, no panics in handlers, context everywhere, table-driven tests.
- API: `/api/v1`, errors as RFC 9457 problem+json, pagination fixed at 100 per page.
- TS: strict, no `any`, TanStack Query for data, components in `web/src/components/{ui,…}`.
- Commits: Conventional Commits (`feat(api): …`, `fix(web): …`, `test(validate): …`).
- Branches: `p0-scaffold`, `p1-data-model`, … (SPEC §20).
