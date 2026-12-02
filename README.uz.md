<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 outis (Yescrypt). MIT License.
-->

<p align="center">
  <!-- BANNER: generatsiya qilingan rasmni assets/banner.png ga qo'ying va pastdagi src ni banner.png ga almashtiring (tavsiya: 1280×400) -->
  <img src="assets/banner.svg" alt="ToolBook banner" width="100%">
</p>

<h1 align="center">📚 ToolBook</h1>

<p align="center"><b>🇺🇿 O'zbekcha</b> · <a href="README.md">🇬🇧 English</a></p>

<p align="center">
  <b>Pentest, bug bounty va kundalik CLI toollar uchun lokal buyruqlar kitobi.</b><br>
  Minglab buyruq · o'zbekcha tushuntirish · bir bosishda nusxalash · hammasi o'z kompyuteringizda.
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
  <a href="#-imkoniyatlar">Imkoniyatlar</a> ·
  <a href="#-ornatish">O'rnatish</a> ·
  <a href="#-foydalanish">Foydalanish</a> ·
  <a href="#-bolimlar">Bo'limlar</a> ·
  <a href="#-xavfsizlik">Xavfsizlik</a> ·
  <a href="#-hissa-qoshish">Hissa qo'shish</a>
</p>

---

> [!WARNING]
> **Faqat ruxsat etilgan foydalanish uchun.** ToolBook'dagi buyruqlarni faqat o'zingizga tegishli yoki yozma ruxsat olgan tizimlarda ishlating. Ruxsatsiz foydalanish qonunga zid, javobgarlik foydalanuvchining o'zida.

## 💡 ToolBook nima?

`nmap`ning yuzlab flaglari, `ffuf`ning filtrlari, `sqlmap`ning tamper'lari, `git`ning unutilgan buyruqlari… Ularni eslab qolish shart emas.

**ToolBook** — kompyuteringizda ishlaydigan chiroyli veb-ilova. Har bir tool uchun alohida sahifa, ichida kategoriyalar va minglab tayyor buyruqlar. Har bir buyruqning **o'zbekcha tushuntirishi** bor: nima qiladi, har bir flag nimani bildiradi, misol qanday. Targetni bir marta kiritasiz, buyruqlar avtomatik to'ldiriladi, siz esa faqat **Copy** bosasiz.

```text
🎯 Target: example.com

  nmap › Port skanerlash                                         🟡 noisy
  ┌─────────────────────────────────────────────────────────────────────┐
  │ $ nmap -sV -p 1-1000 example.com                                    │
  └─────────────────────────────────────────────────────────────────────┘
                                              ☆   ⓘ Info   ⧉ Copy
  ⓘ  Ochiq portlarda qaysi servis va versiya ishlayotganini aniqlaydi.
     -sV  Servis versiyasini aniqlash
     -p   Skanerlanadigan portlar
```

<!-- SCREENSHOTS: assets/screenshot-dark.png va assets/screenshot-light.png tayyor bo'lganda shu yerga qo'shing -->

## ✨ Imkoniyatlar

