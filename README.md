<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 outis (Yescrypt). MIT License.
-->

<p align="center">
  <!-- BANNER: put the generated image at assets/banner.png and change the src below to banner.png (recommended 1280×400) -->
<img width="1672" height="941" alt="image" src="https://github.com/user-attachments/assets/17aebdfe-1769-430d-b341-abc61b642c7a" />
</p>

<h1 align="center">📚 ToolBook</h1>

<p align="center"><a href="README.uz.md">🇺🇿 O'zbekcha</a> · <b>🇬🇧 English</b></p>

<p align="center">
  <b>A local command book for pentest, bug bounty and everyday CLI tools.</b><br>
  Thousands of commands · readable explanations · one-click copy · everything on your own machine.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-38BDF8?style=for-the-badge&labelColor=0B1220"></a>
  <img alt="Platforms" src="https://img.shields.io/badge/Linux%20·%20macOS%20·%20Windows-supported-22C55E?style=for-the-badge&labelColor=0B1220">
  <a href="https://github.com/Yescrypt/ToolBook/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/Yescrypt/ToolBook?style=for-the-badge&color=E0A84F&labelColor=0B1220"></a>
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite%20FTS5-003B57?style=flat-square&logo=sqlite&logoColor=white">
  <img alt="Next.js" src="https://img.shields.io/badge/Next.js-000000?style=flat-square&logo=nextdotjs&logoColor=white">
  <img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind%20CSS-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white">
  <img alt="Offline" src="https://img.shields.io/badge/100%25-offline-111A2E?style=flat-square">
  <img alt="No telemetry" src="https://img.shields.io/badge/telemetry-none-111A2E?style=flat-square">
</p>

<p align="center">
  <a href="#-features">Features</a> ·
  <a href="#-installation">Installation</a> ·
  <a href="#-usage">Usage</a> ·
  <a href="#%EF%B8%8F-sections">Sections</a> ·
  <a href="#-security">Security</a> ·
  <a href="#-contributing">Contributing</a>
</p>

---

> [!WARNING]
> **For authorized use only.** Use the commands in ToolBook only on systems you own or have written permission to test. Unauthorized use is illegal, and responsibility lies with the user.

## 💡 What is ToolBook?

Hundreds of `nmap` flags, `ffuf` filters, `sqlmap` tampers, forgotten `git` commands… You don't have to memorize them.

**ToolBook** is a polished web app that runs on your own computer. Every tool gets its own page with categories and thousands of ready-made commands. Each command comes with a **readable explanation** in English and Uzbek: what it does, what every flag means, and an example. Enter your target once, the commands fill themselves in, and you just hit **Copy**.

```text
🎯 Target: example.com

  nmap › Port scanning                                           🟡 noisy
  ┌─────────────────────────────────────────────────────────────────────┐
  │ $ nmap -sV -p 1-1000 example.com                                    │
  └─────────────────────────────────────────────────────────────────────┘
                                              ☆   ⓘ Info   ⧉ Copy
  ⓘ  Identifies which service and version runs on each open port.
     -sV  Service/version detection
     -p   Ports to scan
```

<!-- SCREENSHOTS: add assets/screenshot-dark.png and assets/screenshot-light.png here when ready -->

## ✨ Features

| | Feature | Description |
|---|---|---|
| ♾️ | **Unlimited commands** | 1,000–2,000+ per tool, up to ~1,000,000 in total. Instant search with SQLite FTS5. |
| 🌍 | **Bilingual explanations** | Every command and flag explained in English and Uzbek, with a `UZ / EN` toggle in the UI. |
| 🎯 | **Auto-fill** | Enter an IP, domain, subdomain or `domains.txt`, and placeholders like `{{DOMAIN}}` and `{{IP}}` fill themselves in. |
| 🔎 | **Target-aware sorting** | Commands that match your target type come first. |
| ⧉ | **Copy-only** | Commands are only copied; the app never runs them. |
| ⓘ | **Info button** | Each row expands into an explanation: what it does, flags, example, notes. |
| 🟢🟡🔴 | **Risk badge** | `passive` / `noisy` / `attack`: see at a glance how loud a command is. |
| 🏷️ | **Tags** | Filter by `real`, `beginner`, `noisy`, `stealth`. |
| 🔗 | **Workflows** | Ordered chains: subdomains → live hosts → nuclei. Copy the whole chain in one click. |
| 🧰 | **Tool card** | Install commands (`apt`, `brew`, `go install` …), official site, GitHub, supported OS. |
| 🖼️ | **Icons** | Your own uploaded icon, an automatic Simple Icons logo, or a clean letter avatar. |
| ➕ | **Your own commands** | Add and edit commands right in the app; everything is stored in the database and never lost. |
| ☁️ | **Daily GitHub sync** | New commands are pushed to a separate branch every day and a PR is opened. Your data survives even if your computer doesn't. |
| 💾 | **Backup & export** | Backup and restore with a single zip, plus Markdown/PDF cheat sheets. |
| ⭐ | **Favorites & history** | Your most-used commands are always at hand. |
| 📄 | **Pagination** | 100 commands per page with numbered pages. No endless scroll, you never lose your place. |
| ⌨️ | **Keyboard-first** | `/` search, `j`/`k` rows, `c` copy, `i` info, `f` favorite. |
| 🌗 | **Dark & light** | The "Odyssey" palette: deep navy background with bronze-gold and sea-blue accents. |
| 📱 | **Responsive** | Comfortable on desktop, tablet and phone. |

