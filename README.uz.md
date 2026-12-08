<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
-->

<img src="assets/banner.png" alt="ToolBook: pentest, bug bounty va CLI uchun oflayn buyruqlar kitobi" width="100%">

<h1 align="center">ToolBook: oflayn pentest va bug bounty buyruqlar shpargalkasi</h1>

<p align="center"><a href="README.md">English</a> · <b>O'zbekcha</b></p>

<p align="center">
  <b>Bitta nmap flagini har safar Google'dan qidirishni bas qiling.</b> Targetni bir marta kiriting, 8000+ buyruq o'zi to'ldiriladi. Nusxalang, joylang, tamom.<br><br>
  Pentest, bug bounty va kundalik CLI vositalari uchun oflayn buyruqlar shpargalkasi.<br>
  8000+ buyruq · tushunarli izohlar · bir bosishda nusxalash · hammasi o'z kompyuteringizda.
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
  <a href="#tez-boshlash">Tez boshlash</a> ·
  <a href="#imkoniyatlar">Imkoniyatlar</a> ·
  <a href="#tarkibida-nima-bor">Tarkibida nima bor</a> ·
  <a href="#foydalanish">Foydalanish</a> ·
  <a href="#kop-soraladigan-savollar">Savollar</a> ·
  <a href="#xavfsizlik-va-maxfiylik">Xavfsizlik</a> ·
  <a href="#hissa-qoshish">Hissa qo'shish</a>
</p>

---

**ToolBook** — o'z kompyuteringizda ishlaydigan, oflayn veb-ilova: `nmap`, `ffuf`, `sqlmap`, `nuclei`, `hydra`, Metasploit va yana 490 dan ortiq xavfsizlik va buyruq qatori vositalari uchun **8000 dan ortiq tayyor buyruq**. Har bir buyruqning o'zbekcha va inglizcha tushunarli izohi bor. Targetni bir marta kiritasiz, buyruqlar o'zi to'ldiriladi, siz **Copy** bosasiz. Ilova hech narsani ishga tushirmaydi va hech qayerga ma'lumot yubormaydi.

<p align="center">
  <img src="assets/demo.gif" alt="Demo: targetni bir marta kiriting, tool'ni oching, Info'ni o'qing va buyruqni nusxalang, hamma tool'lar bo'ylab qidiring, xarita va yig'ilgan menyuni ko'ring" width="860">
</p>

> [!WARNING]
> Faqat ruxsat etilgan testlar uchun. Buyruqlarni o'zingizga tegishli yoki yozma ruxsat olgan tizimlarda ishlating. Ulardan qanday foydalanish uchun javobgarlik sizda.

## Tez boshlash

**Linux va macOS**

```bash
curl -fsSL https://raw.githubusercontent.com/Yescrypt/ToolBook/main/get-toolbook.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
```

Keyin `toolbook` (yoki qisqa `tbook`) ni ishga tushiring: ilova fonda ishga tushadi, brauzerda **http://127.0.0.1:7777** ochiladi, terminal band bo'lmaydi (`toolbook status`, `toolbook stop`). Ikkala o'rnatuvchi ham oxirgi release'ni yuklaydi, SHA-256 checksum'ini tekshiradi va administrator huquqisiz o'rnatadi. Yangilash uchun shu qatorni qayta ishga tushiring, ma'lumotlaringiz saqlanadi. Skriptlarni avval o'qishingiz mumkin: [get-toolbook.sh](get-toolbook.sh), [install.ps1](install.ps1).

