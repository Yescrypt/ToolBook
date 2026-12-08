<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
-->
<img src="assets/banner.png" alt="ToolBook: offline command reference for pentest, bug bounty and CLI" width="100%">

<h1 align="center">ToolBook: offline pentest &amp; bug bounty command cheat sheet</h1>

<p align="center"><b>English</b> · <a href="README.uz.md">O'zbekcha</a></p>

<p align="center">
  <b>Stop googling the same nmap flags.</b> Type your target once, and 8,000+ commands fill themselves in. Copy, paste, done.<br><br>
  Offline command cheat sheet for pentest, bug bounty and everyday CLI tools.<br>
  8,000+ commands · readable explanations · one-click copy · everything on your own machine.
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
  <a href="#quick-start">Quick start</a> ·
  <a href="#features">Features</a> ·
  <a href="#what-is-included">What is included</a> ·
  <a href="#usage">Usage</a> ·
  <a href="#faq">FAQ</a> ·
  <a href="#security-and-privacy">Security</a> ·
  <a href="#contributing">Contributing</a>
</p>

---

**ToolBook** is a self-hosted, offline web app with **8,000+ ready-to-copy commands** for `nmap`, `ffuf`, `sqlmap`, `nuclei`, `hydra`, Metasploit and 490+ other security and command-line tools. Every command comes with a plain-language explanation in English and Uzbek. Enter your target once, the commands fill themselves in, and you press **Copy**. It never runs anything and sends nothing anywhere.

<p align="center">
  <img src="assets/demo.gif" alt="Demo: enter a target once, open a tool, read Info and copy a command, search every tool, explore the map and the collapsed sidebar" width="860">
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
- **Workflows.** Ready-made chains such as subdomains, then live hosts, then ports.
- **Map.** `/map` shows the whole library as an interactive tree (section → tool → category → command); click a command to copy it, **Info** explains it.
- **App window.** `toolbook start --app` opens a standalone window without browser tabs; the .deb adds ToolBook to the Linux application menu (`toolbook desktop` does it for user installs).
- **One-click updates.** When a new version is out, update from inside the app and it restarts itself (with apt it shows the command).
- **Full-text search** across all tools, plus keyboard shortcuts (press `?`).
- **Your own commands.** Add them with a form, or paste/upload JSON, which an AI assistant can prepare for you.
- **Your data stays yours.** Everything lives in a local SQLite database, with backup/restore, automatic daily copies and optional one-click backup to your own private GitHub repo (images and notes included).

<p>
  <img src="assets/screenshots/home-dark.png" alt="ToolBook dashboard: tools by section and the active target" width="49%">
  <img src="assets/screenshots/tool-light.png" alt="ToolBook ffuf page in the light theme, target filled in" width="49%">
  <img src="assets/screenshots/map-dark.png" alt="ToolBook map: the whole library as an interactive tree" width="49%">
  <img src="assets/screenshots/about-dark.png" alt="ToolBook About page" width="49%">
</p>

## What is included

495 tools and 8,000+ commands in 17 sections. 48 tools are covered in depth (50+ commands each); the rest are starter entries with an install command and a first useful command, ready to extend.

| Section | Tools |
|---|---|
| Recon (29) | Amass, Subfinder, Assetfinder, dnsx, Katana, GoSpider, httprobe, waybackurls, puredns, tlsx … |
| OSINT (55) | theHarvester, SpiderFoot, Sherlock, Photon, Metagoofil, Maltego, recon-ng, Shodan CLI … |
| Scanning (33) | Nmap, Masscan, RustScan, Naabu, httpx, ZMap, testssl.sh, sslscan, Lynis, onesixtyone … |
| Web (57) | ffuf, Gobuster, Feroxbuster, dirsearch, Nikto, WhatWeb, WPScan, sqlmap, XSStrike, OWASP ZAP, mitmproxy, jwt_tool … |
| Exploitation (23) | Metasploit, searchsploit, msfpc, Villain, Havoc, hoaxshell, LinPEAS, pspy … |
| Active Directory (20) | BloodHound.py, NetExec, Impacket, Evil-WinRM, kerbrute, Kerberoast, enum4linux-ng, mimikatz, AzureHound … |
| Passwords (15) | Hydra, John the Ripper, hashcat, Medusa, Ncrack, Patator, legba, crowbar … |
| Wireless (15) | aircrack-ng, wifite, Reaver, pixiewps, bully, Airgeddon, mdk3, cowpatty … |
| Network / MITM / tunnels (29) | Bettercap, ettercap, Responder, tcpdump, tshark, Chisel, ligolo-ng, sshuttle, socat, Netcat … |
| Social engineering (5) | GoPhish, SET, Evilginx2, Wifiphisher, Keybase |
| Forensics & reverse (40) | Ghidra, rizin, apktool, binwalk, Volatility 3, ExifTool, steghide, autopsy … |
| AI tools (8) | Gemini CLI, shell-gpt, HexStrike AI, CyberStrike, PentestGPT, Strix … |
| Bug bounty (19) | Nuclei, Dalfox, Arjun, gf, qsreplace, interactsh-client, Gitleaks, TruffleHog, subjack … |
| Basic tools (24) | curl, jq, Git, Docker, tmux, OpenSSH, OpenSSL, wget, rsync, Linux basics … |
| Linux commands (109) | ls, grep, find, awk, sed, chmod, ps, systemctl, journalctl, ip, ss, tar, vim, apt, iptables, ufw … every one with an options reference, grouped by topic on `/linux` |
| Wordlists (13) | SecLists, rockyou, Assetnote, FuzzDB, PayloadsAllTheThings, CeWL, crunch, CUPP … |
| Workflows (6) | Subdomains to live hosts, fast port scan then Nmap, content discovery, passive OSINT, wayback endpoints, service triage |

