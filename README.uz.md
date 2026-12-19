<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
-->

<img src="assets/banner.png" alt="ToolBook: pentest, bug bounty va CLI uchun oflayn buyruqlar kitobi" width="100%">

<h1 align="center">ToolBook: oflayn pentest va bug bounty buyruqlar shpargalkasi</h1>

<p align="center"><a href="README.md">English</a> · <b>O'zbekcha</b></p>

<p align="center">
  <b>Bitta nmap flagini har safar Google'dan qidirishni bas qiling.</b> Targetni bir marta kiriting, mos o'rinbosarlar avtomatik to'ldiriladi. Nusxalang, joylang, tamom.<br><br>
  Pentest, bug bounty va kundalik CLI vositalari uchun oflayn buyruqlar shpargalkasi.<br>
  <!-- catalogue:commands -->8 652<!-- /catalogue --> ta buyruq · tushunarli izohlar · bir bosishda nusxalash · hammasi o'z kompyuteringizda.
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
  <a href="#tez-boshlash">Tez boshlash</a> ·
  <a href="#imkoniyatlar">Imkoniyatlar</a> ·
  <a href="#tarkibida-nima-bor">Tarkibida nima bor</a> ·
  <a href="#foydalanish">Foydalanish</a> ·
  <a href="#kop-soraladigan-savollar">Savollar</a> ·
  <a href="#xavfsizlik-va-maxfiylik">Xavfsizlik</a> ·
  <a href="#hissa-qoshish">Hissa qo'shish</a>
</p>

---

**ToolBook** — o'z kompyuteringizda oflayn ishlaydigan veb-ilova. Katalogdagi **<!-- catalogue:entries -->542<!-- /catalogue --> ta yozuvda <!-- catalogue:commands -->8 652<!-- /catalogue --> ta tayyor buyruq** bor. Ular orasida `nmap`, `ffuf`, `sqlmap`, `nuclei`, `hydra` va Metasploit ham bor. Har bir buyruqning o'zbekcha va inglizcha tushunarli izohi bor. Targetni bir marta kiritasiz, buyruqlar o'zi to'ldiriladi, siz **Copy** bosasiz. Buyruq clipboard’ga tayyor matn sifatida nusxalanadi.