| | Imkoniyat | Tavsif |
|---|---|---|
| ♾️ | **Cheksiz buyruqlar** | Bitta toolda 1000–2000+, jami ~1 000 000 tagacha. SQLite FTS5 bilan bir zumda qidiruv. |
| 🇺🇿 | **O'zbekcha tushuntirish** | Har bir buyruq va flag o'zbek tilida izohlangan. Inglizcha ham bor, UI'da `UZ / EN` toggle. |
| 🎯 | **Avto-to'ldirish** | IP, domen, subdomen yoki `domains.txt` kiriting: `{{DOMAIN}}`, `{{IP}}` kabi placeholder'lar o'zi to'ladi. |
| 🔎 | **Targetga mos saralash** | Kiritilgan target turiga mos buyruqlar ro'yxat boshida chiqadi. |
| ⧉ | **Copy-only** | Buyruqlar faqat nusxalanadi, ilova hech qachon ularni ishga tushirmaydi. |
| ⓘ | **Info tugmasi** | Har bir qatorda tushuntirish: nima qiladi, flaglar, misol, eslatma. |
| 🟢🟡🔴 | **Risk belgisi** | `passive` / `noisy` / `attack`: buyruq qanchalik "shovqinli" ekanini darhol ko'rasiz. |
| 🏷️ | **Teglar** | `real`, `beginner`, `noisy`, `stealth` bo'yicha filtr. |
| 🔗 | **Workflow'lar** | Tartiblangan zanjirlar: subdomenlar → tirik hostlar → nuclei. Hammasini bir bosishda nusxalash. |
| 🧰 | **Tool kartasi** | O'rnatish buyruqlari (`apt`, `brew`, `go install` …), rasmiy sayt, GitHub, qo'llab-quvvatlanadigan OS. |
| 🖼️ | **Ikonlar** | O'zingiz yuklagan ikon, Simple Icons'dan avtomatik ikon yoki chiroyli harfli avatar. |
| ➕ | **O'z buyruqlaringiz** | Ilovaning o'zida qo'shing va tahrirlang, hammasi bazada saqlanadi, yo'qolmaydi. |
| ☁️ | **GitHub'ga kunlik sync** | Yangi buyruqlar har kuni alohida branch'ga push qilinib, PR ochiladi. Kompyuter buzilsa ham ma'lumot GitHub'da qoladi. |
| 💾 | **Backup va eksport** | Bitta zip bilan zaxira va tiklash, Markdown/PDF cheat-sheet. |
| ⭐ | **Sevimlilar va tarix** | Ko'p ishlatiladigan buyruqlar doim qo'l ostida. |
| 📄 | **Pagination** | Har sahifada 100 ta buyruq, raqamli sahifalar. Cheksiz scroll yo'q, adashib qolmaysiz. |
| ⌨️ | **Klaviatura** | `/` qidiruv, `j`/`k` qatorlar, `c` nusxalash, `i` info, `f` sevimli. |
| 🌗 | **Dark va light** | "Odyssey" palitrasi: chuqur ko'k fon, bronza-oltin va dengiz ko'ki aksentlar. |
| 📱 | **Responsive** | Kompyuter, planshet va telefonda qulay. |

## 💻 Qo'llab-quvvatlanadigan OS

| OS | Arxitektura | Fayl |
|---|---|---|
| 🐧 **Linux** (Ubuntu, Debian, Kali, Parrot, Arch, Fedora …) | `amd64`, `arm64` | `toolbook_<versiya>_linux_<arch>` |
| 🍎 **macOS** 12+ (Intel va Apple Silicon) | `amd64`, `arm64` | `toolbook_<versiya>_darwin_<arch>` |
| 🪟 **Windows** 10 / 11 | `amd64` | `toolbook_<versiya>_windows_amd64.exe` |
| 🐳 **Docker** | `amd64`, `arm64` | `ghcr.io/yescrypt/toolbook` |

Brauzer: Chrome, Edge, Firefox, Safari, Brave (oxirgi versiyalar).

## 📦 O'rnatish

ToolBook bitta fayl: hech qanday Node.js, Python yoki baza o'rnatish shart emas.


### 🐧 Debian / Ubuntu / Kali (tavsiya — yangilanishlar `sudo apt update` bilan keladi)

```bash
curl -fsSL https://yescrypt.github.io/ToolBook/apt/toolbook.gpg | sudo tee /usr/share/keyrings/toolbook.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/toolbook.gpg] https://yescrypt.github.io/ToolBook/apt ./" | sudo tee /etc/apt/sources.list.d/toolbook.list
sudo apt update && sudo apt install toolbook
toolbook            # serverni ishga tushiradi va brauzerni ochadi
```

Keyin `sudo apt update && sudo apt upgrade` yangi versiya **va yangi tool/buyruqlarni** olib keladi.
O'zingiz qo'shgan buyruqlar, tahrirlar, targetlar va sevimlilar yangilanishda hech qachon tegilmaydi.

### 🐧 Linux (any distro, manual)

```bash
# amd64 uchun; arm64 bo'lsa nomdagi amd64 ni arm64 ga almashtiring
VERSION=$(curl -s https://api.github.com/repos/Yescrypt/ToolBook/releases/latest | grep -oP '"tag_name": "v\K[^"]+')
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/toolbook_${VERSION}_linux_amd64"
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/SHA256SUMS"
sha256sum --ignore-missing -c SHA256SUMS
sudo install -m 755 "toolbook_${VERSION}_linux_amd64" /usr/local/bin/toolbook
toolbook --version
```

### 🍎 macOS

