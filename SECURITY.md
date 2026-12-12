<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
-->

# Security Policy

## Reporting a vulnerability

Please **do not** open a public GitHub issue for a security vulnerability.

Report it privately through [GitHub Security Advisories](https://github.com/Yescrypt/ToolBook/security/advisories/new)
for this repository. Include:

- A description of the issue and its impact.
- Steps to reproduce (a minimal example is ideal).
- The ToolBook version (`toolbook --version`) and OS you tested on.

You'll get an acknowledgment, and we'll agree on a disclosure timeline together. Our default is
**90 days** from report to public disclosure, or sooner once a fix is released — whichever comes
first. We'll credit you in the advisory unless you ask us not to.

## Supported versions

Only the latest released version is supported with security fixes. ToolBook is pre-1.0
(`v0.x`) — there is no older-version backport policy yet.

## Scope

In scope: the Go server (`internal/`), the embedded web UI (`web/`), the CLI (`cmd/toolbook`),
and the build/release pipeline (`.github/workflows/`, GoReleaser config).

Out of scope: vulnerabilities that require physical access to a machine already running
ToolBook, or that rely on the user disabling ToolBook's own protections (e.g. running it with
`TOOLBOOK_IN_DOCKER=1` outside Docker to force a `0.0.0.0` bind, or manually editing the SQLite
database to inject malformed data). Seed data quality issues (a command that's wrong, outdated,
or duplicated) aren't security reports — please open a bug report or command-request issue
instead.

## What "secure by design" means here

ToolBook never executes a command from its own data — every command shown in the app is only
ever copied to the clipboard. Native builds bind to loopback. Expose the Docker port on the host loopback interface as shown in the README. The server checks Host headers and CSRF tokens. The Content Security Policy restricts scripts to local assets and approved hashes, allows inline styles for rendering, and gives the PDF worker a separate policy for WebAssembly. GitHub sharing uses a contribution branch and a pull request.

GitHub sign-in requests the `repo` scope for private backups and contributions. For an existing connection that previously granted `workflow`, revoke the ToolBook OAuth authorization in GitHub’s application settings and reconnect to replace the earlier grant.