<p align="center">
  <a href="assets/demo.gif"><img src="assets/demo.gif" alt="ToolBook demosi: barcha toollarni ko‘rish, target qo‘shish, curl, Xarita, Qaydlar va Tool markazini ochish" width="100%"></a>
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
- **Xarita.** `/map`: butun kutubxona interaktiv daraxt ko'rinishida (bo'lim → tool → kategoriya → buyruq); buyruqni bosib nusxalaysiz, **Info** nima qilishini ko'rsatadi.
- **Ilova oynasi.** `toolbook start --app` brauzer tabisiz alohida oynada ochadi; Linux'da .deb ilovalar menyusiga qo'shadi (qo'lda: `toolbook desktop`).
- **Bir bosishda yangilash.** Yangi versiya chiqsa, ilovaning o'zida yangilanadi va qayta ishga tushadi (apt'da buyruq ko'rsatiladi).
- **Hamma tool'lar bo'ylab qidiruv** va klaviatura yorliqlari (`?` ni bosing).
- **O'z buyruqlaringiz.** Forma orqali yoki JSON joylab/yuklab qo'shing; JSON'ni AI yordamchi tayyorlab berishi mumkin.
- **Ma'lumotlar sizniki.** Katalog va qaydlar lokal SQLite bazasida: zaxira/tiklash, har kungi avtomatik nusxa va ixtiyoriy, bir tugmali GitHub zaxira — o'zingizning yopiq repo'ingizga (rasmlar va qaydlar bilan).

- **Tool markazi.** Vazifaga mos toollarni tanlang, lokal inventarni tekshiring, to‘plam va o‘rnatish rejasini tuzing, relizlar hamda katalogdagi yangiliklarni kuzating.

<p>
  <a href="assets/screenshots/home-dark.png"><img src="assets/screenshots/home-dark.png" alt="ToolBook bosh sahifasi: katalog statistikasi va bo‘limlar" width="49%"></a>
  <a href="assets/screenshots/tool-light.png"><img src="assets/screenshots/tool-light.png" alt="ToolBook ShellCheck sahifasi, yorug‘ mavzu" width="49%"></a>
  <a href="assets/screenshots/map-dark.png"><img src="assets/screenshots/map-dark.png" alt="ToolBook xaritasi: butun kutubxona interaktiv daraxt" width="49%"></a>
  <a href="assets/screenshots/about-dark.png"><img src="assets/screenshots/about-dark.png" alt="ToolBook: Loyiha haqida sahifasi" width="49%"></a>
</p>

## Tarkibida nima bor

Katalogning <!-- catalogue:sections -->17<!-- /catalogue --> ta bo'limida <!-- catalogue:entries -->542<!-- /catalogue --> ta katalog yozuvi va <!-- catalogue:commands -->8 652<!-- /catalogue --> ta buyruq bor. <!-- catalogue:large-tools -->47<!-- /catalogue --> ta toolning har birida kamida 50 ta buyruq bor.

| Bo'lim | Tool'lar |
|---|---|
| Recon (<!-- catalogue:recon -->31<!-- /catalogue -->) | Amass, Subfinder, Assetfinder, dnsx, Katana, GoSpider, httprobe, waybackurls, puredns, tlsx … |
| OSINT (<!-- catalogue:osint -->51<!-- /catalogue -->) | theHarvester, SpiderFoot, Sherlock, Photon, Metagoofil, Maltego, recon-ng, Shodan CLI … |
| Scanning (<!-- catalogue:scanning -->39<!-- /catalogue -->) | Nmap, Masscan, RustScan, Naabu, httpx, ZMap, testssl.sh, sslscan, Lynis, onesixtyone … |
| Web (<!-- catalogue:web -->58<!-- /catalogue -->) | ffuf, Gobuster, Feroxbuster, dirsearch, Nikto, WhatWeb, WPScan, sqlmap, XSStrike, OWASP ZAP, mitmproxy, jwt_tool … |
| Exploitation (<!-- catalogue:exploitation -->23<!-- /catalogue -->) | Metasploit, searchsploit, msfpc, Villain, Havoc, hoaxshell, LinPEAS, pspy … |
| Active Directory (<!-- catalogue:ad -->20<!-- /catalogue -->) | BloodHound.py, NetExec, Impacket, Evil-WinRM, kerbrute, Kerberoast, enum4linux-ng, mimikatz, AzureHound … |
| Parollar (<!-- catalogue:passwords -->15<!-- /catalogue -->) | Hydra, John the Ripper, hashcat, Medusa, Ncrack, Patator, legba, crowbar … |
| Wireless (<!-- catalogue:wireless -->15<!-- /catalogue -->) | aircrack-ng, wifite, Reaver, pixiewps, bully, Airgeddon, mdk3, cowpatty … |
| Tarmoq / MITM / tunnel (<!-- catalogue:network -->29<!-- /catalogue -->) | Bettercap, ettercap, Responder, tcpdump, tshark, Chisel, ligolo-ng, sshuttle, socat, Netcat … |
| Social engineering (<!-- catalogue:social -->5<!-- /catalogue -->) | GoPhish, SET, Evilginx2, Wifiphisher, Keybase |
| Forensics va reverse (<!-- catalogue:forensics -->45<!-- /catalogue -->) | Ghidra, rizin, apktool, binwalk, Volatility 3, ExifTool, steghide, autopsy … |
| AI vositalari (<!-- catalogue:ai -->11<!-- /catalogue -->) | Gemini CLI, shell-gpt, HexStrike AI, CyberStrike, PentestGPT, Strix … |
| Bug bounty (<!-- catalogue:bugbounty -->19<!-- /catalogue -->) | Nuclei, Dalfox, Arjun, gf, qsreplace, interactsh-client, Gitleaks, TruffleHog, subjack … |
| Asosiy tool'lar (<!-- catalogue:basic -->25<!-- /catalogue -->) | curl, jq, Git, Docker, tmux, OpenSSH, OpenSSL, wget, rsync, Linux basics … |
| Linux buyruqlari (<!-- catalogue:linux -->142<!-- /catalogue -->) | ls, grep, find, awk, sed, chmod, ps, systemctl, journalctl, ip, ss, tar, vim, apt, iptables, ufw … har birida parametrlar ma'lumotnomasi, `/linux` sahifasida mavzular bo'yicha |
| Wordlist'lar (<!-- catalogue:wordlists -->13<!-- /catalogue -->) | SecLists, rockyou, Assetnote, FuzzDB, PayloadsAllTheThings, CeWL, crunch, CUPP … |
| Workflow'lar (<!-- catalogue:recipes -->6<!-- /catalogue --> ta ish jarayoni) | Katalogda saqlanadigan oldingi ish jarayonlari. |

## Foydalanish

1. `toolbook` ni ishga tushiring. Qisqa intro o'ynaydi (bosish yoki istalgan tugma bilan o'tkazib yuboriladi), keyin ilova ochiladi; tilni yuqoridagi `UZ / EN` bilan almashtirasiz.
2. Tepada **target** kiriting: IP, CIDR, domen, subdomen, URL yoki har qatorda bitta domen bo'lgan fayl.
3. Yon paneldan tool tanlang (yoki `/` bilan qidiring), **Info** ni o'qing, **Copy** ni bosib terminalga qo'ying.