## Usage

1. Run `toolbook`. A short intro plays (click or press any key to skip), then the app opens; switch the language with `UZ / EN` at the top.
2. Enter a **target** at the top: IP, CIDR, domain, subdomain, URL, or upload a file with one domain per line.
3. Pick a tool in the sidebar (or press `/` to search), read **Info**, click **Copy** and paste it into your terminal.

Backups, GitHub backup and sharing, the security check, updates and the terminal commands are explained inside the app under **Settings → Help**.

## Add your own commands

Click **+ Add**:

- **One command** for an existing tool, with a form;
- **A new tool**, with its install commands and icon (you can even paste an image URL);
- **Add with JSON**: paste or upload JSON for many commands or a whole tool. The page repairs small mistakes, previews every row and shows duplicates before saving. It also contains a ready prompt you can give to any AI assistant to turn a cheat sheet or screenshot into valid JSON.

## FAQ

**Does ToolBook run the commands for me?** No. It only copies them.

**Does it work offline?** Yes. Fonts and icons are bundled. The only optional network features are the update check, GitHub backup/share, the security check (sends only package names and versions) and downloading an icon from a URL you paste; all can be left unused.

**Which systems are supported?** Linux and macOS (amd64, arm64) and Windows 10/11 (amd64).

**How do I update?** Run the install line again. With apt, `sudo apt update && sudo apt upgrade`.

**Where is my data?** `~/.config/ToolBook` on Linux, `~/Library/Application Support/ToolBook` on macOS, `%AppData%\ToolBook` on Windows. Updates never overwrite your own commands.

## Security and privacy

- Listens on `127.0.0.1` only; it is never exposed to the network.
- Commands are never executed, only copied.
- No telemetry, analytics or CDNs. Outgoing requests happen only when you use the update check, GitHub backup/share, the security check or icon-from-URL.
- Strict Content-Security-Policy, CSRF protection and a Host-header check against DNS rebinding.
- Text and uploaded SVGs are sanitized; target values are validated against shell injection.
- The GitHub token is stored in your OS keyring.
- Releases ship with SHA-256 checksums; the apt repository is GPG-signed.

Found a vulnerability? See [SECURITY.md](SECURITY.md).

## Other installation methods

**Windows without PowerShell.** Download `toolbook_<version>_windows_amd64.exe` from [Releases](https://github.com/Yescrypt/ToolBook/releases) and double-click it. Keep its window open while you use ToolBook. If SmartScreen warns about an unsigned program, choose **More info → Run anyway**.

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

**Verify a download:** `sha256sum -c SHA256SUMS --ignore-missing`

## Contributing

Contributions of commands and tools are welcome.

1. Fork the repository and add commands to `data/tools/<tool>.json` (format and tips: [CONTRIBUTING.md](CONTRIBUTING.md)).
2. Validate locally with `make validate`.
3. Open a pull request. CI checks the schema, duplicates, required explanations, dangerous commands and real IPs, domains or tokens. Examples use only `example.com` and `10.0.0.1`.

See also [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## License

[MIT](LICENSE) © 2026/2027 Omadbek Xusanboyev (Yescrypt). Simple Icons are CC0; brand marks belong to their owners.

---

Author: **Yescrypt** · [GitHub](https://github.com/Yescrypt) · [LinkedIn](https://www.linkedin.com/in/yescrypt) · [Telegram](https://t.me/Altroon_agent) · [Telegram channel](https://t.me/CyberSecurityVakansiya)
