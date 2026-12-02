<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 outis (Yescrypt). MIT License.
-->

<p align="center">
  <img src="assets/banner.svg" alt="ToolBook banner" width="100%">
</p>

<h1 align="center">📚 ToolBook</h1>

<p align="center"><b>🇺🇿 O'zbekcha</b> · <a href="README.md">🇬🇧 English</a></p>

<p align="center">
  <b>Pentest, bug bounty va kundalik CLI vositalari uchun lokal buyruqlar kitobi.</b><br>
  2000 dan ortiq buyruq · tushunarli izohlar · bir bosishda nusxalash · hammasi o'z kompyuteringizda.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-38BDF8?style=for-the-badge&labelColor=0B1220"></a>
  <img alt="Platforms" src="https://img.shields.io/badge/Linux%20·%20macOS%20·%20Windows-supported-22C55E?style=for-the-badge&labelColor=0B1220">
  <a href="https://github.com/Yescrypt/ToolBook/stargazers"><img alt="Stars" src="https://img.shields.io/github/stars/Yescrypt/ToolBook?style=for-the-badge&color=E0A84F&labelColor=0B1220"></a>
  <img alt="Offline" src="https://img.shields.io/badge/100%25-offline-111A2E?style=for-the-badge">
</p>

<p align="center">
  <a href="#-imkoniyatlar">Imkoniyatlar</a> ·
  <a href="#-ornatish">O'rnatish</a> ·
  <a href="#-foydalanish">Foydalanish</a> ·
  <a href="#-xavfsizlik">Xavfsizlik</a> ·
  <a href="#-hissa-qoshish">Hissa qo'shish</a>
</p>

---

> [!WARNING]
> **Faqat ruxsat etilgan foydalanish uchun.** ToolBook'dagi buyruqlarni faqat o'zingizga tegishli yoki yozma ruxsat olgan tizimlarda ishlating. Ruxsatsiz foydalanish qonunga zid, mas'uliyat foydalanuvchida.

## 💡 ToolBook nima?

`nmap`ning yuzlab flaglari, `ffuf`ning filtrlari, `sqlmap`ning tamper'lari, `git`ning unutilgan buyruqlari… Ularni eslab qolish shart emas.

**ToolBook** — kompyuteringizda ishlaydigan veb-ilova. Har bir tool uchun alohida sahifa va tayyor buyruqlar bor, har birining **o'zbekcha va inglizcha tushuntirishi** mavjud: nima qiladi, flaglar nimani bildiradi, misol. Targetni bir marta kiritasiz, buyruqlar o'zi to'ldiriladi, siz esa faqat **Copy** bosasiz.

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

## ✨ Imkoniyatlar