## 💻 Supported platforms

| OS | Architecture | File |
|---|---|---|
| 🐧 **Linux** (Ubuntu, Debian, Kali, Parrot, Arch, Fedora …) | `amd64`, `arm64` | `toolbook_<version>_linux_<arch>` |
| 🍎 **macOS** 12+ (Intel and Apple Silicon) | `amd64`, `arm64` | `toolbook_<version>_darwin_<arch>` |
| 🪟 **Windows** 10 / 11 | `amd64` | `toolbook_<version>_windows_amd64.exe` |
| 🐳 **Docker** | `amd64`, `arm64` | `ghcr.io/yescrypt/toolbook` |

Browsers: Chrome, Edge, Firefox, Safari, Brave (latest versions).

## 📦 Installation

ToolBook is a single file: no Node.js, Python or database to install.


### 🐧 Debian / Ubuntu / Kali (recommended — updates arrive with `sudo apt update`)

```bash
curl -fsSL https://yescrypt.github.io/ToolBook/apt/toolbook.gpg | sudo tee /usr/share/keyrings/toolbook.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/toolbook.gpg] https://yescrypt.github.io/ToolBook/apt ./" | sudo tee /etc/apt/sources.list.d/toolbook.list
sudo apt update && sudo apt install toolbook
toolbook            # starts the server and opens your browser
```

Later, `sudo apt update && sudo apt upgrade` brings new versions **and new tools/commands**.
Your own commands, edits, targets and favorites are never touched by an update.

### 🐧 Linux (any distro, manual)

```bash
# for amd64; on arm64 replace amd64 with arm64 in the file name
VERSION=$(curl -s https://api.github.com/repos/Yescrypt/ToolBook/releases/latest | grep -oP '"tag_name": "v\K[^"]+')
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/toolbook_${VERSION}_linux_amd64"
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/SHA256SUMS"
sha256sum --ignore-missing -c SHA256SUMS
sudo install -m 755 "toolbook_${VERSION}_linux_amd64" /usr/local/bin/toolbook
toolbook --version
```

### 🍎 macOS

```bash
# arm64 for Apple Silicon (M1–M4), amd64 for Intel
VERSION=$(curl -s https://api.github.com/repos/Yescrypt/ToolBook/releases/latest | sed -n 's/.*"tag_name": "v\([^"]*\)".*/\1/p')
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/toolbook_${VERSION}_darwin_arm64"
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/SHA256SUMS"
shasum -a 256 -c SHA256SUMS --ignore-missing
xattr -d com.apple.quarantine "toolbook_${VERSION}_darwin_arm64" 2>/dev/null   # clear the Gatekeeper warning
sudo install -m 755 "toolbook_${VERSION}_darwin_arm64" /usr/local/bin/toolbook
toolbook --version
```

### 🪟 Windows

**Easiest — one line.** Press the Windows key, type `PowerShell`, press Enter, paste this and press Enter:

```powershell
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
```

It downloads the latest release, **verifies its checksum**, installs it to `%LOCALAPPDATA%\ToolBook`, adds the `toolbook` command, creates a Start Menu shortcut and starts ToolBook (it opens in your browser). Run the same line later to update — your data is kept.

**Don't want to use PowerShell?** Download `toolbook_<version>_windows_amd64.exe` from the [Releases](https://github.com/Yescrypt/ToolBook/releases) page and **double-click it**: a window opens, ToolBook starts and your browser opens. Keep that window open while you use ToolBook; closing it stops the app. Windows SmartScreen may warn about an unsigned program — click **More info → Run anyway**.

<details>
<summary>Want to read the script first, or install by hand?</summary>

