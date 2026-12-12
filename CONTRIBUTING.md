<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
-->

# Contributing to ToolBook

[O'zbekcha](CONTRIBUTING.uz.md) · **English**

Thanks for considering a contribution! ToolBook's data (tools, commands, workflows) lives in
`data/tools/*.json` and `data/workflows/*.json`, one file per tool/workflow, validated against
`schema/*.v1.json`. Code contributions follow the normal PR flow too — this doc covers data first,
since that's most people's path in.

## Process

1. **Fork** the repo and create a branch.
2. Edit `data/tools/<tool>.json` directly, or run ToolBook locally and add the command/tool
   through the UI. If you used the UI: either let Settings → GitHub open a PR for you
   (this is the same export the CLI's `toolbook sync` runs), or download a backup
   (Settings → Backup → "Download backup") and copy the relevant `data/tools/<slug>.json` out of
   the zip's `data/` folder into your fork.
3. Validate locally: `make validate` (or `go run ./cmd/toolbook validate data/`). Fix every error
   it reports before opening the PR — the same checks run in CI and block merges.
4. Open a **Pull Request** against `main` and fill in the template's checklist.
5. CI (`data-validate.yml`) re-runs the validator and annotates any problem directly on the diff.
   The repo owner ([oultris](https://github.com/Yescrypt)) reviews and merges by hand — nothing
   merges into `main` automatically.

## Format

Each tool file has three parts:

- **`tool`** — slug, name, section (one of `recon`, `osint`, `scanning`, `web`, `exploitation`, `ad`, `passwords`, `wireless`, `network`, `social`, `forensics`, `ai`,
  `bugbounty`, `basic`, `wordlists`), description, homepage/repo, OS list, install commands.
- **`categories`** — named groupings of commands within the tool (e.g. "Port scanning").
- **`commands`** — each with a ULID `id` (`toolbook new-id` generates one), a category, a title,
  the command text with `{{PLACEHOLDER}}`s for anything target-specific (`{{IP}}`, `{{DOMAIN}}`,
  `{{PORT}}`, `{{WORDLIST}}`, … — the full list is in `internal/placeholder`), an explanation (summary + flag
  table), targets it applies to, tags, and a risk level.

A command's `id`, once merged, must never change — CI's `E_ID_CHANGED` check compares against the
PR's base branch and fails if an existing command's text is unchanged but its `id` isn't.

## Local validation

`make validate` runs every data-quality check against `data/`: JSON Schema, duplicate/near-duplicate
detection, required explanations in at least one language, unknown placeholders, disallowed
real IPs/domains/secrets, forbidden (destructive) command patterns, and workflow references to
commands that don't exist. Every error it prints is `file:pointer: CODE: message` — fix the file
at that pointer and re-run.

## Quality rules

- Every command should be practical, working, and match the tool's current version — not
  theoretical or from a version that's long gone.
- Don't add near-duplicates of an existing command that only differ by a port or thread count —
  use a placeholder instead (`{{PORT}}`, `{{THREADS}}`).
- Write the explanation in your own words, not copied from a man page. Explain any non-obvious
  flag.
- Be honest about risk level: `passive` (doesn't touch the target), `noisy` (active scanning),
  `attack` (exploitation/brute force).
- Examples use only `example.com`/`example.org`/`example.net` (or a subdomain) and
  `10.0.0.1`/another RFC 1918 or RFC 5737 address — never a real target.

## Code contributions

For Go/TypeScript changes, please open an issue first for anything that changes documented
behavior, and say so explicitly in the PR. Run
`make lint && make test` before opening the PR; CI runs the same checks.

## Code of Conduct

Participation in this project is governed by [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Reporting a vulnerability

Please don't open a public issue for a security vulnerability — see [SECURITY.md](SECURITY.md).


### Publishing through a protected branch

Use `scripts/publish.sh --pr --wait -m "release changes"` for repositories with required PR checks. Enable merge commits in GitHub. The script waits for the required checks, merges the PR and publishes its merge commit as the tag. If a review is pending, run the same command again after the review.