```bash
# Apple Silicon (M1–M4) uchun arm64, Intel uchun amd64
VERSION=$(curl -s https://api.github.com/repos/Yescrypt/ToolBook/releases/latest | sed -n 's/.*"tag_name": "v\([^"]*\)".*/\1/p')
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/toolbook_${VERSION}_darwin_arm64"
curl -LO "https://github.com/Yescrypt/ToolBook/releases/download/v${VERSION}/SHA256SUMS"
shasum -a 256 -c SHA256SUMS --ignore-missing
xattr -d com.apple.quarantine "toolbook_${VERSION}_darwin_arm64" 2>/dev/null   # Gatekeeper ogohlantirishini olib tashlash
sudo install -m 755 "toolbook_${VERSION}_darwin_arm64" /usr/local/bin/toolbook
toolbook --version
```

### 🪟 Windows

**Eng oson yo'l — bitta qator.** Windows tugmasini bosing, `PowerShell` deb yozing, Enter bosing, quyidagini qo'yib Enter bosing:

```powershell
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
```

U oxirgi release'ni yuklaydi, **checksum'ini tekshiradi**, `%LOCALAPPDATA%\ToolBook` ga o'rnatadi, `toolbook` buyrug'ini qo'shadi, Start menyusida yorliq yaratadi va ToolBook'ni ishga tushiradi (brauzerda ochiladi). Keyinroq yangilash uchun xuddi shu qatorni qayta ishga tushiring, ma'lumotlaringiz saqlanadi.

**PowerShell ishlatmoqchi emasmisiz?** [Releases](https://github.com/Yescrypt/ToolBook/releases) sahifasidan `toolbook_<versiya>_windows_amd64.exe` ni yuklab oling va **ikki marta bosing**: oyna ochiladi, ToolBook ishga tushadi va brauzer ochiladi. ToolBook bilan ishlayotganda o'sha oynani yopmang, yopsangiz dastur to'xtaydi. Windows SmartScreen imzosiz dastur haqida ogohlantirishi mumkin: **More info → Run anyway** ni bosing.

<details>
<summary>Skriptni avval o'qimoqchimisiz yoki qo'lda o'rnatmoqchimisiz?</summary>

```powershell
# ishga tushirishdan oldin o'qib chiqish
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 -OutFile install.ps1
notepad install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1

# yoki har bir qadamni o'zingiz bajaring
$v   = (Invoke-RestMethod https://api.github.com/repos/Yescrypt/ToolBook/releases/latest).tag_name.TrimStart('v')
$dir = "$env:LOCALAPPDATA\ToolBook"; New-Item -ItemType Directory -Force $dir | Out-Null
$base = "https://github.com/Yescrypt/ToolBook/releases/download/v$v"
Invoke-WebRequest "$base/toolbook_${v}_windows_amd64.exe" -OutFile "$dir\toolbook.exe"
Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$dir\SHA256SUMS"
$want = ((Select-String "windows_amd64.exe" "$dir\SHA256SUMS").Line -split '\s+')[0]
if ((Get-FileHash "$dir\toolbook.exe").Hash.ToLower() -ne $want) { throw "checksum mos kelmadi - ishga tushirmang" }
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

> Port faqat `127.0.0.1` ga ochiladi: ToolBook tarmoqqa chiqmaydi.

### 🛠️ Manba koddan yig'ish

Kerak bo'ladi: Go (oxirgi stable), Node.js 22+, pnpm.

```bash
git clone https://github.com/Yescrypt/ToolBook.git
cd ToolBook
make build          # web interfeysni yig'adi va bitta binary ichiga joylaydi
./toolbook --version
```

### ✅ Yuklab olingan faylni tekshirish

```bash
sha256sum -c SHA256SUMS --ignore-missing
```

## 🚀 Foydalanish

### 1. Ishga tushirish

```bash
toolbook serve --open
```

Brauzerda **http://127.0.0.1:7777** ochiladi. Birinchi marta "faqat ruxsat etilgan foydalanish" ogohlantirishini qabul qilasiz va tilni tanlaysiz.

### 2. Target kiritish

Yuqoridagi **🎯 Target** maydoniga kiriting:

| Tur | Misol |
|---|---|
| IP | `10.0.0.1` |
| CIDR | `10.0.0.0/24` |
| Domen | `example.com` |
| Subdomen | `api.example.com` |
| URL | `https://example.com/login` |
| Fayl | `domains.txt` yuklang (har qatorda bitta domen) |

Shu zahoti barcha buyruqlarda `{{IP}}`, `{{DOMAIN}}`, `{{FILE}}` va boshqalar to'ldiriladi. Mos buyruqlar ro'yxat boshiga chiqadi.

### 3. Topish, o'qish, nusxalash

- Chap paneldan bo'lim → tool → kategoriyani tanlang yoki `/` bosib qidiring.
- **ⓘ Info** bosing va tushuntirishni o'qing.
- **⧉ Copy** bosing va terminalga qo'ying.

### 4. O'z buyrug'ingizni qo'shish

**➕ Qo'shish** tugmasini bosing, tool va kategoriyani tanlang, buyruq, tushuntirish (o'zbekcha yoki inglizcha), risk va teglarni kiriting. Dublikat bo'lsa ToolBook darhol aytadi.