```powershell
# read it before running it
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 -OutFile install.ps1
notepad install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1

# or do every step yourself
$v   = (Invoke-RestMethod https://api.github.com/repos/Yescrypt/ToolBook/releases/latest).tag_name.TrimStart('v')
$dir = "$env:LOCALAPPDATA\ToolBook"; New-Item -ItemType Directory -Force $dir | Out-Null
$base = "https://github.com/Yescrypt/ToolBook/releases/download/v$v"
Invoke-WebRequest "$base/toolbook_${v}_windows_amd64.exe" -OutFile "$dir\toolbook.exe"
Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$dir\SHA256SUMS"
$want = ((Select-String "windows_amd64.exe" "$dir\SHA256SUMS").Line -split '\s+')[0]
if ((Get-FileHash "$dir\toolbook.exe").Hash.ToLower() -ne $want) { throw "checksum mismatch - do not run it" }
& "$dir\toolbook.exe"
```

</details>

### 🐳 Docker

```bash
docker run -d --name toolbook \
  -p 127.0.0.1:7777:7777 \
  -v toolbook:/data \
  ghcr.io/yescrypt/toolbook:latest
```

> The port is published on `127.0.0.1` only: ToolBook is never exposed to the network.

### 🛠️ Build from source

Requires: Go (latest stable), Node.js 22+, pnpm.

```bash
git clone https://github.com/Yescrypt/ToolBook.git
cd ToolBook
./install.sh        # checks requirements, builds, installs the `toolbook` command; then run: toolbook
# or: make build    # builds the web UI and embeds it into a single binary
./toolbook --version
```

### ✅ Verify your download

```bash
sha256sum -c SHA256SUMS --ignore-missing
```

## 🚀 Usage

### 1. Start

```bash
toolbook serve --open
```

Your browser opens **http://127.0.0.1:7777**. On first launch you accept the "authorized use only" notice and pick a language.

### 2. Set a target

Type it into the **🎯 Target** field at the top:

| Type | Example |
|---|---|
| IP | `10.0.0.1` |
| CIDR | `10.0.0.0/24` |
| Domain | `example.com` |
| Subdomain | `api.example.com` |
| URL | `https://example.com/login` |
| File | upload `domains.txt` (one domain per line) |

Every command instantly fills in `{{IP}}`, `{{DOMAIN}}`, `{{FILE}}` and the rest. Matching commands move to the top.

### 3. Find, read, copy

- Pick a section → tool → category from the sidebar, or press `/` to search.
- Click **ⓘ Info** to read the explanation.
- Click **⧉ Copy** and paste it into your terminal.

### 4. Add your own command

Click **➕ Add**, choose the tool and category, then enter the command, an explanation (English or Uzbek), the risk level and tags. ToolBook tells you right away if it's a duplicate.

### ⌨️ Keyboard shortcuts

| Key | Action | Key | Action |
|---|---|---|---|
| `/` | Search | `c` | Copy |
| `j` / `k` | Next / previous row | `i` | Info |
| `[` / `]` | Previous / next page | `f` | Favorite |
| `t` | Target | `?` | All shortcuts |
| `Esc` | Close | | |

### 🧑‍💻 CLI