- ⧉ **Faqat nusxalash** — buyruqlar nusxalanadi, ilova ularni hech qachon ishga tushirmaydi.
- 🎯 **Avto-to'ldirish** — IP, domen, URL yoki domenlar faylini bir marta kiriting; `{{IP}}`, `{{DOMAIN}}` va boshqalar o'zi to'ldiriladi.
- 🌍 **Ikki tilda izoh** — har bir buyruq o'zbekcha va inglizcha tushuntirilgan (`UZ / EN` tugmasi).
- 🟢🟡🔴 **Risk belgisi** — `passive`, `noisy` yoki `attack`: buyruq qanchalik "shovqinli" ekanini oldindan ko'rasiz.
- 🔗 **Workflow'lar** — tayyor bosqichma-bosqich zanjirlar (subdomenlar → jonli hostlar → portlar …).
- ➕ **O'z buyruqlaringiz** — forma orqali yoki JSON joylab/yuklab qo'shasiz (JSON'ni AI tayyorlab berishi mumkin).
- 💾 **Ma'lumot xavfsizligi** — zaxira va tiklash, har kungi avtomatik nusxa, ixtiyoriy kunlik GitHub sync.
- 🔎 **Tez qidiruv** va klaviatura yorliqlari (ilovada `?` ni bosing).

## 📦 O'rnatish

ToolBook — bitta fayl, boshqa hech narsa o'rnatish shart emas. Bitta qatorni ishga tushiring, keyin `toolbook` deb yozing.

### 🐧🍎 Linux va macOS

```bash
curl -fsSL https://raw.githubusercontent.com/Yescrypt/ToolBook/main/get-toolbook.sh | sh
```

U tizimingizga mos build'ni tanlaydi, **checksum'ini tekshiradi** va `toolbook` ni `~/.local/bin` ga o'rnatadi (`sudo` kerak emas). Yangilash uchun shu qatorni qayta ishga tushiring, ma'lumotlaringiz saqlanadi.

### 🪟 Windows

Windows tugmasini bosing, `PowerShell` deb yozing, Enter bosing, quyidagini qo'yib Enter bosing:

```powershell
irm https://raw.githubusercontent.com/Yescrypt/ToolBook/main/install.ps1 | iex
```

U oxirgi release'ni yuklaydi, **checksum'ini tekshiradi**, o'rnatadi, `toolbook` buyrug'i va Start menyusida yorliq qo'shadi hamda ToolBook'ni ishga tushiradi. (Skriptni avval o'qishingiz mumkin: [install.ps1](install.ps1).)

**PowerShell kerak emasmi?** [Releases](https://github.com/Yescrypt/ToolBook/releases) sahifasidan `toolbook_<versiya>_windows_amd64.exe` ni yuklab, ikki marta bosing. ToolBook bilan ishlayotganda uning oynasini yopmang. SmartScreen imzosiz dastur haqida ogohlantirsa, **More info → Run anyway** ni bosing.

<details>
<summary>Boshqa yo'llar: apt, Docker, manbadan yig'ish</summary>

**Debian / Ubuntu / Kali (yangilanishlar `sudo apt update` orqali)**

```bash
curl -fsSL https://yescrypt.github.io/ToolBook/apt/toolbook.gpg | sudo tee /usr/share/keyrings/toolbook.gpg >/dev/null
echo "deb [signed-by=/usr/share/keyrings/toolbook.gpg] https://yescrypt.github.io/ToolBook/apt ./" | sudo tee /etc/apt/sources.list.d/toolbook.list
sudo apt update && sudo apt install toolbook
```

**Docker** (amd64)

```bash
docker run -d --name toolbook -p 127.0.0.1:7777:7777 -v toolbook:/data ghcr.io/yescrypt/toolbook:latest
```

**Manbadan yig'ish** (Go, Node.js 22+ va pnpm kerak)

```bash
git clone https://github.com/Yescrypt/ToolBook.git && cd ToolBook && ./install.sh
```

**Yuklangan faylni tekshirish:** `sha256sum -c SHA256SUMS --ignore-missing`

</details>

## 🚀 Foydalanish

1. **`toolbook`** ni ishga tushiring. Brauzerda **http://127.0.0.1:7777** ochiladi. Birinchi ochilishda "faqat ruxsat etilgan foydalanish" ogohlantirishini qabul qilib, tilni tanlang.
2. Tepada **🎯 Target** ni kiriting: IP, CIDR, domen, subdomen, URL yoki domenlar fayli. Buyruqlar to'ldiriladi, mos keladiganlari tepaga chiqadi.
3. Yon paneldan tool tanlang (yoki `/` bosib qidiring), **ⓘ Info** ni o'qing, **⧉ Copy** ni bosib terminalga qo'ying.
4. O'zingiznikini qo'shish uchun **+ Qo'shish** ni bosing: bitta buyruq, yangi tool yoki JSON joylash.

Zaxira va tiklash, kunlik GitHub sync, yangilanishlar va terminal buyruqlari ilovaning ichida tushuntirilgan: **Sozlamalar → Yordam**.

## 🔐 Xavfsizlik

- 🏠 Faqat `127.0.0.1` da ishlaydi; tarmoqqa hech qachon ochilmaydi.
- 🚫 Buyruqlar hech qachon bajarilmaydi, faqat nusxalanadi.
- 📵 Telemetriya, analitika va CDN yo'q; shriftlar va ikonkalar ichiga joylangan, oflayn ishlaydi. Tashqariga so'rovlar faqat siz ishga tushirgan yoki o'chirib qo'yadigan narsalar uchun: yangilanishni tekshirish (Sozlamalar → Yangilanish), ixtiyoriy GitHub sync va siz qo'ygan URL'dan ikonka yuklash.
- 🛡️ Qat'iy CSP, CSRF himoyasi va DNS-rebinding'ga qarshi Host sarlavhasi tekshiruvi.
- 🧼 Barcha matn va yuklangan SVG'lar tozalanadi; target qiymatlari shell injection'ga qarshi tekshiriladi.
- 🔑 GitHub token faqat OT keyring'ida saqlanadi.
- 📦 Release'lar SHA-256 checksum bilan chiqadi; apt repo GPG bilan imzolangan.

Zaiflik topdingizmi? [SECURITY.md](SECURITY.md) ga qarang.

## 🤝 Hissa qo'shish

Buyruq yoki tool qo'shmoqchimisiz?

1. Repo'ni **fork** qiling va buyruqlarni `data/tools/<tool>.json` ga qo'shing (format va ilovada qo'shganlaringizni chiqarib olish uchun [CONTRIBUTING.uz.md](CONTRIBUTING.uz.md) ga qarang).
2. Lokal tekshiring: `make validate`.
3. **Pull Request** oching. CI sxema, takrorlar, majburiy izohlar, xavfli buyruqlar va haqiqiy IP/domen/tokenlarni tekshiradi; misollarda faqat `example.com` va `10.0.0.1` ishlatiladi.

Batafsil: [CONTRIBUTING.uz.md](CONTRIBUTING.uz.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)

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