Boshqa yo'l kerakmi? PowerShell'siz Windows (`.exe` ni ikki marta bosish), apt, Docker va manbadan yig'ish [Boshqa o'rnatish usullari](#boshqa-ornatish-usullari) bo'limida.

## Imkoniyatlar

- **Faqat nusxalash.** Buyruqlar buferga nusxalanadi. ToolBook ularni hech qachon bajarmaydi.
- **Target avto-to'ldirish.** IP, CIDR, domen, subdomen, URL yoki domenlar faylini kiriting; `{{IP}}`, `{{DOMAIN}}` va boshqa o'rinbosarlar o'zi to'ldiriladi, mos buyruqlar tepaga chiqadi.
- **Tushuntirilgan buyruqlar.** Nima qiladi, har bir flag nimani bildiradi, misol, o'zbekcha va inglizcha (`UZ / EN` tugmasi).
- **Risk belgilari.** Har bir buyruq `passive`, `noisy` yoki `attack`: ishga tushirishdan oldin qanchalik "shovqinli" ekanini bilasiz.
- **Workflow'lar.** Tayyor zanjirlar: subdomenlar, keyin jonli hostlar, keyin portlar.
- **Xarita.** `/map`: butun kutubxona interaktiv daraxt ko'rinishida (bo'lim → tool → kategoriya → buyruq); buyruqni bosib nusxalaysiz, **Info** nima qilishini ko'rsatadi.
- **Ilova oynasi.** `toolbook start --app` brauzer tabisiz alohida oynada ochadi; Linux'da .deb ilovalar menyusiga qo'shadi (qo'lda: `toolbook desktop`).
- **Bir bosishda yangilash.** Yangi versiya chiqsa, ilovaning o'zida yangilanadi va qayta ishga tushadi (apt'da buyruq ko'rsatiladi).
- **Hamma tool'lar bo'ylab qidiruv** va klaviatura yorliqlari (`?` ni bosing).
- **O'z buyruqlaringiz.** Forma orqali yoki JSON joylab/yuklab qo'shing; JSON'ni AI yordamchi tayyorlab berishi mumkin.
- **Ma'lumotlar sizniki.** Hammasi lokal SQLite bazasida: zaxira/tiklash, har kungi avtomatik nusxa va ixtiyoriy, bir tugmali GitHub zaxira — o'zingizning yopiq repo'ingizga (rasmlar va qaydlar bilan).

<p>
  <img src="assets/screenshots/home-dark.png" alt="ToolBook bosh sahifasi: bo'limlar bo'yicha tool'lar va faol target" width="49%">
  <img src="assets/screenshots/tool-light.png" alt="ToolBook ffuf sahifasi, yorug' mavzu, target to'ldirilgan" width="49%">
  <img src="assets/screenshots/map-dark.png" alt="ToolBook xaritasi: butun kutubxona interaktiv daraxt" width="49%">
  <img src="assets/screenshots/about-dark.png" alt="ToolBook: Loyiha haqida sahifasi" width="49%">
</p>

## Tarkibida nima bor

495 ta tool va 8000 dan ortiq buyruq, 17 ta bo'limda. 48 ta tool chuqur yoritilgan (har birida 50+ buyruq); qolganlari boshlang'ich yozuvlar: o'rnatish buyrug'i va birinchi foydali buyruq, kengaytirishga tayyor.

| Bo'lim | Tool'lar |
|---|---|
| Recon (29) | Amass, Subfinder, Assetfinder, dnsx, Katana, GoSpider, httprobe, waybackurls, puredns, tlsx … |
| OSINT (55) | theHarvester, SpiderFoot, Sherlock, Photon, Metagoofil, Maltego, recon-ng, Shodan CLI … |
| Scanning (33) | Nmap, Masscan, RustScan, Naabu, httpx, ZMap, testssl.sh, sslscan, Lynis, onesixtyone … |
| Web (57) | ffuf, Gobuster, Feroxbuster, dirsearch, Nikto, WhatWeb, WPScan, sqlmap, XSStrike, OWASP ZAP, mitmproxy, jwt_tool … |
| Exploitation (23) | Metasploit, searchsploit, msfpc, Villain, Havoc, hoaxshell, LinPEAS, pspy … |
| Active Directory (20) | BloodHound.py, NetExec, Impacket, Evil-WinRM, kerbrute, Kerberoast, enum4linux-ng, mimikatz, AzureHound … |
| Parollar (15) | Hydra, John the Ripper, hashcat, Medusa, Ncrack, Patator, legba, crowbar … |
| Wireless (15) | aircrack-ng, wifite, Reaver, pixiewps, bully, Airgeddon, mdk3, cowpatty … |
| Tarmoq / MITM / tunnel (29) | Bettercap, ettercap, Responder, tcpdump, tshark, Chisel, ligolo-ng, sshuttle, socat, Netcat … |
| Social engineering (5) | GoPhish, SET, Evilginx2, Wifiphisher, Keybase |
| Forensics va reverse (40) | Ghidra, rizin, apktool, binwalk, Volatility 3, ExifTool, steghide, autopsy … |
| AI vositalari (8) | Gemini CLI, shell-gpt, HexStrike AI, CyberStrike, PentestGPT, Strix … |
| Bug bounty (19) | Nuclei, Dalfox, Arjun, gf, qsreplace, interactsh-client, Gitleaks, TruffleHog, subjack … |
| Asosiy tool'lar (24) | curl, jq, Git, Docker, tmux, OpenSSH, OpenSSL, wget, rsync, Linux basics … |
| Linux buyruqlari (109) | ls, grep, find, awk, sed, chmod, ps, systemctl, journalctl, ip, ss, tar, vim, apt, iptables, ufw … har birida parametrlar ma'lumotnomasi, `/linux` sahifasida mavzular bo'yicha |
| Wordlist'lar (13) | SecLists, rockyou, Assetnote, FuzzDB, PayloadsAllTheThings, CeWL, crunch, CUPP … |
| Workflow'lar (6) | Subdomenlardan jonli hostlargacha, tez port skaner va Nmap, kontent topish, passiv OSINT, wayback endpoint'lar, xizmat triaji |

## Foydalanish

1. `toolbook` ni ishga tushiring. Qisqa intro o'ynaydi (bosish yoki istalgan tugma bilan o'tkazib yuboriladi), keyin ilova ochiladi; tilni yuqoridagi `UZ / EN` bilan almashtirasiz.
2. Tepada **target** kiriting: IP, CIDR, domen, subdomen, URL yoki har qatorda bitta domen bo'lgan fayl.
3. Yon paneldan tool tanlang (yoki `/` bilan qidiring), **Info** ni o'qing, **Copy** ni bosib terminalga qo'ying.

