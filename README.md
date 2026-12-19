<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
-->
<img src="assets/banner.png" alt="ToolBook: offline command reference for pentest, bug bounty and CLI" width="100%">

<h1 align="center">ToolBook: offline pentest &amp; bug bounty command cheat sheet</h1>

<p align="center"><b>English</b> · <a href="README.uz.md">O'zbekcha</a></p>

<p align="center">
  <b>Stop googling the same nmap flags.</b> Enter your target once to fill in matching placeholders. Copy, paste, done.<br><br>
  Offline command cheat sheet for pentest, bug bounty and everyday CLI tools.<br>
  <!-- catalogue:commands -->8,652<!-- /catalogue --> commands · readable explanations · one-click copy · everything on your own machine.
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
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#features">Features</a> ·
  <a href="#what-is-included">What is included</a> ·
  <a href="#usage">Usage</a> ·
  <a href="#faq">FAQ</a> ·
  <a href="#security-and-privacy">Security</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

**ToolBook** is a self-hosted, offline web app with **<!-- catalogue:commands -->8,652<!-- /catalogue --> ready-to-copy commands** across **<!-- catalogue:entries -->542<!-- /catalogue --> catalog entries**, including `nmap`, `ffuf`, `sqlmap`, `nuclei`, `hydra` and Metasploit. Every command comes with a plain-language explanation in English and Uzbek. Enter your target once, the commands fill themselves in, and you press **Copy**. ToolBook copies commands to your clipboard for manual use.

<p align="center">
  <a href="assets/demo.gif"><img src="assets/demo.gif" alt="ToolBook demo showing All tools, adding a target, opening curl, and visiting Map, Notes and Tool Center." width="100%"></a>
</p>

> [!WARNING]
> For authorized testing only. Use these commands on systems you own or have written permission to test. You are responsible for how you use them.

## Quick start