Zaxira, GitHub zaxira va ulashish, xavfsizlik tekshiruvi, yangilanishlar va terminal buyruqlari ilovaning ichida tushuntirilgan: **Sozlamalar → Yordam**.

### Kitoblarni saqlash

Har bir PDF **500 MiB** gacha bo‘lishi mumkin. Yangi PDF’lar ToolBook ma’lumot katalogidagi `books/` papkasida saqlanadi. Ilova bilan PDF o‘quvchi keladi. Yuklagan fayllaringiz kutubxona joylashgan diskdan joy oladi. Kitoblar sahifasi PDF’larning diskdagi hajmi va tejalgan joyni ko‘rsatadi. Yangi PDF’lar hajmi kamayadigan bo‘lsa, sifat yo‘qolmasdan siqiladi. Avval yuklangan fayllar uchun **Mavjud PDF’larni siqish** tugmasini bosing. O‘qish va yuklab olishda asl PDF beriladi. Siqish jarayonida vaqtincha ikkinchi nusxa uchun disk joyi kerak.

Alohida diskdan foydalanish uchun ToolBook’ni yoping, `books/` ichidagi fayllarni o‘sha diskdagi papkaga ko‘chiring va ilovani qayta ochishdan oldin `TOOLBOOK_BOOKS_DIR` ga shu papkaning mutlaq yo‘lini bering. Kutubxonadan foydalanayotganda disk ulangan bo‘lsin. Avval SQLite bazasiga yuklangan PDF’lar ochilaveradi. Eski PDF’ni almashtirsangiz, yangi fayl kitoblar papkasiga yoziladi va avvalgi qaydlar saqlanadi.

### Kitobni hamjamiyatga ulashish

**Kitoblar → Mening kutubxonam → Kitoblarni ulashish** oynasida kitoblarni tanlang. Ochiq PDF havolalari, rasmiy manbalari va tarqatish ruxsatlarini kiriting. GitHub’da PR ochishdan oldin ma’lumotlarni tekshiring. PR qo‘shilgach, yozuvlar barcha platformalarda **Umumiy kutubxona** bo‘limida ko‘rinadi. PR katalog ma’lumotlari va ochiq havolalardan iborat. Lokal PDF fayllar, belgilar va qaydlar profilingizda saqlanadi. PDF’ni brauzer oynasidan yuklab olish mumkin.

Yangi tanlovlarga kirmasligi kerak bo‘lgan kitob kartasida **Ulashishni bloklash** tugmasini bosing. Nashr qilingan kitob uchun uni qo‘shgan GitHub hisobiga kiring va Umumiy kutubxonada **Olib tashlashni so‘rash** tugmasini bosing. PR qo‘shilgach, katalogdagi yozuv o‘chadi.

### To‘liq lokal zaxira

ToolBook’ni to‘xtating va `toolbook backup NEW_DIRECTORY` buyrug‘ini bajaring. Iloji bo‘lsa, boshqa diskda yangi papka yo‘lini tanlang. Nusxada baza, kitoblar, tashqi papkadagi PDF’lar, yuklangan ikonkalar va target fayllari saqlanadi. GitHub kirish tokeni nusxaga kirmaydi. ZIP va GitHub zaxirasi katalog hamda lokal yozuvlarni saqlaydi. PDF va yuklangan target fayllari lokal profilda qoladi.

Nusxani ko‘chirgach, Linux’da uning ichidan `sha256sum -c SHA256SUMS` yoki macOS’da `shasum -a 256 -c SHA256SUMS` bilan fayllarni tekshiring. So‘ng `toolbook serve --data-dir NEW_DIRECTORY --open` buyrug‘i bilan oching. Nusxadagi kitoblar ochilishi uchun avval `TOOLBOOK_BOOKS_DIR` o‘zgaruvchisini olib tashlang. Tiklangan profilda ishlashdan oldin zaxiraning yana bir nusxasini saqlang.

## O'z buyruqlaringizni qo'shish

**+ Qo'shish** ni bosing:

- **Bitta buyruq**: mavjud tool'ga forma orqali;
- **Yangi tool**: o'rnatish buyruqlari va ikonka bilan (rasm URL'ini ham qo'yishingiz mumkin);
- **JSON bilan qo'shish**: ko'p buyruq yoki butun tool uchun JSON joylang yoki yuklang. Sahifa kichik xatolarni tuzatadi, har bir qatorni oldindan ko'rsatadi va saqlashdan oldin takrorlarni aytadi. Ichida har qanday AI yordamchiga berish uchun tayyor prompt ham bor: u shpargalka yoki skrinshotni to'g'ri JSON'ga aylantiradi.