Zaxira, GitHub zaxira va ulashish, xavfsizlik tekshiruvi, yangilanishlar va terminal buyruqlari ilovaning ichida tushuntirilgan: **Sozlamalar → Yordam**.

## O'z buyruqlaringizni qo'shish

**+ Qo'shish** ni bosing:

- **Bitta buyruq**: mavjud tool'ga forma orqali;
- **Yangi tool**: o'rnatish buyruqlari va ikonka bilan (rasm URL'ini ham qo'yishingiz mumkin);
- **JSON bilan qo'shish**: ko'p buyruq yoki butun tool uchun JSON joylang yoki yuklang. Sahifa kichik xatolarni tuzatadi, har bir qatorni oldindan ko'rsatadi va saqlashdan oldin takrorlarni aytadi. Ichida har qanday AI yordamchiga berish uchun tayyor prompt ham bor: u shpargalka yoki skrinshotni to'g'ri JSON'ga aylantiradi.

## Ko'p so'raladigan savollar

**ToolBook buyruqlarni o'zi ishga tushiradimi?** Yo'q. U faqat nusxalaydi.

**Oflayn ishlaydimi?** Ha. Shriftlar va ikonkalar ichiga joylangan. Tarmoq kerak bo'ladigan ixtiyoriy imkoniyatlar: yangilanishni tekshirish, GitHub zaxira/ulashish, xavfsizlik tekshiruvi (faqat paket nomi va versiyasi yuboriladi) va siz qo'ygan URL'dan ikonka yuklash; ularni ishlatmasangiz bo'ladi.

**Qaysi tizimlar qo'llab-quvvatlanadi?** Linux va macOS (amd64, arm64), Windows 10/11 (amd64).