### ⌨️ Klaviatura

| Tugma | Amal | Tugma | Amal |
|---|---|---|---|
| `/` | Qidiruv | `c` | Nusxalash |
| `j` / `k` | Keyingi / oldingi qator | `i` | Info |
| `[` / `]` | Oldingi / keyingi sahifa | `f` | Sevimli |
| `t` | Target | `?` | Barcha shortcutlar |
| `Esc` | Yopish | | |

### 🧑‍💻 CLI

| Buyruq | Vazifa |
|---|---|
| `toolbook serve [--port 7777] [--data-dir DIR]` | Ilovani ishga tushirish |
| `toolbook validate data/ [--base-dir DIR]` | Data fayllarni tekshirish (`--base-dir` — PR base'ning tekshirilgan nusxasi bilan solishtirib, buyruq ID'sining o'zgarganini ham ushlaydi) |
| `toolbook sync [--data-dir DIR]` | Bir martalik GitHub sync (cron/systemd timer uchun); zaxira/tiklash — ilovada Settings → Backup |
| `toolbook new-id` | Yangi buyruq ID |
| `toolbook --version` | Versiya |

### ☁️ GitHub'ga kunlik sync

1. Repo'ni (yoki fork'ingizni) clone qiling: `git clone https://github.com/<siz>/ToolBook`.
2. **Settings → Sync** bo'limida repo papkasini tanlang va GitHub tokenni kiriting (u faqat OS keyring'da saqlanadi).
3. Sync'ni yoqing va vaqtni belgilang (default 21:00).

ToolBook har kuni yangi va o'zgargan buyruqlarni `data/tools/<tool>.json` fayllariga yozadi, `data-sync` branch'ga push qiladi va PR ochadi. `main` ga to'g'ridan-to'g'ri hech narsa tushmaydi. Targetlar, tarix va sozlamalar **hech qachon** GitHub'ga chiqmaydi.

Ilova yopiq bo'lsa ham sync ishlashini istasangiz:

```bash
# Linux/macOS: crontab -e
0 21 * * * /usr/local/bin/toolbook sync
```

```powershell
# Windows
schtasks /Create /SC DAILY /ST 21:00 /TN ToolBookSync /TR "%LOCALAPPDATA%\ToolBook\toolbook.exe sync"
```

## 🗂️ Bo'limlar

| | Bo'lim | Nimalar bor |
|---|---|---|
| 🛰️ | **Recon** | subfinder, amass, assetfinder, dnsx, theHarvester, waybackurls, gau, katana |
| 📡 | **Scanning** | nmap, masscan, rustscan, naabu, httpx |
| 🌐 | **Web** | ffuf, gobuster, feroxbuster, dirsearch, nikto, whatweb, wpscan, sqlmap |
| 💥 | **Exploitation & Post-exploitation** | metasploit, msfvenom, hydra, john, hashcat, netcat, impacket, linpeas |
| 🐞 | **Bug Bounty** | nuclei, dalfox, arjun, gf, qsreplace, interactsh |
| 🔗 | **Workflows** | Tayyor bosqichma-bosqich zanjirlar |
| 🧰 | **Basic tools** | linux, git, docker, curl, jq, tmux, ssh |
| 📜 | **Wordlists & payloads** | SecLists, Assetnote, XSS / SQLi / SSTI namunalari |

Hierarxiya: **Tool → Kategoriya → Buyruq**. Har bir buyruqda risk belgisi:
🟢 `passive` — targetga tegmaydi · 🟡 `noisy` — aktiv skan · 🔴 `attack` — ekspluatatsiya / brute-force.

