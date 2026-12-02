<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 outis (Yescrypt). MIT License.
-->

<p align="center">
<img width="1672" height="941" alt="image" src="https://github.com/user-attachments/assets/17aebdfe-1769-430d-b341-abc61b642c7a" />
</p>

<h1 align="center">📚 ToolBook</h1>

<p align="center"><a href="README.uz.md">🇺🇿 O'zbekcha</a> · <b>🇬🇧 English</b></p>

<p align="center">
  <b>A local command book for pentest, bug bounty and everyday CLI tools.</b><br>
  Over 2,000 commands · readable explanations · one-click copy · everything on your own machine.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-38BDF8?style=for-the-badge&labelColor=0B1220"></a>
  <img alt="Platforms" src="https://img.shields.io/badge/Linux%20·%20macOS%20·%20Windows-supported-22C55E?style=for-the-badge&labelColor=0B1220">
  <a href="https://github.com/Yescrypt/ToolBook/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/Yescrypt/ToolBook?style=for-the-badge&color=E0A84F&labelColor=0B1220"></a>
  <img alt="Offline" src="https://img.shields.io/badge/100%25-offline-111A2E?style=for-the-badge">
</p>

<p align="center">
  <a href="#-features">Features</a> ·
  <a href="#-installation">Installation</a> ·
  <a href="#-usage">Usage</a> ·
  <a href="#-security">Security</a> ·
  <a href="#-contributing">Contributing</a>
</p>

---

> [!WARNING]
> **For authorized use only.** Use the commands in ToolBook only on systems you own or have written permission to test. Unauthorized use is illegal, and responsibility lies with the user.

## 💡 What is ToolBook?

Hundreds of `nmap` flags, `ffuf` filters, `sqlmap` tampers, forgotten `git` commands… You don't have to memorize them.

**ToolBook** is a web app that runs on your own computer. Every tool has its own page with ready-made commands, each with a **readable explanation** in English and Uzbek: what it does, what the flags mean, an example. Enter your target once, the commands fill themselves in, and you just hit **Copy**.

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

## ✨ Features

- ⧉ **Copy-only** — commands are copied, never run by the app.
- 🎯 **Auto-fill** — enter an IP, domain, URL or a file of domains once; `{{IP}}`, `{{DOMAIN}}` and friends fill themselves in.
- 🌍 **Bilingual explanations** — every command explained in English and Uzbek (`UZ / EN` switch).
- 🟢🟡🔴 **Risk badge** — `passive`, `noisy` or `attack`, so you see how loud a command is before you run it.
- 🔗 **Workflows** — ready-made step-by-step chains (subdomains → live hosts → ports …).
- ➕ **Your own commands** — add them with a form, or paste/upload JSON (an AI can prepare it for you).
- 💾 **Safe data** — backup/restore, automatic daily copies, optional daily GitHub sync.
- 🔎 **Fast search** and keyboard shortcuts (press `?` in the app).

## 📦 Installation

ToolBook is a single file: nothing else to install. Run one line, then type `toolbook`.

### 🐧🍎 Linux & macOS

```bash
curl -fsSL https://raw.githubusercontent.com/Yescrypt/ToolBook/main/get-toolbook.sh | sh
```

It picks the right build for your system, **verifies its checksum** and installs `toolbook` into `~/.local/bin` (no `sudo`). Run the same line later to update; your data is kept.

### 🪟 Windows

Press the Windows key, type `PowerShell`, press Enter, paste and press Enter:

```powershell
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
```

It downloads the latest release, **verifies its checksum**, installs it, adds the `toolbook` command and a Start Menu shortcut, and starts ToolBook. (You can read the script first: [install.ps1](install.ps1).)

**No PowerShell?** Download `toolbook_<version>_windows_amd64.exe` from [Releases](https://github.com/Yescrypt/ToolBook/releases) and double-click it. Keep its window open while you use ToolBook. If SmartScreen warns about an unsigned program, click **More info → Run anyway**.

<details>
<summary>Other ways: apt, Docker, build from source</summary>

**Debian / Ubuntu / Kali (updates through `sudo apt update`)**

```bash
curl -fsSL https://yescrypt.github.io/ToolBook/apt/toolbook.gpg | sudo tee /usr/share/keyrings/toolbook.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/toolbook.gpg] https://yescrypt.github.io/ToolBook/apt ./" | sudo tee /etc/apt/sources.list.d/toolbook.list
sudo apt update && sudo apt install toolbook
```

**Docker** (amd64)

```bash
docker run -d --name toolbook -p 127.0.0.1:7777:7777 -v toolbook:/data ghcr.io/yescrypt/toolbook:latest
```

**Build from source** (needs Go, Node.js 22+, pnpm)

```bash
git clone https://github.com/Yescrypt/ToolBook.git && cd ToolBook && ./install.sh
```

**Verify a download:** `sha256sum -c SHA256SUMS --ignore-missing`

</details>

## 🚀 Usage

1. Run **`toolbook`**. Your browser opens **http://127.0.0.1:7777**. On first launch accept the "authorized use only" notice and pick a language.
2. Type your **🎯 Target** at the top: an IP, CIDR, domain, subdomain, URL, or upload a file of domains. Commands fill in and matching ones move to the top.
3. Pick a tool from the sidebar (or press `/` to search), read **ⓘ Info**, click **⧉ Copy** and paste it into your terminal.
4. To add your own, click **+ Add**: one command, a new tool, or paste a JSON.

Backup & restore, daily GitHub sync, updates and the terminal commands are explained inside the app: **Settings → Help**.

## 🔐 Security

- 🏠 Listens on `127.0.0.1` only; it is never exposed to the network.
- 🚫 Commands are never executed, only copied.
- 📵 No telemetry, analytics or CDNs; fonts and icons are embedded and it works offline. The only outgoing requests are ones you trigger or can switch off: the update check (Settings → Updates), the optional GitHub sync, and downloading an icon from a URL you paste.
- 🛡️ Strict CSP, CSRF protection and a Host-header check against DNS rebinding.
- 🧼 All text and uploaded SVGs are sanitized; target values are validated against shell injection.
- 🔑 The GitHub token is stored only in your OS keyring.
- 📦 Releases ship with SHA-256 checksums; the apt repository is GPG-signed.

Found a vulnerability? See [SECURITY.md](SECURITY.md).

## 🤝 Contributing

Want to add a command or a tool?

1. **Fork** the repo and add commands to `data/tools/<tool>.json` (see [CONTRIBUTING.md](CONTRIBUTING.md) for the format and for exporting what you added in the app).
2. Validate locally: `make validate`.
3. Open a **Pull Request**. CI checks the schema, duplicates, required explanations, dangerous commands and real IPs/domains/tokens; examples use only `example.com` and `10.0.0.1`.

More: [CONTRIBUTING.md](CONTRIBUTING.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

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