**Linux and macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/Yescrypt/ToolBook/main/get-toolbook.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
```

Then run `toolbook` (or the short `tbook`). It starts the app in the background and opens **http://127.0.0.1:7777** in your browser; the terminal stays free (`toolbook status`, `toolbook stop`). Both installers download the latest release, verify its SHA-256 checksum and install without administrator rights. Run the same line again to update; your data is kept. You can read the scripts first: [get-toolbook.sh](get-toolbook.sh), [install.ps1](install.ps1).

Prefer a different way? Windows without PowerShell (double-click the `.exe`), apt, Docker and building from source are under [Other installation methods](#other-installation-methods).

## Features

- **Copy-only.** Commands are copied to your clipboard. ToolBook never executes them.
- **Target auto-fill.** Enter an IP, CIDR, domain, subdomain, URL or a file of domains; `{{IP}}`, `{{DOMAIN}}` and the other placeholders fill themselves in, and matching commands move to the top.
- **Explained commands.** What it does, what each flag means, an example, in English and Uzbek (`UZ / EN` switch).
- **Risk labels.** Each command is `passive`, `noisy` or `attack`, so you know how loud it is before you run it.
- **Map.** `/map` shows the whole library as an interactive tree (section → tool → category → command); click a command to copy it, **Info** explains it.
- **App window.** `toolbook start --app` opens a standalone window without browser tabs; the .deb adds ToolBook to the Linux application menu (`toolbook desktop` does it for user installs).
- **One-click updates.** When a new version is out, update from inside the app and it restarts itself (with apt it shows the command).
- **Full-text search** across all tools, plus keyboard shortcuts (press `?`).
- **Your own commands.** Add them with a form, or paste/upload JSON, which an AI assistant can prepare for you.
- **Your data stays yours.** Catalogue data and notes live in a local SQLite database, with backup/restore, automatic daily copies and optional one-click backup to your own private GitHub repo (images and notes included).
- **Tool Center.** Compare tools by task, save a local inventory, create collections and installation plans, and track upstream releases and catalogue changes.

<p>
  <a href="assets/screenshots/home-dark.png"><img src="assets/screenshots/home-dark.png" alt="ToolBook dashboard: catalogue statistics and sections" width="49%"></a>
  <a href="assets/screenshots/tool-light.png"><img src="assets/screenshots/tool-light.png" alt="ToolBook ShellCheck reference in the light theme" width="49%"></a>
  <a href="assets/screenshots/map-dark.png"><img src="assets/screenshots/map-dark.png" alt="ToolBook map: the whole library as an interactive tree" width="49%"></a>
  <a href="assets/screenshots/about-dark.png"><img src="assets/screenshots/about-dark.png" alt="ToolBook About page" width="49%"></a>
</p>

## What is included

The catalogue includes <!-- catalogue:entries -->542<!-- /catalogue --> entries and <!-- catalogue:commands -->8,652<!-- /catalogue --> commands in <!-- catalogue:sections -->17<!-- /catalogue --> sections. <!-- catalogue:large-tools -->47<!-- /catalogue --> tools have at least 50 commands each.

| Section | Tools |
|---|---|
| Recon (<!-- catalogue:recon -->31<!-- /catalogue -->) | Amass, Subfinder, Assetfinder, dnsx, Katana, GoSpider, httprobe, waybackurls, puredns, tlsx … |
| OSINT (<!-- catalogue:osint -->51<!-- /catalogue -->) | theHarvester, SpiderFoot, Sherlock, Photon, Metagoofil, Maltego, recon-ng, Shodan CLI … |
| Scanning (<!-- catalogue:scanning -->39<!-- /catalogue -->) | Nmap, Masscan, RustScan, Naabu, httpx, ZMap, testssl.sh, sslscan, Lynis, onesixtyone … |
| Web (<!-- catalogue:web -->58<!-- /catalogue -->) | ffuf, Gobuster, Feroxbuster, dirsearch, Nikto, WhatWeb, WPScan, sqlmap, XSStrike, OWASP ZAP, mitmproxy, jwt_tool … |
| Exploitation (<!-- catalogue:exploitation -->23<!-- /catalogue -->) | Metasploit, searchsploit, msfpc, Villain, Havoc, hoaxshell, LinPEAS, pspy … |
| Active Directory (<!-- catalogue:ad -->20<!-- /catalogue -->) | BloodHound.py, NetExec, Impacket, Evil-WinRM, kerbrute, Kerberoast, enum4linux-ng, mimikatz, AzureHound … |
| Passwords (<!-- catalogue:passwords -->15<!-- /catalogue -->) | Hydra, John the Ripper, hashcat, Medusa, Ncrack, Patator, legba, crowbar … |
| Wireless (<!-- catalogue:wireless -->15<!-- /catalogue -->) | aircrack-ng, wifite, Reaver, pixiewps, bully, Airgeddon, mdk3, cowpatty … |
| Network / MITM / tunnels (<!-- catalogue:network -->29<!-- /catalogue -->) | Bettercap, ettercap, Responder, tcpdump, tshark, Chisel, ligolo-ng, sshuttle, socat, Netcat … |
| Social engineering (<!-- catalogue:social -->5<!-- /catalogue -->) | GoPhish, SET, Evilginx2, Wifiphisher, Keybase |
| Forensics & reverse (<!-- catalogue:forensics -->45<!-- /catalogue -->) | Ghidra, rizin, apktool, binwalk, Volatility 3, ExifTool, steghide, autopsy … |
| AI tools (<!-- catalogue:ai -->11<!-- /catalogue -->) | Gemini CLI, shell-gpt, HexStrike AI, CyberStrike, PentestGPT, Strix … |
| Bug bounty (<!-- catalogue:bugbounty -->19<!-- /catalogue -->) | Nuclei, Dalfox, Arjun, gf, qsreplace, interactsh-client, Gitleaks, TruffleHog, subjack … |
| Basic tools (<!-- catalogue:basic -->25<!-- /catalogue -->) | curl, jq, Git, Docker, tmux, OpenSSH, OpenSSL, wget, rsync, Linux basics … |
| Linux commands (<!-- catalogue:linux -->142<!-- /catalogue -->) | ls, grep, find, awk, sed, chmod, ps, systemctl, journalctl, ip, ss, tar, vim, apt, iptables, ufw … every one with an options reference, grouped by topic on `/linux` |
| Wordlists (<!-- catalogue:wordlists -->13<!-- /catalogue -->) | SecLists, rockyou, Assetnote, FuzzDB, PayloadsAllTheThings, CeWL, crunch, CUPP … |
| Workflows (<!-- catalogue:recipes -->6<!-- /catalogue --> recipes) | Legacy workflows retained in the catalogue. |

## Usage

1. Run `toolbook`. A short intro plays (click or press any key to skip), then the app opens; switch the language with `UZ / EN` at the top.
2. Enter a **target** at the top: IP, CIDR, domain, subdomain, URL, or upload a file with one domain per line.
3. Pick a tool in the sidebar (or press `/` to search), read **Info**, click **Copy** and paste it into your terminal.

Backups, GitHub backup and sharing, the security check, updates and the terminal commands are explained inside the app under **Settings → Help**.

### Book storage

Each PDF can be up to **500 MiB**. New PDFs live in the local data directory under `books/`. The app download includes the reader. Files you upload take up space on the disk that holds your library. The Books page shows stored PDF bytes and space saved. New PDFs are compressed losslessly when it reduces storage. Use **Optimize existing PDFs** for previously uploaded files. Reading and downloads return the original PDF bytes. Optimization temporarily needs room for a second copy.

For a separate drive, close ToolBook, move the contents of `books/` to a folder on that drive, and set `TOOLBOOK_BOOKS_DIR` to its absolute path before starting ToolBook again. Keep the folder available whenever you use the library. PDFs uploaded with the old SQLite storage continue to open. Replacing an old PDF moves the new file into the book folder and keeps its earlier notes.

### Share a book with the community

Open **Books → My library → Share books**, choose the books, and enter their public PDF URLs, publisher sources, and redistribution permissions. Review the metadata before submitting the GitHub PR. When it is merged, the books appear in **Community library** on all platforms. The PR contains catalogue metadata and public links. Local PDF files, highlights, and notes stay in your profile. Readers can save a PDF from its browser tab.

Use **Block sharing** on a book to exclude it from all new selections. For an already published entry, sign into the GitHub account that added it and choose **Request removal** in the community library. The listing is removed when that PR is merged.

### Full local backup

Stop ToolBook and run `toolbook backup NEW_DIRECTORY`. Use a new directory on another disk when possible. The copy contains the SQLite database, books (including an external book directory), uploaded icons and target files. Credentials are kept outside the copy. The ZIP and GitHub backups cover catalogue data and local records, with PDFs and uploaded target files kept in the local profile.

After transferring the backup, run `sha256sum -c SHA256SUMS` inside it on Linux, or `shasum -a 256 -c SHA256SUMS` on macOS. To open the copy, move it to your preferred location and run `toolbook serve --data-dir NEW_DIRECTORY --open`. Unset `TOOLBOOK_BOOKS_DIR` first so the copied PDFs are read from the new profile. Keep an untouched copy elsewhere if you intend to edit the restored profile.

## Add your own commands

Click **+ Add**:

- **One command** for an existing tool, with a form;
- **A new tool**, with its install commands and icon (you can even paste an image URL);
- **Add with JSON**: paste or upload JSON for many commands or a whole tool. The page repairs small mistakes, previews every row and shows duplicates before saving. It also contains a ready prompt you can give to any AI assistant to turn a cheat sheet or screenshot into valid JSON.

## FAQ

**Does ToolBook run the commands for me?** No. It only copies them.

**Does it work offline?** Yes. Fonts and icons are bundled. The only optional network features are the update check, GitHub backup/share, Tool Center release checks, the security check (sends only package names and versions) and downloading an icon from a URL you paste. Switch off automatic checks in Settings → Updates and Settings → Security for offline operation.

**Which systems are supported?** Linux and macOS (amd64, arm64) and Windows 10/11 (amd64).

**How do I update?** Run the install line again. With apt, `sudo apt update && sudo apt upgrade`.

**Where is my data?** `~/.config/ToolBook` on Linux, `~/Library/Application Support/ToolBook` on macOS, `%AppData%\ToolBook` on Windows. Updates never overwrite your own commands.

## Security and privacy

- Listens on `127.0.0.1` only; it is never exposed to the network.
- Commands are never executed, only copied.
- No analytics or CDNs. Update and dependency checks can run automatically and have independent switches. GitHub backup/share, Tool Center release checks and icon URL downloads also require a network connection.
- Strict Content-Security-Policy, CSRF protection and a Host-header check against DNS rebinding.
- Text and uploaded SVGs are sanitized; target values are validated against shell injection.
- The GitHub token is stored in your OS keyring.
- Releases ship with SHA-256 checksums; the apt repository is GPG-signed.

Found a vulnerability? See [SECURITY.md](SECURITY.md).

## Preview a release

`scripts/publish.sh --preview` exports and validates a temporary catalogue and reports the candidate counts and changed files. Set `TOOLBOOK_DATA_DIR` to choose the application database.

## Other installation methods

**Windows without PowerShell.** Download `toolbook_<version>_windows_amd64.exe` from [Releases](https://github.com/Yescrypt/ToolBook/releases) and double-click it. Keep its window open while you use ToolBook. Verify the asset before running it.

**Debian / Ubuntu / Kali (apt, updates with `sudo apt update`)**

```bash
curl -fsSL https://yescrypt.github.io/ToolBook/apt/toolbook.gpg | sudo tee /usr/share/keyrings/toolbook.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/toolbook.gpg] https://yescrypt.github.io/ToolBook/apt ./" | sudo tee /etc/apt/sources.list.d/toolbook.list
sudo apt update && sudo apt install toolbook
```

**Docker (amd64)**

```bash
docker run -d --name toolbook -p 127.0.0.1:7777:7777 -v toolbook:/data ghcr.io/yescrypt/toolbook:latest
```

**From source** (needs Go, Node.js 22+ and pnpm)

```bash
git clone https://github.com/Yescrypt/ToolBook.git && cd ToolBook && ./install.sh
```

**Verify a download:** `sha256sum -c SHA256SUMS --ignore-missing`. For releases with build provenance, run `gh attestation verify --repo Yescrypt/ToolBook PATH_TO_DOWNLOADED_FILE` to verify the artifact against the repository’s GitHub Actions build.

## Contributing

Contributions of commands and tools are welcome.

1. Fork the repository and add commands to `data/tools/<tool>.json` (format and tips: [CONTRIBUTING.md](CONTRIBUTING.md)).
2. Validate locally with `make validate`.
3. Open a pull request. CI checks the schema, duplicates, required explanations, dangerous commands and real IPs, domains or tokens. Examples use only `example.com` and `10.0.0.1`.

See also [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

[MIT](LICENSE) © 2026/2027 Omadbek Xusanboyev (oultris). Simple Icons are CC0; brand marks belong to their owners.

---

Author: **oultris** · [GitHub](https://github.com/Yescrypt) · [LinkedIn](https://www.linkedin.com/in/oultris) · [Telegram](https://t.me/oultris_agent) · [Telegram channel](https://t.me/CyberSecurityVakansiya)