| Command | Purpose |
|---|---|
| `toolbook serve [--port 7777] [--data-dir DIR]` | Start the app |
| `toolbook validate data/ [--base-dir DIR]` | Validate data files (`--base-dir` also catches an edited command's `id` changing, by comparing against a checked-out copy of the PR base) |
| `toolbook sync [--data-dir DIR]` | Run one GitHub sync pass and exit — for cron/systemd timers; backup/restore itself is Settings → Backup in the UI |
| `toolbook new-id` | Generate a new command ID |
| `toolbook --version` | Show the version |

### ☁️ Daily GitHub sync

1. Clone the repo (or your fork): `git clone https://github.com/<you>/ToolBook`.
2. In **Settings → Sync**, choose the repo folder and enter a GitHub token (it is stored only in your OS keyring).
3. Turn sync on and pick a time (default 21:00).

Every day ToolBook writes new and edited commands to `data/tools/<tool>.json`, pushes them to the `data-sync` branch and opens a PR. Nothing is ever pushed straight to `main`. Targets, history and settings **never** leave your machine.

To sync even when the app is closed:

```bash
# Linux/macOS: crontab -e
0 21 * * * /usr/local/bin/toolbook sync
```

```powershell
# Windows
schtasks /Create /SC DAILY /ST 21:00 /TN ToolBookSync /TR "%LOCALAPPDATA%\ToolBook\toolbook.exe sync"
```

## 🗂️ Sections

| | Section | What's inside |
|---|---|---|
| 🛰️ | **Recon** | subfinder, amass, assetfinder, dnsx, theHarvester, waybackurls, gau, katana |
| 📡 | **Scanning** | nmap, masscan, rustscan, naabu, httpx |
| 🌐 | **Web** | ffuf, gobuster, feroxbuster, dirsearch, nikto, whatweb, wpscan, sqlmap |
| 💥 | **Exploitation & Post-exploitation** | metasploit, msfvenom, hydra, john, hashcat, netcat, impacket, linpeas |
| 🐞 | **Bug Bounty** | nuclei, dalfox, arjun, gf, qsreplace, interactsh |
| 🔗 | **Workflows** | Ready-made step-by-step chains |
| 🧰 | **Basic tools** | linux, git, docker, curl, jq, tmux, ssh |
| 📜 | **Wordlists & payloads** | SecLists, Assetnote, XSS / SQLi / SSTI samples |

Hierarchy: **Tool → Category → Command**. Every command carries a risk badge:
🟢 `passive` — doesn't touch the target · 🟡 `noisy` — active scanning · 🔴 `attack` — exploitation / brute force.

## 🔐 Security

- 🏠 `127.0.0.1` only: ToolBook is never exposed to the network.
- 🚫 Commands are never executed, only copied.
- 📵 No telemetry, analytics or CDNs: fonts and icons are embedded, it works fully offline.
- 🛡️ Strict CSP, CSRF protection, DNS-rebinding protection (Host header check).
- 🧼 All text and uploaded SVGs are sanitized against XSS.
- 🎯 Target values are validated against shell injection.
- 🔑 The GitHub token lives only in your OS keyring.
- 📦 Every release ships with checksums, an SBOM and build provenance.

Found a vulnerability? See [SECURITY.md](SECURITY.md) (private report via GitHub Security Advisories).

## 🤝 Contributing

Want to add a command or a tool? Great!

1. **Fork** the repo.
2. Add commands to `data/tools/<tool>.json` (or add them in ToolBook and either let Settings → Sync open a PR, or copy the file out of a downloaded backup — see [CONTRIBUTING.md](CONTRIBUTING.md)).
3. Validate locally: `make validate`.
4. Open a **Pull Request**.

CI checks automatically: JSON schema, categories, duplicates, required explanations, dangerous commands, and real IPs/domains/tokens. Examples use only `example.com` and `10.0.0.1`. The project owner reviews every PR and merges it by hand.

More: [CONTRIBUTING.md](CONTRIBUTING.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

## 🏗️ Tech stack

| Layer | Technology |
|---|---|
| Backend | Go (stdlib `net/http`) |
| Database | SQLite + FTS5 (pure Go driver) |
| Frontend | Next.js (static export) + TypeScript + Tailwind CSS |
| Fonts | Inter, JetBrains Mono (bundled) |
| Icons | Simple Icons, Lucide |
| Release | GoReleaser + GitHub Actions |

## 🗺️ Roadmap

- [x] P0: foundation, security, design system
- [x] P1–P2: data model, validator, API
- [x] P3–P5: UI, targets, adding commands, icons
- [x] P6–P7: workflows, backup, GitHub sync
- [x] P8: contribution CI
- [x] P9: seed data — 124 tools (31 in depth, 93 starter entries), 2000+ commands, 6 workflows
- [ ] P10: v1.0.0 release

## 📄 License

[MIT](LICENSE) © 2026/2027 **Omadbek Xusanboyev (Yescrypt)**

Simple Icons are CC0; brand marks belong to their owners.

---

<p align="center">
  <a href="https://github.com/Yescrypt" target="_blank" rel="noopener noreferrer"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-181717?style=for-the-badge&logo=github&logoColor=white"></a>
  <a href="https://www.linkedin.com/in/yescrypt" target="_blank" rel="noopener noreferrer"><img alt="LinkedIn" src="https://img.shields.io/badge/LinkedIn-0A66C2?style=for-the-badge&logo=linkedin&logoColor=white"></a>
  <a href="https://t.me/Altroon_agent" target="_blank" rel="noopener noreferrer"><img alt="Telegram" src="https://img.shields.io/badge/Telegram-26A5E4?style=for-the-badge&logo=telegram&logoColor=white"></a>
  <a href="https://t.me/CyberSecurityVakansiya" target="_blank" rel="noopener noreferrer"><img alt="Telegram Channel" src="https://img.shields.io/badge/Telegram%20Channel-229ED9?style=for-the-badge&logo=telegram&logoColor=white"></a>
</p>

<h3 align="center">✨ Yorqin Fikir, Yorqin Jamiyat ✨</h3>
<p align="center"><sub>Bright Mind, Bright Society</sub></p>