## Ko'p so'raladigan savollar

**ToolBook buyruqlarni o'zi ishga tushiradimi?** Yo'q. U faqat nusxalaydi.

**Oflayn ishlaydimi?** Ha. Shriftlar va ikonkalar ichiga joylangan. Tarmoq kerak bo'ladigan ixtiyoriy imkoniyatlar: yangilanishni tekshirish, GitHub zaxira/ulashish, Tool markazidagi reliz tekshiruvi, xavfsizlik tekshiruvi (faqat paket nomi va versiyasi yuboriladi) va siz qo'ygan URL'dan ikonka yuklash; Oflayn ishlash uchun Sozlamalar → Yangilanish va Sozlamalar → Xavfsizlik bo‘limlarida avtomatik tekshiruvlarni o‘chiring.

**Qaysi tizimlar qo'llab-quvvatlanadi?** Linux va macOS (amd64, arm64), Windows 10/11 (amd64).

**Qanday yangilayman?** O'rnatish qatorini qayta ishga tushiring. apt bilan: `sudo apt update && sudo apt upgrade`.

**Ma'lumotlarim qayerda?** Linux'da `~/.config/ToolBook`, macOS'da `~/Library/Application Support/ToolBook`, Windows'da `%AppData%\ToolBook`. Yangilanishlar o'zingiz qo'shgan buyruqlarni hech qachon o'chirmaydi.

## Xavfsizlik va maxfiylik

- Faqat `127.0.0.1` da ishlaydi; tarmoqqa hech qachon ochilmaydi.
- Buyruqlar hech qachon bajarilmaydi, faqat nusxalanadi.
- Analitika va CDN yo'q. Tashqariga so'rovlar faqat yangilanishni tekshirish, GitHub zaxira/ulashish, Tool markazidagi reliz tekshiruvi, xavfsizlik tekshiruvi yoki URL'dan ikonka yuklashni ishlatganingizda yuboriladi.
- Qat'iy Content-Security-Policy, CSRF himoyasi va DNS rebinding'ga qarshi Host sarlavhasi tekshiruvi.
- Matnlar va yuklangan SVG'lar tozalanadi; target qiymatlari shell injection'ga qarshi tekshiriladi.
- GitHub token OT keyring'ida saqlanadi.
- Release'lar SHA-256 checksum bilan chiqadi; apt repo GPG bilan imzolangan.

Zaiflik topdingizmi? [SECURITY.md](SECURITY.md) ga qarang.

## Relizni ko‘rib chiqish

`scripts/publish.sh --preview` vaqtinchalik nusxaga katalogni eksport qiladi, validatsiyadan o‘tkazadi va keyingi reliz uchun raqamlar hamda fayllar ro‘yxatini chiqaradi. Bazani `TOOLBOOK_DATA_DIR` orqali tanlash mumkin.

## Boshqa o'rnatish usullari

**PowerShell'siz Windows.** [Releases](https://github.com/Yescrypt/ToolBook/releases) sahifasidan `toolbook_<versiya>_windows_amd64.exe` ni yuklab, ikki marta bosing. ToolBook bilan ishlayotganda uning oynasini yopmang. Faylni ishga tushirishdan oldin uning kelib chiqishini tekshiring.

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

**Yuklangan faylni tekshirish:** `sha256sum -c SHA256SUMS --ignore-missing` Build attestation mavjud relizlarda fayl qanday yig‘ilganini `gh attestation verify --repo Yescrypt/ToolBook PATH_TO_DOWNLOADED_FILE` bilan tekshiring.

## Hissa qo'shish

Buyruq va tool qo'shishda yordam bersangiz xursand bo'lamiz.

1. Repo'ni fork qiling va buyruqlarni `data/tools/<tool>.json` ga qo'shing (format va maslahatlar: [CONTRIBUTING.uz.md](CONTRIBUTING.uz.md)).
2. Lokal tekshiring: `make validate`.
3. Pull request oching. CI sxema, takrorlar, majburiy izohlar, xavfli buyruqlar va haqiqiy IP, domen yoki tokenlarni tekshiradi. Misollarda faqat `example.com` va `10.0.0.1` ishlatiladi.

Yana: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Litsenziya

[MIT](LICENSE) © 2026/2027 Omadbek Xusanboyev (oultris). Simple Icons ikonlari CC0 litsenziyasida; brend belgilari o'z egalariga tegishli.

---

Muallif: **oultris** · [GitHub](https://github.com/Yescrypt) · [LinkedIn](https://www.linkedin.com/in/oultris) · [Telegram](https://t.me/Altroon_agent) · [Telegram kanal](https://t.me/CyberSecurityVakansiya)

*Yorqin fikr, yorqin jamiyat.*