## 🔐 Xavfsizlik

- 🏠 Faqat `127.0.0.1`: ToolBook tashqi tarmoqqa ochilmaydi.
- 🚫 Buyruqlar hech qachon ishga tushirilmaydi, faqat nusxalanadi.
- 📵 Telemetriya, analytics, CDN yo'q: fontlar va ikonlar binary ichida, internetsiz ishlaydi.
- 🛡️ Qattiq CSP, CSRF himoyasi, DNS rebinding himoyasi (Host tekshiruvi).
- 🧼 Har qanday matn va yuklangan SVG XSS'dan tozalanadi.
- 🎯 Target qiymatlari shell injection'ga qarshi tekshiriladi.
- 🔑 GitHub token faqat OS keyring'da saqlanadi.
- 📦 Har bir release'da checksum, SBOM va build provenance.

Zaiflik topsangiz: [SECURITY.md](SECURITY.md) (GitHub Security Advisories orqali yopiq xabar).

## 🤝 Hissa qo'shish

Yangi buyruq yoki tool qo'shmoqchimisiz? Juda yaxshi!

1. Repo'ni **fork** qiling.
2. `data/tools/<tool>.json` ga buyruq qo'shing (yoki ToolBook'da qo'shib, Settings → Sync orqali PR ochilishini kutib turing, yoki yuklab olingan backup ichidan faylni chiqarib oling — [CONTRIBUTING.md](CONTRIBUTING.md) ga qarang).
3. Lokal tekshiring: `make validate`.
4. **Pull Request** oching.

CI avtomatik tekshiradi: JSON schema, kategoriya, dublikatlar, tushuntirish borligi, xavfli buyruqlar, real IP/domen/tokenlar. Misollarda faqat `example.com` va `10.0.0.1` ishlatiladi. Har bir PR'ni loyiha egasi ko'rib chiqib, qo'lda merge qiladi.

Batafsil: [CONTRIBUTING.md](CONTRIBUTING.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

## 🏗️ Texnologiyalar

| Qatlam | Texnologiya |
|---|---|
| Backend | Go (stdlib `net/http`) |
| Baza | SQLite + FTS5 (pure Go driver) |
| Frontend | Next.js (static export) + TypeScript + Tailwind CSS |
| Fontlar | Inter, JetBrains Mono (lokal) |
| Ikonlar | Simple Icons, Lucide |
| Release | GoReleaser + GitHub Actions |

## 🗺️ Yo'l xaritasi

- [x] P0: asos, xavfsizlik, design system
- [x] P1–P2: ma'lumot modeli, validator, API
- [x] P3–P5: interfeys, targetlar, buyruq qo'shish, ikonlar
- [x] P6–P7: workflow'lar, backup, GitHub sync
- [x] P8: contribution CI
- [x] P9: seed data — 124 ta tool (31 tasi chuqur, 93 tasi boshlang'ich), 2000+ buyruq, 6 ta workflow
- [ ] P10: v1.0.0 release

## 📄 Litsenziya

[MIT](LICENSE) © 2026/2027 **Omadbek Xusanboyev (Yescrypt)**

Simple Icons ikonlari CC0 litsenziyasida; brend belgilari o'z egalariga tegishli.

---

<p align="center">
  <a href="https://github.com/Yescrypt" target="_blank" rel="noopener noreferrer"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-181717?style=for-the-badge&logo=github&logoColor=white"></a>
  <a href="https://www.linkedin.com/in/yescrypt" target="_blank" rel="noopener noreferrer"><img alt="LinkedIn" src="https://img.shields.io/badge/LinkedIn-0A66C2?style=for-the-badge&logo=linkedin&logoColor=white"></a>
  <a href="https://t.me/Altroon_agent" target="_blank" rel="noopener noreferrer"><img alt="Telegram" src="https://img.shields.io/badge/Telegram-26A5E4?style=for-the-badge&logo=telegram&logoColor=white"></a>
  <a href="https://t.me/CyberSecurityVakansiya" target="_blank" rel="noopener noreferrer"><img alt="Telegram Channel" src="https://img.shields.io/badge/Telegram%20Channel-229ED9?style=for-the-badge&logo=telegram&logoColor=white"></a>
</p>

<h3 align="center">✨ Yorqin Fikir, Yorqin Jamiyat ✨</h3>
