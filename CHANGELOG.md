# Changelog

All notable changes to ToolBook. Format: [Keep a Changelog](https://keepachangelog.com/), versions follow [SemVer](https://semver.org/).

## [Unreleased]

## [0.1.27] - 2026-12-19

- Add a community Books catalogue and a separate GitHub PR flow for selected books with public PDF and source links.
- Let users block sharing for individual books and preview the exact metadata before submitting a PR.

## [0.1.26] - 2026-12-13

- Raise the Books PDF upload limit to 500 MiB.
- Store PDF files in a seekable lossless archive when it saves disk space, with an option to optimize existing books.
- Keep the book editor open until the user saves or cancels.
- Show larger book covers in pages of nine, with a library count, search and topic filters.

## [0.1.25] - 2026-12-12

### Added
- Full offline profile backups with PDFs, book annotations, uploaded icons, and target files.
- An independent switch for automatic dependency checks and a bilingual public project site.

### Fixed
- Verify database snapshots before restoring and preserve the previous database.
- Retain recent APT packages and verify the signed index before publishing.
- Test the Docker image in pull requests, embed its npm component manifest, and detect incomplete OSV responses.
- Drop the GitHub OAuth workflow scope and base contribution branches on history shared by the upstream and fork.
- Improve mobile accessibility, reduce work on large note graphs, and wait for specific UI state in browser tests.

## [0.1.24] - 2026-12-12

### Changed
- Expanded local file and text examples for awk, base64, sha256sum, sort, and strings.
- Updated the Go networking, system, and text modules, TanStack React Query, and Lucide.

### Fixed
- Kept Apktool's catalogue focused on native APK decoding, building, and framework commands.
- Corrected mixed command examples and help entries across the catalogue.
- Pointed DNS Basics at the current Kali DNS tools package and made Code OSS installation stop if APT would remove an installed package.

## [0.1.23] - 2026-12-12

### Added
- A local Books library with optional covers, uploader attribution, an in-app PDF reader, and per-book highlights and notes.
- PDF uploads up to 200 MiB, a separate book directory with optional external-drive storage, and total PDF size in the library.
- Tool Center projects with assigned tools, saved filters, and an OWASP ASVS 5.0 checklist.
- Catalogue quality checks for translations, sources, installation instructions, and duplicates in contribution forms.

## [0.1.22] - 2026-12-11

### Added
- Tool Center with task-based recommendations, local installation inventory, collections and installation plans, device snapshots, version checks, release watches, saved searches, contribution preview, and project sources.
- Versioned catalogue changelog generated from release tags.
- Local release preview with candidate catalogue counts and file changes.

### Fixed
- Restore the last local inventory scan on reload and link to project downloads when a package method is unavailable.
- Recount the README catalogue metrics during release preparation and refresh screenshots and demo.

## [0.1.21] - 2026-12-11

### Fixed
- Include Linux reference entries in the dashboard count and the full tool catalogue.
- Match tool descriptions in catalogue search and clarify which backup downloads include local data.
- Hide the legacy Workflows category in new-tool and JSON import forms.
- Add the missing Uzbek and English descriptions for GoldenEye.

## [0.1.20] - 2026-12-11

### Library
- 0 new tools/workflows and 2 new or updated tool icons.

### Added
- Seven ImHex examples for inspecting local files and saving inspection reports.
- Use `--include-added-commands` to append new app-created commands to existing catalogue tools during export and publication.
- Notes has a redesigned list and a color-coded graph. The editor previews Markdown and asks before discarding unsaved changes.
- Tool cards show consistent icons, section colors, platform labels and command counts across the catalogue, global search and Linux reference.

### Fixed
- Notes can load more than 100 entries, and the graph reads every page.
- Failed map branches show a retry button.
- The Linux reference includes every page of commands, and installation tabs show every alternative for each method.
- JSON import discards outdated previews, and the Targets form loads saved defaults before accepting changes.
- Restoring a ZIP backup refreshes cached views. Updates can also be applied from Settings.

### Removed
- The Workflows section from app navigation. Old workflow URLs open the tool catalogue.
- Release builds pass version metadata into the Docker binary.
- The publisher runs frontend and browser tests before pushing the release tag.

## [0.1.19] - 2026-12-11

### Library
- 3 new tools/workflows and 17 new or updated tool icons.

### Added
- ClamAV for file scanning, ShellCheck for static shell analysis, and Skopeo for container image inspection. Each includes installation options and practical commands.
- Expanded the Syft, Grype, OSV-Scanner, inotifywait and hostnamectl command references.
- Saved notes stay local by default. A reviewed note can be shared as its own public GitHub pull request. Settings → Help explains note and tool contributions.
- Added a top-bar sidebar toggle and a draggable sidebar edge. The selected sidebar width is restored on reload.

### Fixed
- Included the missing icons for the 0.1.18 tools and bundled the library icons in Docker builds.
- Updated the author alias and LinkedIn profile to oultris.
- The map fits the available canvas when it opens and preserves a manually adjusted view.
- The publisher includes new browser tests, pushes `main` and the release tag atomically and can wait for GitHub to publish the packages.

## [0.1.18] - 2026-12-10

### Library
- 48 new tools/workflows and 0 new or updated tool icons.

### Added
- 15 new tools: Trivy, Grype, Syft, OSV-Scanner, Checkov and kube-bench (vulnerability, SBOM and IaC scanning), Semgrep (static code analysis), Chainsaw, capa and FLOSS (Windows log hunting and malware analysis), gowitness and alterx (recon), and garak, promptfoo and Ollama (testing LLMs and running them locally).
- 33 everyday Linux commands that were missing: pkill, screen, umount, blkid, unzip, xz, 7z, usermod, userdel, getent, groups, last, w, timedatectl, hostnamectl, nmcli, nft, md5sum, hexdump, lsusb, lspci, ldd, strace, ltrace, sysctl, modprobe, setfacl, gpg, ssh-keygen, ssh-copy-id, sshfs, rclone and inotifywait.
- More commands for strong tools that had only a few: rsync, tcpdump, tshark, openssl, radare2, Hayabusa, osquery, dig, journalctl, lsof, ss and ufw (131 new commands in all).

### Changed
- Dependencies updated: Go 1.27.5, golang.org/x/net, godbus/dbus, Next.js 16.5, React Query, lucide-react, simple-icons and Fontsource.
- Settings → Security marks modernc.org/libc and modernc.org/memory as "Pinned" instead of outdated: their version is set by modernc.org/sqlite and updates together with it.

### Fixed
- Commands in dig, nslookup, whois, ping, traceroute, scp, mount, ftp and 9 other Linux tools used `{IP}`/`{DOMAIN}` instead of `{{IP}}`/`{{DOMAIN}}`, so the selected target was never filled in. Two legba commands mixed `{{PASSWORD}}` into legba's own `{PASSWORD}` syntax. Nuclei's apt install command had a typo in the package name.
- Library clean-up: 21 web services no longer show a sentence ("Open the site's homepage and…") as if it were a command — they get a real command that opens the site, and their install field is the site address. 17 documentation and awesome-list repos (HackTricks, GTFOBins, WhatsMyName, awesome-*, …) now have commands for cloning, updating, searching and listing them, plus extras such as matching local SUID binaries against GTFOBins or checking a username against WhatsMyName. Cutter, CyberChef, Detect It Easy, exif-link, ImHex, MISP, MobSF, OpenCTI, Osintgram, SearchPhone, Shuffle, Snoop, TheHive, Web-Check, x64dbg, Zeek and security-audit-skill got real usage commands taken from their own documentation, replacing install lines that were listed as commands. Install fields that held a sentence now hold a command or the download page.
- The data check now allows a tool's own homepage host in that tool's own commands, as `ci/allowed-domains.txt` already said it did.

## [0.1.17] - 2026-12-09

### Changed
- Settings → Security now fills in every component's latest version and status on its own: ToolBook checks a few seconds after it starts and then once a day, and keeps the last result across restarts, so the "Latest" and "Status" columns are no longer empty until someone presses "Check now". Outdated or vulnerable components get a red frame and a red latest version, and each table shows how many are out of date.
- Starting ToolBook (`toolbook` / `tbook`) now ends with a short, colored list of the commands you need (open again, stop, status, update, help), and `toolbook help` is colored too. Colors are off with `NO_COLOR` or when the output isn't a terminal.
- The first start after an update no longer gives up after 30 seconds while the built-in library is being updated: it says what is happening and waits as long as the server is alive (up to 3 minutes). If the server stops while starting, the last lines of its log are shown.

### Removed
- Babel Street, Brandwatch, Cognyte and DarkBlue (CACI) were removed from the built-in library.

## [0.1.16] - 2026-12-09

### Library
- Library: 0 new tools/workflows and 4 new or updated tool icons.

## [0.1.15] - 2026-12-09

### Library
- Library: 0 new tools/workflows and 235 new or updated tool icons.

### Added
- **GitHub backup**: Settings → GitHub now connects with a short device code (no token to copy), then backs up *everything* — tools, commands, workflows, uploaded images, notes, targets, history, favorites and settings — to a private `toolbook-backup` repository in your own account, created on first use. Only changed files are sent, it can run automatically every day, and **Restore** brings it all back on another computer, with a preview first. Works through the GitHub API only, so no git install is needed on Windows, macOS or Linux. ToolBook refuses to write to the backup repo if it was made public.
- **Share with the community**: one button sends just the tools/commands/workflows you added or changed (with their uploaded icons) as a pull request from your fork of ToolBook; the fork is created for you. Private data never goes to the fork, since a fork of a public repo is always public.
- **Settings → Security**: lists every component built into ToolBook (Go toolchain, Go modules, the web UI's npm packages) with its built-in and latest version, and on request checks them against OSV.dev for known vulnerabilities. Only package names and versions are sent. If something is affected, it points you to the update that fixes it.
- `toolbook export data/` and `scripts/publish.sh` (maintainers): one command takes the tools, workflows and uploaded icons you added in the app into the repo, validates them, commits, runs the CI checks, pushes and tags the next release. Existing tool files in the repo are never overwritten, only their icon is updated.
- A weekly GitHub Actions security check (`govulncheck` + `pnpm audit --prod`) opens an issue for the maintainer when a dependency becomes vulnerable between releases.

### Fixed
- Sharing tools sent a letter instead of the uploaded icon for tools in the Linux section.
- Sharing from the account that owns the ToolBook repo no longer tries to fork it; the pull request comes from a branch in the same repo.

### Changed
- Notifications (toasts) now always appear in the top-right corner, just under the top bar, on every screen size; before they were at the bottom.
- `toolbook sync` now backs up to your private GitHub repo; `toolbook sync --share` shares your changes as a pull request. The old local-clone setup (repo path, remote) is gone.
- Without an OS keyring (headless Linux, containers), the GitHub login is kept in an owner-only file in the data directory instead of failing. The `gh` CLI token is no longer picked up implicitly, so "Disconnect" really disconnects.

## [0.1.14] - 2026-12-09

### Added
- A new **Notes** section, alongside Favorites/History/Targets: a free-form personal knowledge base for snippets, findings, and ideas you want to keep, independent of the Tools/Commands library. Each note has a title, body, and free-form tags (create-as-you-go, with autocomplete from tags you've already used); list view supports search and tag filtering. Notes are local-only data, included in manual backups only when you opt in to exporting local data, and always covered by the automatic daily snapshot.
- Notes **graph view**: an edge-to-edge, Obsidian-style map of your notes, linked by shared tags. Nodes can be dragged (connected notes follow elastically), the view zooms with the mouse wheel and fits itself to the screen, search and tag filters dim non-matching notes, and clicking a node opens that note.
- Notes are now created and edited in a side panel that slides in from the right, with a larger body field and short hints under each field; tags get a consistent color per tag everywhere they appear.
- If the running server gets replaced while a tab is still open (manual `stop`/start, `sudo apt upgrade`, the one-click apply flow, …), that tab now gets a "reload to switch to the new version" toast instead of silently sitting on the stale build.
- `toolbook help` prints a full, OS-aware command reference from the terminal; the post-start banner and the install scripts (`install.sh`, `install.ps1`, `get-toolbook.sh`) now point to it.

### Fixed
- Settings → Updates could fail with "Tekshirib bo'lmadi (internet yoki GitHub)" even with a working connection: the in-app update checker called `api.github.com` directly (60 req/hour per IP, easy to exhaust behind a shared/NAT connection). It now resolves the latest release through the unthrottled `github.com/.../releases/latest` redirect first, like `install.ps1` already did, and only falls back to the API if that fails.
- A standalone Windows install had no update path at all: the update checker never set a `Command` for it, so Settings → Updates had nothing to offer besides "available" with no way to act on it. It now shows the same reinstall one-liner `install.ps1` uses.
- The ON/OFF switch control (Settings, filters, dev showcase — one shared component) only changed the knob's position between states, which read as nearly identical at a glance; both the track and the knob now change color too.

## [0.1.13] - 2026-12-08

### Added
- 237 tools now ship with a real, curated logo out of the box (previously shown as a letter avatar), plus 10 corrected Simple Icons matches — a new `data/icons/` set embedded directly into the app so every fresh install looks the same, with no setup needed.

## [0.1.12] - 2026-12-08

### Fixed
- `toolbook`/`tbook` (the same binary under either name) could race with itself when run twice at once: one invocation could read the other's pid file mid-update and either fail with a confusing "process already finished" or kill the replacement server the other had just started, leaving an old version running. Start/stop now serialize through a lock file, and a stale pid left behind by an earlier crash no longer blocks replacing the server.

## [0.1.11] - 2026-12-08

### Fixed
- `<html>` now has `suppressHydrationWarning`, so the dev-only theme/sidebar-state script no longer trips Next.js's hydration-mismatch overlay.
- `install.ps1` no longer fails with a 403 when finding the latest release: it now follows the `github.com/.../releases/latest` redirect first (not rate-limited) and only falls back to `api.github.com` (60 req/hour per IP) if that fails.
- The Windows binary had no icon (blank default `.exe` icon in Explorer, the taskbar and its Start Menu shortcut) because nothing embedded one; it now ships with the ToolBook icon via a `go-winres`-generated resource, built into the release workflow.

### Added
- Settings → Help now has Linux/Windows tabs (defaulting to the detected OS) with separate run/update commands per OS, including the Windows update command (re-run `install.ps1`), which was missing entirely before.

### Changed
- README tool/command/section counts and screenshots/demo GIF refreshed to match the current library (495 tools, 8,000+ commands, 17 sections).

## [0.1.10] - 2026-12-08

### Added
- New `url` install method, for tools whose "install" is just visiting a website.
- An install command that's a bare URL shows an "open site" button next to copy, instead of just copy.

### Fixed
- A multi-step install command (clone, cd, venv, install) now shows one step per line everywhere — on the tool page and in the edit form — instead of collapsing back into one scrolling line after you click away; the copy button still copies the exact stored `&&`-chained command.

### Changed
- "All tools" moved back to the top of the sidebar section list (above Essentials).

## [0.1.9] - 2026-12-08

### Changed
- Install command field grows as you type (Enter adds a line), so a multi-step sequence (clone, cd, venv, install) can be typed line by line; it still joins into one `&&`-chained command on blur or paste.

## [0.1.8] - 2026-12-08

### Added
- 12 new tools: cariddi (web crawler for secrets/endpoints), Findsploit (exploit-db/Metasploit search), Osmedeus (recon workflow engine), Retire.js (vulnerable JS library scanner), Jaeles (signature-based web scanner, archived), Arachni (web app scanner, archived), AiSOC (self-hosted AI SOC platform), infoooze (multi-purpose OSINT CLI), TorCrawl.py (Tor/.onion crawler), Flowsint (OSINT graph-investigation platform), SploitScan (CVE/EPSS/KEV/exploit lookup), security-audit (Cloudflare's coding-agent security-audit skill, reference-only).
- Curated, corrected one-liner recon/vuln-hunting chains added to gau, httpx, subfinder, dalfox, sqlmap and nuclei (subdomain filtering via crt.sh/dnsx, open-redirect and reflected-parameter probing, LFI/SQLi/Gxss chains, Tor-routed sqlmap, nuclei headless screenshots).
- 60 new tools from a round of community recon/OSINT/red-team/defensive lists: Sn1per, bbot, fscan, OneForAll, Web-Check, GHunt, social-analyzer, PhoneInfoga (unmaintained), holehe, Maigret, Osintgram, MobSF, radare2, Cutter/Rizin, x64dbg, ImHex, Detect It Easy, MVT, Ciphey, RouterSploit, hackingtool, TheFatRat, fsociety (abandoned), ESP8266 Deauther, osquery, Wazuh, Prowler, Kubescape, CodeQL, OSS-Fuzz, Sigma CLI, exif-link, BugScanner, GTFOBins, xray, PentestGPT, Penetration-List, plus reference-only entries for 16 widely-used learning/reference repos (HackTricks, h4cker, Awesome-Pentest, Awesome-Hacking, Awesome-Security, Awesome-Web-Security, PENTESTING-BIBLE, Hacker101, 90DaysOfCyberSecurity, Resources-for-Beginner-Bug-Bounty-Hunters, OSINT Framework, Awesome-CTF, OWASP MASTG, Reverse-Engineering, Red-Teaming-Toolkit, Awesome-Threat-Intelligence) and 8 commercial OSINT web platforms (UserSearch, Social Links Crimewall, OSINT Industries, Hudson Rock, OSINTLeak, Arkham Intelligence, Epieos; Maltego already existed and was left untouched).
- SearchPhone (phone-number OSINT via Numverify/SerpAPI/GitHub/Hudson Rock) and Strix (open-source AI pentesting agent, multi-agent/Docker/LLM-key based).
- 31 more tools from further community lists: real CLI tools Blackbird, Keybase, Hayabusa, Velociraptor, Zeek, Sysmon, Suricata, Snoop, OpenCTI and Shuffle (SOAR); reference-only entries for CyberChef (browser-only), TheHive (discontinued as open source, now commercial), MISP (platform+API, no standalone CLI) and WhatsMyName (archived dataset repo); 14 commercial enterprise OSINT/risk-intelligence SaaS platforms (ShadowDragon, samdesk, AlertMedia, Sigma7, Talkwalker, DarkBlue/CACI, Brandwatch, DarkOwl, Dun & Bradstreet, Dataminr, Cognyte, Moody's, Babel Street, KELA Cyber); 4 free username/identity lookup sites (Namechk, KnowEm, Instant Username, Social Searcher). Skipped: generic "search on this platform" entries (GitHub/GitLab/Reddit/Steam/Flickr/Medium search, About.me, Disqus) since they aren't distinct tools, and two infographic names ("World Monitor", "Alertia Risk") that couldn't be matched to a real, verifiable product.

### Changed
- New/edit command form: grouped into clear sections (Basics, Command, Explanation, Options), risk is now color-coded pills instead of plain radios, and targets/tags/OS are compact animated pill checkboxes.
- New/edit tool form: extra sections and OS are now compact, animated pill checkboxes that wrap into a few lines instead of a tall checkbox grid.
- Pasting a multi-line install sequence (clone, cd, venv, install) into an install row joins it into one `&&`-chained command instead of leaving stray line breaks.

### Added
- 18 thin tools filled out to 5+ commands each: arsenal-ng, assetnote, cymothoa, dradis, mimikatz, obsidian, veil, x8, and the Linux basics at, chgrp, column, comm, hostname, nice, paste, source, strings, umask.

### Changed
- Sidebar section order: Essentials first, then Recon & OSINT, Scanning & Web, Attack & passwords, Network & Windows, Analysis & AI; "All tools" moved to the bottom of the list.

### Changed
- Author name is now Omadbek Xusanboyev (oultris) everywhere: source headers, LICENSE, the app footer and About page, installers, the .deb maintainer field and the built-in commands.
- README: a one-line hook at the top, and the numbers and contents table now include the Linux section (389 tools, 7,700+ commands, 16 sections).
- The intro is now a ~6-second motion piece with no buttons, played each time ToolBook opens (once per tab session): a counting loader, the pentest phases in giant type over streaming commands, the logo and name with the authorized-use line, then a curtain split into the app. Click or any key skips it; reduced motion turns it off. The language is chosen in the header toggle.

### Fixed
- Tool pages no longer show empty "(0)" category tabs.
- Auto-Apt-Update had no commands; it now has install, run-now, follow-the-log and show-the-cron-job commands.

## [0.1.7] - 2026-12-07

### Added
- Linux commands: 46 more commands (echo, alias, nano, vim, apt, dpkg, su, visudo, lsof, htop, watch, dmesg, traceroute, whois, scp, iptables, ufw, sha256sum, base64, xxd, strings and more) and three new topics (Packages, Text editors, Firewall). Every command now has an "Options reference" card with its main `--help` flags explained; 109 commands, about 600 examples.

## [0.1.6] - 2026-12-07

### Changed
- First run opens with an animated intro (a terminal types the start command, the logo opens, the name rises) that ends in the language choice and the authorized-use agreement, replacing the plain disclaimer dialog. Skippable; reduced motion shows the final screen at once.

## [0.1.5] - 2026-12-07

### Added
- Linux commands (`/linux`): a separate learning section where every core command has its own page with explained options and copyable examples, grouped by topic (files, text, search, permissions, processes, disk, archives, network, users, system) with a quick filter. 63 commands, 309 examples.

### Changed
- Tool form: the install method is a real dropdown; buttons show clear hover and press states.
- README: new banner, demo GIF and screenshots.

### Fixed
- Map (`/map`): commands now show the active target filled in, like everywhere else.

## [0.1.4] - 2026-12-07

### Added
- New toasts: icon, title, action button, countdown bar (pauses on hover); error, info and "new" variants.
- "What's new" toast after an update: shows the new version and how many new tools arrived.
- Adding a tool or importing JSON now confirms with a toast that links to the tool.
- ToolBook brand mark (an open book with a shell prompt) with a short intro animation in the sidebar; new favicon and app icon (Linux menu, .deb).

### Changed
- JSON import: the AI prompt is at the top with a one-click copy button.
- Add page: aligned cards and a "Fastest" label on JSON import.
- Settings: side navigation with icons, wider layout; Help commands are grouped (start, update, data) in a two-column grid.
- Collapsed sidebar is now a floating glass rail: one icon per group, the group's sections open in a flyout, tooltips on hover.
- About page redesigned: hero with the animated logo, stats, principles, how it works, author and terms cards.

## [0.1.3] - 2026-12-07

### Fixed
- Commands with SNMP OIDs (e.g. `.1.3.6.1.2.1.1.5.0`) were rejected as real IP addresses during JSON import; OIDs are no longer treated as IPs.
- Commands lost to earlier import errors were refilled for httpie, smbmap, smbclient, dirbuster, snmp-check, braa, dsniff, responder, netsniff-ng and others (about 130 commands in total).
- File names (`.yar`), Wireshark field names, Python module paths and Volatility plugin names are no longer reported as real domains.

### Added
- foremost, yara, rockyou_uzb and tshark pages were empty or thin: now 9-14 explained commands each.

### Changed
- README (EN/UZ) and Settings → Help updated: 280 tools, 6,900+ commands, 15 sections, map, app window, in-app update.

## [0.1.2] - 2026-12-07

### Added
- Map (`/map`): the whole library as an interactive, zoomable tree (sections → tools → categories → commands) filling the window; click a command to copy it, Info shows what it does, search jumps to a tool.
- Sidebar sections are grouped into 6 collapsible groups (accordion, colored icons, tree lines); Add tool / Import pick sections from the same groups.
- App-like launch: `toolbook start --app` opens a standalone window (Chrome/Chromium/Edge); the .deb adds ToolBook to the Linux application menu with an icon, `toolbook desktop` does the same for user installs, and the Windows Start Menu shortcut opens the app window.
- Sidebar: Linux and Windows download links above the author links.
- One-click update now restarts ToolBook on the new version and reloads the page.
- Import preview shows error rows expanded, so the reason is visible.

### Fixed
- Edited built-in tools keep following the built-in section after an update (text edits stay).
- API/import validation matches the sync validator: https-only links, no empty install rows; `http://` links are upgraded to `https://` on import.
- AI import prompts list every placeholder.

## [0.1.1] - 2026-12-07

### Added
- 113 new tools (Kali and OSINT/wireless/AD sets) and ~1900 new commands; ~90 existing tools updated.
- New placeholders: `{{MAC}}`, `{{IFACE}}`, `{{HOST}}`, `{{EMAIL}}`, `{{HASH}}`, `{{PASSWORD}}`, `{{TAG}}`.
- "All tools" item in the sidebar and a redesigned tool page header (bigger icon, stats, clearer buttons).
- 8 new sections: OSINT, Active Directory & Windows, Passwords, Wireless, Sniffing/MITM/tunnels, Phishing & social engineering, Forensics & reverse engineering, AI tools.
- `tbook`: short alias for `toolbook` (installers and the .deb create it).
- `toolbook` replaces a still-running background server of a different version, so you never see stale data after an update.
- `toolbook` now starts in the background, opens the browser and frees the terminal; `toolbook status` / `toolbook stop` manage it (`toolbook serve` still runs in the foreground; on Windows plain `toolbook` stays in the foreground, use `toolbook start`).
- `get-toolbook.sh`: one-line installer for Linux and macOS (latest release, SHA-256 verified, installs to `~/.local/bin`).
- `install.ps1`: one-line Windows installer (downloads the latest release, verifies its SHA-256, installs, adds PATH and a Start Menu shortcut, starts ToolBook).

### Changed
- Tools are regrouped into 16 sections; `extra_sections` lists were cleaned up so tools show where they belong.

### Fixed
- Tool edit form: save works again, install commands can be typed freely and reordered, JPEG/GIF icons are accepted, saving shows a confirmation.
- File names such as `list.wl`, `framework-res.apk` or `x.keystore` are no longer reported as real domains during import and sync.
- Empty install rows are dropped on save; the background start waits up to 30 s and the version banner no longer shows `vv0.1.0`.

## [0.1.0] - 2026-12-02

First release.

### Added
- Bulk JSON import: paste, upload or AI-prepared JSON; the tool, section, category and risk are detected when missing; repeated imports into the same tool only add new commands (or overwrite on request).
- Core data is embedded in the binary and merged on start when it changed (`settings.core_data_hash`); your own and edited entries are never overwritten, and commands dropped upstream are removed.
- `toolbook` with no arguments starts the server and opens the browser; `install.sh` checks requirements (and tells you exactly what is missing), builds, installs the command and ends with a short "how to start" summary; `--run` starts it right away.
- Signed apt repository, `.deb` packages and a release workflow (`scripts/`, `.github/workflows/release.yml`).
- New-version check with a banner (can be switched off in Settings); one-click update for standalone installs, copyable command for apt and Docker.
- Daily database snapshots (last 5 kept), `toolbook restore`, and a reminder to save a backup file.
- Settings tabs (Backup, GitHub, Updates, Help) with a plain-language command guide.
- Simpler Add flows: guided chooser, short tool form with optional details, next-step panel.
- Author links in the sidebar.
- Dockerfile.

- Seed data: 124 tools (31 in depth with 50+ commands, 93 starter entries with one command and install info each, incl. wordlists) and 6 workflows.
- Updater verifies an ed25519 signature on `SHA256SUMS`; core data dropped upstream is pruned on update.

### Changed
- UI overhaul: interactive dashboard, tilt-in reveal, collapsible sidebar, wider command search, labelled Info button.

### Fixed
- Import preview crashed on valid items (`reasons: null`); a route error boundary now shows what failed.
- Category tab and sidebar counters were stale after adding or removing commands.
- Typing a new category and pressing Save in the command form now works.

### Security
- Release workflow no longer interpolates `github.ref_name` into shell scripts.