**Qanday yangilayman?** O'rnatish qatorini qayta ishga tushiring. apt bilan: `sudo apt update && sudo apt upgrade`.

**Ma'lumotlarim qayerda?** Linux'da `~/.config/ToolBook`, macOS'da `~/Library/Application Support/ToolBook`, Windows'da `%AppData%\ToolBook`. Yangilanishlar o'zingiz qo'shgan buyruqlarni hech qachon o'chirmaydi.

## Xavfsizlik va maxfiylik

- Faqat `127.0.0.1` da ishlaydi; tarmoqqa hech qachon ochilmaydi.
- Buyruqlar hech qachon bajarilmaydi, faqat nusxalanadi.
- Telemetriya, analitika va CDN yo'q. Tashqariga so'rovlar faqat yangilanishni tekshirish, GitHub zaxira/ulashish, xavfsizlik tekshiruvi yoki URL'dan ikonka yuklashni ishlatganingizda yuboriladi.
- Qat'iy Content-Security-Policy, CSRF himoyasi va DNS rebinding'ga qarshi Host sarlavhasi tekshiruvi.
- Matnlar va yuklangan SVG'lar tozalanadi; target qiymatlari shell injection'ga qarshi tekshiriladi.
- GitHub token OT keyring'ida saqlanadi.
- Release'lar SHA-256 checksum bilan chiqadi; apt repo GPG bilan imzolangan.

Zaiflik topdingizmi? [SECURITY.md](SECURITY.md) ga qarang.

## Boshqa o'rnatish usullari

**PowerShell'siz Windows.** [Releases](https://github.com/Yescrypt/ToolBook/releases) sahifasidan `toolbook_<versiya>_windows_amd64.exe` ni yuklab, ikki marta bosing. ToolBook bilan ishlayotganda uning oynasini yopmang. SmartScreen imzosiz dastur haqida ogohlantirsa, **More info → Run anyway** ni tanlang.

**Debian / Ubuntu / Kali (apt, yangilanishlar `sudo apt update` orqali)**

```bash
curl -fsSL https://yescrypt.github.io/ToolBook/apt/toolbook.gpg | sudo tee /usr/share/keyrings/toolbook.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/toolbook.gpg] https://yescrypt.github.io/ToolBook/apt ./" | sudo tee /etc/apt/sources.list.d/toolbook.list
sudo apt update && sudo apt install toolbook
```

**Docker (amd64)**

```bash
docker run -d --name toolbook -p 127.0.0.1:7777:7777 -v toolbook:/data ghcr.io/yescrypt/toolbook:latest
```

**Manbadan yig'ish** (Go, Node.js 22+ va pnpm kerak)

```bash
git clone https://github.com/Yescrypt/ToolBook.git && cd ToolBook && ./install.sh
```

**Yuklangan faylni tekshirish:** `sha256sum -c SHA256SUMS --ignore-missing`

## Hissa qo'shish

Buyruq va tool qo'shishda yordam bersangiz xursand bo'lamiz.

1. Repo'ni fork qiling va buyruqlarni `data/tools/<tool>.json` ga qo'shing (format va maslahatlar: [CONTRIBUTING.uz.md](CONTRIBUTING.uz.md)).
2. Lokal tekshiring: `make validate`.
3. Pull request oching. CI sxema, takrorlar, majburiy izohlar, xavfli buyruqlar va haqiqiy IP, domen yoki tokenlarni tekshiradi. Misollarda faqat `example.com` va `10.0.0.1` ishlatiladi.

Yana: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Litsenziya

[MIT](LICENSE) © 2026/2027 Omadbek Xusanboyev (Yescrypt). Simple Icons ikonlari CC0 litsenziyasida; brend belgilari o'z egalariga tegishli.

---

Muallif: **Yescrypt** · [GitHub](https://github.com/Yescrypt) · [LinkedIn](https://www.linkedin.com/in/yescrypt) · [Telegram](https://t.me/Altroon_agent) · [Telegram kanal](https://t.me/CyberSecurityVakansiya)

*Yorqin fikr, yorqin jamiyat.*
