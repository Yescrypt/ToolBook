<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026 outis (Yescrypt). MIT License.
-->

# ToolBook — Texnik topshiriq (T/Z, SPEC)

| Maydon | Qiymat |
|---|---|
| Loyiha | **ToolBook** |
| Muallif | **outis / Yescrypt** |
| Repo | https://github.com/Yescrypt/ToolBook |
| Litsenziya | MIT |
| Hujjat versiyasi | 1.0 (2026-11-28) |
| Holat | Tasdiqlangan, kod yozishga tayyor |

> **Claude Code uchun:** bu hujjat loyihaning yagona manbai (single source of truth). Kod yozishdan oldin tegishli bo'limni o'qing. Hujjatda **MUST** = majburiy, **SHOULD** = tavsiya etiladi (sababsiz tashlab ketilmaydi), **MAY** = ixtiyoriy. Agar kod va SPEC bir-biriga zid bo'lsa, SPEC to'g'ri; SPEC'ni o'zgartirish kerak bo'lsa, buni PR'da alohida ko'rsating.

---

## Mundarija

1. [Maqsad](#1-maqsad)
2. [O'zgarmas tamoyillar](#2-ozgarmas-tamoyillar-non-negotiables)
3. [Atamalar](#3-atamalar)
4. [Arxitektura va stack](#4-arxitektura-va-stack)
5. [Repo tuzilishi](#5-repo-tuzilishi)
6. [Ma'lumotlar modeli](#6-malumotlar-modeli)
7. [Target va placeholder tizimi](#7-target-va-placeholder-tizimi)
8. [Backend: CLI va HTTP API](#8-backend-cli-va-http-api)
9. [Frontend: sahifalar va UX](#9-frontend-sahifalar-va-ux)
10. [Design system](#10-design-system)
11. [Ikki tillilik (i18n)](#11-ikki-tillilik-i18n)
12. [Xavfsizlik](#12-xavfsizlik)
13. [GitHub'ga kunlik sinxronizatsiya](#13-githubga-kunlik-sinxronizatsiya)
14. [Backup, import/export, cheat-sheet, ommaviy JSON import](#14-backup-importexport-cheat-sheet-ommaviy-json-import)
15. [Hissa qo'shish (contribution) va CI](#15-hissa-qoshish-contribution-va-ci)
16. [Build va release](#16-build-va-release)
17. [Unumdorlik talablari](#17-unumdorlik-talablari)
18. [Testlash](#18-testlash)
19. [Mualliflik (authorship)](#19-mualliflik-authorship)
20. [Bosqichlar va qabul mezonlari](#20-bosqichlar-va-qabul-mezonlari)
21. [Doiradan tashqari (out of scope)](#21-doiradan-tashqari-out-of-scope)

---

## 1. Maqsad

Pentest, bug bounty va kundalik ish uchun minglab buyruqlar bor, ularni eslab qolish qiyin. **ToolBook** — kompyuterda **lokal** ishlaydigan veb-ilova, unda:

- har bir tool (masalan `nmap`) uchun alohida sahifa bo'ladi, ichida kategoriyalar va **cheksiz** buyruqlar (bitta tool'da 1000–2000+, jami ~1 000 000 tagacha);
- har bir buyruqning **o'zbekcha** (va ixtiyoriy inglizcha) tushuntirishi bor: nima qiladi, har bir flag nima, misol;
- foydalanuvchi target (IP, domen, subdomen yoki `domains.txt`) kiritadi, buyruqlar avtomatik to'ldiriladi va **nusxalanadi** (ilova buyruqni hech qachon ishga tushirmaydi);
- foydalanuvchi qo'shgan buyruqlar bazada saqlanadi va yo'qolmaydi;
- ma'lumotlar har kuni GitHub'ga (alohida branch + PR orqali) yuboriladi, shunda kompyuter buzilsa ham hammasi GitHub'da qoladi;
- loyiha open source: boshqalar fork + PR orqali buyruq qo'shadi, egasi (outis) tasdiqlaydi.

## 2. O'zgarmas tamoyillar (non-negotiables)

Bu qoidalar hech qachon buzilmaydi (MUST):

1. **Copy-only.** Ilova hech qanday buyruqni ishga tushirmaydi. Serverda foydalanuvchi buyrug'ini `exec` qiladigan kod bo'lmaydi. Yagona istisno: sinxronizatsiya uchun qat'iy belgilangan argumentli `git` chaqiruvi (§13), shell'siz.
2. **Faqat lokal.** Server faqat loopback'ga bog'lanadi (`127.0.0.1`, `::1`). Tashqi tarmoqqa hech narsa yuborilmaydi (sinxronizatsiyadan tashqari, u ham faqat foydalanuvchi yoqsa).
3. **Telemetriya yo'q.** Analytics, crash reporting, CDN, Google Fonts, tashqi skriptlar — yo'q. Barcha font, ikon, JS binary ichida.
4. **Targetlar GitHub'ga hech qachon chiqmaydi.** Target, `domains.txt`, tarix, sevimlilar, sozlamalar, tokenlar — faqat lokal.
5. **Barcha matn xavfsiz ko'rsatiladi.** Foydalanuvchi va contributor matni XSS'dan tozalanadi, qattiq CSP qo'llanadi.
6. **Mualliflik saqlanadi:** "built by outis / Yescrypt" (§19).
7. **Sifat > son.** Bir xil buyruqning ma'nosiz permutatsiyalari bilan bazani to'ldirish taqiqlanadi (§15.4).
8. **main'ga to'g'ridan-to'g'ri push yo'q.** Hammasi PR orqali, egasi qo'lda merge qiladi.

## 3. Atamalar

| Atama | Ma'nosi |
|---|---|
| **Section** | Yuqori darajadagi bo'lim (Recon, Scanning, …). Qat'iy ro'yxat, §6.1. |
| **Tool** | Dastur yoki mavzu (nmap, ffuf, git, linux-basics). Bitta asosiy section'ga tegishli. |
| **Category** | Tool ichidagi guruh (nmap → "Host discovery", "Port scanning", "NSE scripts"). |
| **Command** | Bitta buyruq yozuvi: shablon, sarlavha, tushuntirish, teglar, risk. |
| **Workflow** | Tartiblangan qadamlar zanjiri (masalan "Subdomain recon → live hosts → nuclei"). |
| **Placeholder** | Shablondagi o'zgaruvchi: `{{DOMAIN}}`, `{{IP}}` va h.k. |
| **Target** | Foydalanuvchi kiritgan qiymat, placeholder'larni to'ldiradi. Faqat lokal. |
| **Core data** | Repodagi `data/` papkasidan kelgan, binary'ga embed qilingan ma'lumot. |
| **Local data** | Foydalanuvchi ilovada qo'shgan/o'zgartirgan ma'lumot. |
| **Sync** | Local data'ni `data/*.json` ga eksport qilib, `data-sync` branch'ga push qilish va PR ochish. |

## 4. Arxitektura va stack

### 4.1 Umumiy ko'rinish

```
┌──────────────────────── toolbook (bitta Go binary) ────────────────────────┐
│                                                                             │
│  embed: web/out (Next.js static export)    embed: data/*.json, schema/     │
│            │                                        │                       │
│  ┌─────────▼─────────┐   ┌──────────────┐   ┌───────▼────────┐              │
│  │ Static handler    │   │ /api/v1 JSON │──▶│ Store (SQLite) │◀── importer │
│  │ + CSP / headers   │   │ handlers     │   │ WAL + FTS5     │              │
│  └───────────────────┘   └──────┬───────┘   └───────┬────────┘              │
│                                 │                   │                       │
│                          ┌──────▼───────┐   ┌───────▼────────┐              │
│                          │ validator    │   │ sync (git exec │              │
│                          │ sanitizer    │   │ + GitHub API)  │              │
│                          └──────────────┘   └────────────────┘              │
└──────────── listens on 127.0.0.1:7777 only ─────────────────────────────────┘
                 ▲
          brauzer (http://127.0.0.1:7777)
```

### 4.2 Stack (MUST)

| Qatlam | Tanlov | Izoh |
|---|---|---|
| Backend | **Go** (oxirgi stable, ≥ 1.24) | Faqat stdlib `net/http` (1.22+ pattern routing). Framework yo'q. |
| DB | **SQLite** + **FTS5** | Driver: `modernc.org/sqlite` (pure Go, CGO yo'q → oson cross-compile). |
| Frontend | **Next.js** (App Router, oxirgi stable) + **TypeScript strict** + **Tailwind CSS v4** | `output: 'export'` — statik fayllar, Node runtime yo'q. |
| Paket menejeri | **pnpm** | `web/` ichida. |
| Fontlar | Inter (UI), JetBrains Mono (buyruqlar) | `@fontsource/*` orqali lokal, CDN yo'q. |
| Ikonlar (tool) | Simple Icons (`simple-icons` npm) | Build vaqtida embed. |
| UI ikonlar | `lucide-react` | Tree-shaken. |
| Release | GoReleaser + GitHub Actions | Linux/Windows/macOS, amd64/arm64. |
| Docker | MAY | Ixtiyoriy image (§16.3). |

### 4.3 Ruxsat etilgan Go bog'liqliklar

Faqat shular (yangi bog'liqlik qo'shish uchun PR'da asoslash MUST):

- `modernc.org/sqlite` — DB
- `github.com/santhosh-tekuri/jsonschema/v6` — JSON Schema validatsiya
- `github.com/microcosm-cc/bluemonday` — HTML sanitizer
- `github.com/oklog/ulid/v2` — ID
- `github.com/zalando/go-keyring` — GitHub tokenni OS keyring'da saqlash

CLI uchun stdlib `flag` ishlatiladi (cobra yo'q).

### 4.4 Ruxsat etilgan frontend bog'liqliklar

`next`, `react`, `react-dom`, `tailwindcss`, `@tanstack/react-query`, `react-markdown` (raw HTML'siz), `lucide-react`, `simple-icons`, `@fontsource/inter`, `@fontsource/jetbrains-mono`, `clsx`. Dev: `typescript`, `eslint`, `prettier`, `vitest`, `@testing-library/react`, `@playwright/test`. Boshqasi — asoslash bilan.

### 4.5 Static export cheklovi

Next.js static export'da dinamik segmentlar (`/tool/[slug]`) build vaqtida ma'lum bo'lishi kerak, tool'lar esa runtime'da qo'shiladi. Shuning uchun **marshrutlar query parametr bilan** quriladi: `/tool?slug=nmap&cat=port-scanning&page=3`. Go static handler noma'lum yo'llar uchun `404.html` qaytaradi.

## 5. Repo tuzilishi

```
ToolBook/
├── README.md                 # o'zbekcha + inglizcha, disclaimer, mualliflik
├── LICENSE                   # MIT, Copyright (c) 2026 outis (Yescrypt)
├── SPEC.md                   # shu hujjat
├── PROMPT.md                 # Claude Code uchun boshlash prompti
├── CLAUDE.md                 # Claude Code qoidalari
├── CONTRIBUTING.md  CODE_OF_CONDUCT.md  SECURITY.md  CHANGELOG.md
├── .claude/
│   ├── settings.json         # default model: Opus
│   └── agents/*.md           # subagentlar (Sonnet/Haiku/Opus reviewer)
├── .github/
│   ├── CODEOWNERS
│   ├── PULL_REQUEST_TEMPLATE.md
│   ├── ISSUE_TEMPLATE/{bug.yml,command-request.yml,tool-request.yml,config.yml}
│   ├── dependabot.yml
│   └── workflows/{ci.yml,data-validate.yml,release.yml,codeql.yml}
├── cmd/toolbook/main.go      # CLI kirish nuqtasi
├── internal/
│   ├── app/                  # config, data dir, wiring
│   ├── server/               # http server, middleware, static, csp
│   ├── api/                  # handlerlar (/api/v1)
│   ├── store/                # SQLite, migrations, queries
│   │   └── migrations/*.sql
│   ├── model/                # Go structlar (Tool, Command, …)
│   ├── validate/             # schema + qoidalar (CI ham shuni ishlatadi)
│   ├── sanitize/             # matn/markdown/SVG tozalash
│   ├── placeholder/          # target validatsiya va to'ldirish
│   ├── importer/             # data/*.json → SQLite; repair/ (tolerant JSON), bulk import, aiprompt.tmpl
│   ├── exporter/             # SQLite → data/*.json (deterministik), md cheat-sheet
│   ├── sync/                 # git + GitHub API
│   ├── icons/                # simple-icons lookup, letter avatar
│   └── version/              # versiya + mualliflik satri
├── web/                      # Next.js ilova
│   ├── src/app/...           # sahifalar (§9)
│   ├── src/components/...
│   ├── src/lib/{api.ts,placeholders.ts,keyboard.ts,i18n.ts}
│   ├── src/i18n/{uz.json,en.json}
│   ├── src/styles/{tokens.css,globals.css}
│   └── scripts/csp-hashes.mjs
├── data/
│   ├── registry.json            # placeholder'lar, install usullari, command_kinds (§6.9.2)
│   ├── tools/<tool-slug>.json   # har bir tool alohida fayl
│   └── workflows/<slug>.json
├── schema/
│   ├── tool.v1.json
│   ├── workflow.v1.json
│   └── import.v1.json        # ommaviy import bundle (§14.1)
├── docs/
│   └── AI_IMPORT_PROMPT.md   # AI uchun tayyor prompt (§14.1.6)
├── ci/
│   ├── allowed-domains.txt
│   └── forbidden-patterns.txt
├── scripts/check-headers.sh
├── Makefile
├── .goreleaser.yaml
└── Dockerfile
```

## 6. Ma'lumotlar modeli

### 6.1 Section'lar (qat'iy ro'yxat)

| slug | uz | en | Tartib |
|---|---|---|---|
| `recon` | Razvedka (Recon) | Recon | 1 |
| `scanning` | Skanerlash | Scanning | 2 |
| `web` | Web | Web | 3 |
| `exploitation` | Ekspluatatsiya va post-ekspluatatsiya | Exploitation & Post-exploitation | 4 |
| `bugbounty` | Bug Bounty | Bug Bounty | 5 |
| `workflows` | Workflow'lar | Workflows | 6 |
| `basic` | Asosiy toollar (linux, git, docker, curl, jq) | Basic tools | 7 |
| `wordlists` | Wordlist va payloadlar | Wordlists & payloads | 8 |

Section'lar kodda konstanta sifatida (`internal/model/sections.go`) va `schema/tool.v1.json` da `enum` sifatida turadi. Yangi section qo'shish faqat SPEC o'zgarishi bilan.

`wordlists` section'ida katta wordlist fayllarining o'zi saqlanmaydi; u yerda SecLists, assetnote va h.k. uchun yuklab olish va ishlatish buyruqlari, hamda qisqa payload namunalari (masalan XSS polyglot) bo'ladi.

### 6.2 Teglar va risk

- **Teglar** (qat'iy ro'yxat, ko'p tanlov): `real` (amaliyotda tez-tez ishlatiladi), `beginner` (yangi boshlovchilar uchun), `noisy` (ko'p trafik/IDS'ga tushadi), `stealth` (sekin/yashirin).
- **Risk** (bitta, majburiy):
  - `passive` — yashil `#22C55E`: targetga to'g'ridan-to'g'ri tegmaydi yoki faqat o'qiydi (OSINT, DNS so'rov).
  - `noisy` — sariq `#EAB308`: aktiv skan, ko'p so'rov.
  - `attack` — qizil `#EF4444`: ekspluatatsiya, brute-force, payload yuborish.

### 6.3 Data fayl formati: `data/tools/<slug>.json`

Bitta fayl = bitta tool (kategoriyalari va barcha buyruqlari bilan). Fayl **deterministik** yoziladi (§13.3), shunda git diff kichik bo'ladi.

```json
{
  "$schema": "../../schema/tool.v1.json",
  "schema_version": 1,
  "tool": {
    "slug": "nmap",
    "name": "Nmap",
    "section": "scanning",
    "extra_sections": ["recon"],
    "description": {
      "uz": "Tarmoq va portlarni skanerlash uchun eng mashhur vosita.",
      "en": "The classic network and port scanner."
    },
    "homepage": "https://nmap.org",
    "repo": "https://github.com/nmap/nmap",
    "icon": { "type": "simpleicons", "value": "nmap" },
    "os": ["linux", "macos", "windows"],
    "install": [
      { "method": "apt",  "command": "sudo apt install -y nmap" },
      { "method": "brew", "command": "brew install nmap" },
      { "method": "choco", "command": "choco install nmap" }
    ],
    "tags": ["real"]
  },
  "categories": [
    { "slug": "host-discovery", "order": 10, "name": { "uz": "Hostlarni aniqlash", "en": "Host discovery" } },
    { "slug": "port-scanning",  "order": 20, "name": { "uz": "Port skanerlash",   "en": "Port scanning" } }
  ],
  "commands": [
    {
      "id": "01JDZ8Q8K2V9X3T6N4M7P5R2CA",
      "category": "port-scanning",
      "title": { "uz": "Servis versiyalarini aniqlash", "en": "Detect service versions" },
      "command": "nmap -sV -p {{PORTS}} {{IP}}",
      "explanation": {
        "uz": {
          "summary": "Ochiq portlarda qaysi servis va qaysi versiya ishlayotganini aniqlaydi.",
          "flags": [
            { "flag": "-sV", "desc": "Servis versiyasini aniqlash (version detection)." },
            { "flag": "-p",  "desc": "Skanerlanadigan portlar ro'yxati, masalan 22,80,443." }
          ],
          "example": "nmap -sV -p 22,80,443 10.0.0.1",
          "notes": "Versiya aniqlash oddiy SYN skandan sekinroq va shovqinliroq."
        },
        "en": {
          "summary": "Identifies which service and version runs on open ports.",
          "flags": [
            { "flag": "-sV", "desc": "Service/version detection." },
            { "flag": "-p",  "desc": "Ports to scan, e.g. 22,80,443." }
          ],
          "example": "nmap -sV -p 22,80,443 10.0.0.1"
        }
      },
      "targets": ["ip", "cidr", "domain", "subdomain"],
      "tags": ["real", "beginner"],
      "risk": "noisy",
      "os": ["linux", "macos", "windows"],
      "author": "outis",
      "created": "2026-11-28",
      "updated": "2026-11-28"
    }
  ]
}
```

**Maydon qoidalari (MUST, schema va validator tekshiradi):**

| Maydon | Qoida |
|---|---|
| `tool.slug` | `^[a-z0-9][a-z0-9-]{0,62}$`, fayl nomiga teng, global unikal. |
| `tool.name` | 1–64 belgi. |
| `tool.section` | §6.1 enum. `extra_sections` ichida `section` takrorlanmaydi. |
| `tool.description` | `uz` yoki `en` dan kamida bittasi, har biri 1–500 belgi. |
| `tool.homepage`, `tool.repo` | ixtiyoriy, faqat `https://`. |
| `tool.icon.type` | `simpleicons` \| `upload` \| `letter`. `upload` faqat lokal (repo'ga chiqmaydi, eksportda `simpleicons`/`letter` ga tushadi). |
| `tool.os` | `linux` \| `macos` \| `windows`, kamida bitta. |
| `tool.install[].method` | `data/registry.json` dagi `install_methods` dan biri (§6.9.2). |
| `categories[].slug` | tool ichida unikal, slug regex. `order` butun son. |
| `commands[].id` | ULID (26 belgi, Crockford base32), global unikal, **hech qachon o'zgarmaydi**. |
| `commands[].category` | shu fayldagi `categories[].slug` dan biri. |
| `commands[].title` | `uz`/`en` dan kamida bittasi, 1–200 belgi. |
| `commands[].command` | 1–4000 belgi, bir yoki ko'p qatorli. Faqat §7.1 placeholder'lari. Real IP/domen/token taqiqlangan (§15.3). |
| `commands[].explanation` | `uz` yoki `en` dan kamida bittasi. `summary` majburiy (1–1000), `flags` ixtiyoriy massiv, `example` ixtiyoriy (≤ 4000), `notes` ixtiyoriy (≤ 2000, markdown subset §12.4). |
| `commands[].targets` | §7.2 turlari, bo'sh massiv = targetga bog'liq emas. |
| `commands[].tags` | §6.2 ro'yxati. |
| `commands[].risk` | majburiy, §6.2. |
| `commands[].os` | ixtiyoriy; bo'lmasa `tool.os` olinadi. |
| `author` | GitHub login yoki ism, ≤ 64. |
| `tool.default_kind`, `commands[].kind` | ixtiyoriy, registrdagi `command_kinds`; default `bash` (§6.9.3). |
| `tool.aliases` | ixtiyoriy, qidiruv uchun boshqa nomlar, global unikal (§6.9.6). |
| `tool.version_tested`, `commands[].min_version`, `max_version`, `deprecated` | ixtiyoriy (§6.9.5). |
| `commands[].literal_braces` | ixtiyoriy boolean, tool'ning o'z `{{…}}` sintaksisi uchun (§6.9.4). |
| `x_*` | ixtiyoriy kengaytma maydonlar, round-trip saqlanadi (§6.9.1). Boshqa noma'lum kalit — xato. |
| `created`, `updated` | `YYYY-MM-DD`. |

Fayl hajmi: 2000 buyruqli tool ~ 2–5 MB. Bu qabul qilinadi. Agar bitta fayl 20 MB dan oshsa, CI ogohlantiradi.

### 6.4 Workflow formati: `data/workflows/<slug>.json`

```json
{
  "$schema": "../../schema/workflow.v1.json",
  "schema_version": 1,
  "slug": "subdomain-to-nuclei",
  "title": { "uz": "Subdomenlardan nuclei skanigacha", "en": "Subdomains to nuclei" },
  "description": { "uz": "Bug bounty uchun klassik recon zanjiri." },
  "targets": ["domain"],
  "risk": "noisy",
  "tags": ["real"],
  "steps": [
    { "order": 1, "command_id": "01JDZ...A", "note": { "uz": "Passiv subdomenlarni yig'amiz." } },
    { "order": 2, "inline": { "command": "cat subs.txt | httpx -silent -o live.txt", "title": { "uz": "Tirik hostlar" } } },
    { "order": 3, "command_id": "01JDZ...B" }
  ],
  "author": "outis", "created": "2026-11-28", "updated": "2026-11-28"
}
```

Har bir qadam `command_id` (mavjud buyruqqa havola) **yoki** `inline` (to'liq buyruq) dan aynan bittasiga ega. Validator havolalar mavjudligini tekshiradi. Workflow'ning risk darajasi qadamlardagi eng yuqori riskdan past bo'lishi mumkin emas.

### 6.5 JSON Schema versiyalash

- `schema/tool.v1.json`, `schema/workflow.v1.json` — JSON Schema draft 2020-12.
- Har bir data faylda `schema_version` (integer).
- Mos kelmaydigan o'zgarish → `tool.v2.json` + `internal/importer` da v1→v2 migratsiya funksiyasi. Eski versiya kamida bitta major release davomida o'qiladi.
- Importer noma'lum `schema_version` ni rad etadi va aniq xato chiqaradi.

### 6.6 SQLite sxemasi

DB fayli: `<data-dir>/toolbook.db`. Pragmalar: `journal_mode=WAL`, `foreign_keys=ON`, `busy_timeout=5000`, `synchronous=NORMAL`. Bitta yozuvchi connection (`SetMaxOpenConns(1)` yozish pool'i uchun), o'qish uchun alohida pool.

Migratsiyalar: `internal/store/migrations/NNNN_name.sql`, embed qilinadi, `schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT)` jadvali orqali tartib bilan qo'llanadi, har biri tranzaksiya ichida.

```sql
-- 0001_init.sql
CREATE TABLE tools (
  slug            TEXT PRIMARY KEY,
  name            TEXT NOT NULL,
  section         TEXT NOT NULL,
  extra_sections  TEXT NOT NULL DEFAULT '[]',      -- JSON array
  desc_uz         TEXT, desc_en TEXT,
  homepage        TEXT, repo TEXT,
  icon_type       TEXT NOT NULL DEFAULT 'letter',  -- simpleicons|upload|letter
  icon_value      TEXT,
  os              TEXT NOT NULL DEFAULT '[]',
  install         TEXT NOT NULL DEFAULT '[]',
  tags            TEXT NOT NULL DEFAULT '[]',
  source          TEXT NOT NULL,                   -- core|local|override
  deleted         INTEGER NOT NULL DEFAULT 0,      -- tombstone (core uchun)
  dirty           INTEGER NOT NULL DEFAULT 0,      -- sync kutmoqda
  created TEXT NOT NULL, updated TEXT NOT NULL
);
CREATE INDEX tools_section ON tools(section) WHERE deleted = 0;

CREATE TABLE categories (
  tool_slug TEXT NOT NULL REFERENCES tools(slug) ON DELETE CASCADE,
  slug      TEXT NOT NULL,
  name_uz   TEXT, name_en TEXT,
  ord       INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (tool_slug, slug)
);

CREATE TABLE commands (
  pk           INTEGER PRIMARY KEY,               -- FTS rowid uchun
  id           TEXT NOT NULL UNIQUE,              -- ULID
  tool_slug    TEXT NOT NULL REFERENCES tools(slug) ON DELETE CASCADE,
  category     TEXT NOT NULL,
  title_uz     TEXT, title_en TEXT,
  command      TEXT NOT NULL,
  norm_hash    TEXT NOT NULL,                     -- §6.7
  expl_uz      TEXT, expl_en TEXT,                -- explanation JSON
  targets      TEXT NOT NULL DEFAULT '[]',
  target_mask  INTEGER NOT NULL DEFAULT 0,        -- bitmask, tez filtr uchun
  tag_mask     INTEGER NOT NULL DEFAULT 0,        -- real=1 beginner=2 noisy=4 stealth=8
  risk         INTEGER NOT NULL,                  -- 0 passive, 1 noisy, 2 attack
  os           TEXT,
  kind         TEXT,                              -- NULL = tool.default_kind
  extra        TEXT NOT NULL DEFAULT '{}',        -- x_* maydonlar, min/max_version, deprecated, literal_braces (JSON)
  author       TEXT,
  source       TEXT NOT NULL,                     -- core|local|override
  deleted      INTEGER NOT NULL DEFAULT 0,
  dirty        INTEGER NOT NULL DEFAULT 0,
  created TEXT NOT NULL, updated TEXT NOT NULL,
  FOREIGN KEY (tool_slug, category) REFERENCES categories(tool_slug, slug)
);
CREATE UNIQUE INDEX commands_dup  ON commands(tool_slug, norm_hash) WHERE deleted = 0;
CREATE INDEX commands_list ON commands(tool_slug, category, id) WHERE deleted = 0;
CREATE INDEX commands_risk ON commands(tool_slug, risk) WHERE deleted = 0;

CREATE VIRTUAL TABLE commands_fts USING fts5(
  title_uz, title_en, command, summary_uz, summary_en, tool_slug UNINDEXED,
  content='', contentless_delete=1,
  tokenize = "unicode61 remove_diacritics 2 tokenchars '-_./:'"
);
-- commands INSERT/UPDATE/DELETE triggerlari commands_fts ni yangilaydi
-- (rowid = commands.pk). contentless_delete SQLite >= 3.43 talab qiladi
-- (modernc.org/sqlite buni qo'llaydi; P1 da test bilan tasdiqlanadi).

CREATE TABLE workflows (
  slug TEXT PRIMARY KEY, title_uz TEXT, title_en TEXT, desc_uz TEXT, desc_en TEXT,
  targets TEXT NOT NULL DEFAULT '[]', risk INTEGER NOT NULL, tags TEXT NOT NULL DEFAULT '[]',
  steps TEXT NOT NULL,                              -- JSON
  author TEXT, source TEXT NOT NULL, deleted INTEGER NOT NULL DEFAULT 0,
  dirty INTEGER NOT NULL DEFAULT 0, created TEXT NOT NULL, updated TEXT NOT NULL
);

-- faqat lokal jadvallar (HECH QACHON eksport/sync qilinmaydi)
CREATE TABLE favorites (command_id TEXT PRIMARY KEY, added TEXT NOT NULL);
CREATE TABLE history   (id INTEGER PRIMARY KEY, command_id TEXT NOT NULL, copied_at TEXT NOT NULL);
CREATE INDEX history_time ON history(copied_at DESC);
CREATE TABLE targets   (id INTEGER PRIMARY KEY, kind TEXT NOT NULL, value TEXT NOT NULL,
                        label TEXT, active INTEGER NOT NULL DEFAULT 0, created TEXT NOT NULL);
CREATE TABLE settings  (key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE sync_log  (id INTEGER PRIMARY KEY, started TEXT, finished TEXT, status TEXT,
                        commit_sha TEXT, pr_url TEXT, message TEXT);
```

`history` cheklovi: oxirgi 5000 yozuv saqlanadi, eskisi avtomatik o'chiriladi.

### 6.7 Dublikatni aniqlash

`norm_hash = sha256(normalize(command))[:16 hex]`, bunda `normalize`:

1. CRLF → LF, boshi/oxiridagi bo'shliqlar olib tashlanadi.
2. Ketma-ket bo'shliq/tab bitta bo'shliqqa.
3. Satr oxiridagi `\` + yangi qator bitta bo'shliqqa (ko'p qatorli buyruq bir qatorga).
4. Placeholder nomlari o'zgarmaydi (`{{IP}}` va `{{DOMAIN}}` farq qiladi).
5. Katta-kichik harf **saqlanadi** (flaglar case-sensitive).

- Bir tool ichida bir xil `norm_hash` — **xato** (DB unique index, API `409 Conflict`, CI fail).
- "Deyarli dublikat": tokenlar saralangan holda hash bir xil bo'lsa (`nmap -sV -p 80 {{IP}}` va `nmap -p 80 -sV {{IP}}`) — **ogohlantirish** (API javobida `warnings`, CI'da PR izohi, fail emas).
- `POST /api/v1/commands/check-duplicate` — forma to'ldirilayotganda real vaqtda tekshirish.

### 6.8 Core va local ma'lumot birlashuvi

- Binary'ga `data/` embed qilinadi. Ishga tushganda importer embed qilingan ma'lumot hash'ini `settings.core_data_hash` bilan solishtiradi; farq bo'lsa core yozuvlarni **upsert** qiladi.
- `source='local'` (foydalanuvchi yaratgan) va `source='override'` (foydalanuvchi core yozuvni tahrirlagan) yozuvlar importda **ustidan yozilmaydi**.
- Core yozuvni o'chirish — `deleted=1` tombstone, `dirty=1`. Sync PR'da u fayldan olib tashlanadi.
- Agar override qilingan buyruq core'da ham o'zgargan bo'lsa: lokal versiya qoladi, UI'da "Upstream'da yangilangan" belgisi va "Upstream versiyasini olish" tugmasi ko'rsatiladi.
- `toolbook serve --data-dir-repo <path>` (MAY): embed o'rniga diskdagi repo `data/` papkasidan o'qish (development uchun).

### 6.9 Kengaytiriluvchanlik va kalit-qiymat qoidalari

Maqsad: yangi tool yoki tool'ning yangi versiyasi kelganda sxema "sinib" qolmasin, va JSON'dagi kalit-qiymat xatolari jimgina noto'g'ri ma'lumotga aylanmasin.

#### 6.9.1 Kalit (key) qoidalari (MUST)

| Muammo | Qoida | Validator kodi |
|---|---|---|
| **Takrorlangan kalit** `{"risk":"passive","risk":"attack"}` — Go `encoding/json` jimgina oxirgisini oladi | Takroriy kalit **xato**. Parser token-darajada tekshiradi (`json.Decoder.Token()`), qaysi biri to'g'ri ekanini taxmin qilmaydi. | `E_DUP_KEY` |
| **Noma'lum kalit / imlo xatosi** `"comand"`, `"Risk"` | Schema'da `additionalProperties: false`. Noma'lum kalit — xato va eng yaqin to'g'ri kalit taklif qilinadi (Levenshtein ≤ 2: "`comand` → `command`?"). | `E_UNKNOWN_KEY` |
| **Kalit uslubi** | Data fayllarda barcha kalitlar faqat kichik harf `snake_case`, ASCII. Alias'lar (`cmd`, `desc` …) **faqat** import normalizatsiyasida (§14.1.3) qabul qilinadi, data fayllarga hech qachon yozilmaydi. | `E_UNKNOWN_KEY` |
| **Kengaytma maydonlar** | Kelajakdagi yoki tajriba maydonlari uchun faqat `x_` prefiksli kalitlar ruxsat (`"x_mitre": "T1046"`). Ular validatsiyadan o'tadi (qiymat ≤ 4 KB, ichida HTML yo'q), DB'da `extra` JSON ustunida saqlanadi va eksportda **o'zgarishsiz qaytariladi** (round-trip yo'qolmaydi), UI ularni ko'rsatmaydi. | `E_EXTRA_FIELD` |
| **Bo'sh qiymatlar** | `null` ruxsat etilmaydi; maydon yo'q bo'lsa — kalitni yozmang. `""`, `[]`, `{}` ixtiyoriy maydonlarda "yo'q" deb hisoblanadi va eksportda olib tashlanadi; majburiy maydonda — xato. | `E_SCHEMA` |
| **Tip moslik** | Qat'iy tiplar: `order` — butun son, `schema_version` — butun son, qolgan skalyarlar — satr. `"order": "10"` data faylda xato (importda avtomatik songa aylantiriladi va 🔧 deb belgilanadi). | `E_SCHEMA` |
| **Enum katta-kichik harf** | Enum qiymatlari (`risk`, `tags`, `os`, `section`, `targets`, `kind`) faqat kichik harf. | `E_SCHEMA` |
| **Unicode** | Barcha matn NFC'ga normallashtiriladi. O'zbek apostroflari `ʻ ʼ ’ ‘ \`` qidiruv indeksida `'` ga tenglashtiriladi (`oʻzbek` = `o'zbek` = `o’zbek`); saqlangan matn o'zgarmaydi. | — |
| **Chuqurlik va hajm** | JSON chuqurligi ≤ 16, bitta satr ≤ 64 KB, massiv ≤ 50 000 element. | `E_LENGTH` |

`settings` jadvali ham kalit-qiymat: kalitlar oq ro'yxatda (`internal/app/settings_keys.go`, har biri uchun tip va validator), noma'lum kalitni `PUT /settings` rad etadi (`400`). i18n fayllarida kalitlar to'plami `uz` va `en` da bir xil bo'lishi CI'da tekshiriladi (§11).

#### 6.9.2 Registr: kengayadigan ro'yxatlar kodda emas, ma'lumotda (`data/registry.json`)

Yangi tool ko'pincha yangi placeholder (`{{INTERFACE}}`, `{{HASH}}`, `{{PCAP}}`), yangi o'rnatish usuli yoki yangi buyruq turi talab qiladi. Bular uchun kod o'zgartirish shart emas:

```json
{
  "schema_version": 1,
  "placeholders": [
    { "name": "IP",        "validator": "ip",       "source": "target",  "target": "ip",   "example": "10.0.0.1" },
    { "name": "INTERFACE", "validator": "ident",    "source": "setting", "default": "eth0", "example": "eth0",
      "description": { "uz": "Tarmoq interfeysi", "en": "Network interface" } },
    { "name": "PCAP",      "validator": "path",     "source": "setting", "default": "capture.pcap", "example": "capture.pcap" }
  ],
  "install_methods": ["apt", "brew", "go", "pip", "pipx", "cargo", "npm", "docker", "choco", "scoop", "winget", "snap", "gem", "binary", "source"],
  "command_kinds": ["bash", "powershell", "cmd", "filter", "msfconsole", "sql", "payload", "regex", "config", "gui"]
}
```

- **Validatorlar ro'yxati kodda qat'iy** (xavfsizlik shu yerda): `ip`, `cidr`, `domain`, `subdomain`, `url`, `port`, `port_list`, `int`, `ident` (`^[A-Za-z0-9_.-]{1,64}$`), `path` (§7.2 settings qoidasi), `word` (`^[A-Za-z0-9_-]{1,64}$`), `email`, `hex`. Registrdagi yangi placeholder faqat shulardan birini tanlay oladi — shuning uchun yangi placeholder shell injection teshigini ochmaydi.
- Registr o'zgarishi oddiy data PR (CODEOWNERS review) — SPEC o'zgarishi kerak emas. `section`, `tags`, `risk`, `targets`, `os` esa UI va mantiqqa bog'liq, ular kodda qat'iy qoladi.
- Validator, importer, AI prompt (§14.1.6) va frontend placeholder ro'yxatini registrdan oladi (frontend uni `GET /api/v1/registry` orqali).
- Registrdan placeholder o'chirish faqat hech bir buyruq uni ishlatmasa mumkin (CI tekshiradi).

#### 6.9.3 Buyruq turi (`kind`) — har narsa ham shell buyrug'i emas

Wireshark display filtri, Metasploit konsol buyrug'i, SQLi payload, PowerShell — ular bash emas. Shuning uchun:

- `tool.default_kind` (default `bash`) va ixtiyoriy `commands[].kind` (registrdagi `command_kinds` dan).
- `kind` ta'sir qiladi: UI'dagi prompt belgisi (`$`, `PS>`, `msf6 >`, filtr uchun belgisiz), sintaksis rangi, `forbidden-patterns.txt` qaysi qoidalari qo'llanishi (shell qoidalari `filter`/`sql`/`payload` ga qo'llanmaydi, ularning o'z qoidalari bor), va eksport qilingan cheat-sheet'dagi kod bloki tili.
- `gui` — GUI qadamlari (masalan Burp menyusi): `command` matn sifatida ko'rsatiladi, Copy tugmasi bor, lekin prompt belgisi va placeholder to'ldirish ham ishlaydi.

#### 6.9.4 Placeholder bilan to'qnashuv: tool'ning o'z `{{…}}` sintaksisi

Ba'zi tool va payloadlar `{{ }}` ni o'zi ishlatadi: nuclei shablonlari `{{BaseURL}}`, SSTI payload `{{7*7}}`, Jinja/Go/Helm shablonlari.

- Placeholder deb **faqat registrda bor nom** tanib olinadi: `{{` + registr nomi + `}}` (aniq moslik, bo'shliqsiz, katta harf). Boshqa har qanday `{{…}}` oddiy matn: to'ldirilmaydi, o'zgartirilmaydi.
- Registrda yo'q, lekin placeholderga o'xshash (`^\{\{[A-Z][A-Z0-9_]*\}\}$`, masalan `{{RHOST}}`) — validator ogohlantiradi va eng yaqinini taklif qiladi (`{{RHOST}}` → `{{IP}}`?). Agar bu haqiqatan tool sintaksisi bo'lsa, buyruqqa `"literal_braces": true` qo'yiladi — u holda ogohlantirish bo'lmaydi va faqat registr nomlari to'ldiriladi.
- Escape: `\{{IP}}` — matnda aynan `{{IP}}` bo'lib qoladi (to'ldirilmaydi).
- Import normalizatsiyasi (§14.1.3) `{IP}`/`<IP>` ni `{{IP}}` ga aylantirishni `kind` = `payload`/`config` va `literal_braces: true` bo'lgan buyruqlarda **qilmaydi**.

| Kod | Tekshiruv | Daraja |
|---|---|---|
| `W_UNKNOWN_PLACEHOLDER` | `{{UPPER_CASE}}` registrda yo'q va `literal_braces` yo'q | warning |
| `E_PLACEHOLDER` | registr nomi noto'g'ri shaklda (`{{ IP }}`, `{{ip}}`) — tuzatish taklifi bilan | error |

#### 6.9.5 Tool versiyalari o'zgarganda

Tool'lar yangilanadi: flaglar o'zgaradi yoki olib tashlanadi (amass v4, nuclei v3, Wireshark'da `bootp` → `dhcp`). Buyruq yolg'on ma'lumotga aylanmasligi uchun:

- `tool.version_tested` (ixtiyoriy satr, masalan `"4.4"`) — ma'lumot qaysi versiyada tekshirilgani.
- Buyruqda ixtiyoriy `min_version` / `max_version` (SemVer-ga o'xshash satr; taqqoslash `internal/model/version.go`, noma'lum format → faqat ko'rsatiladi, taqqoslanmaydi).
- Buyruqda ixtiyoriy `deprecated`: `{ "since": "4.0", "replaced_by": "<command id>", "note": { "uz": "…", "en": "…" } }`. UI'da kulrang "Eskirgan" badge, Info'da almashtiruvchi buyruqqa havola, qidiruvda pastroqda. O'chirilmaydi (eski versiya ishlatuvchilar uchun kerak).
- CommandRow'dagi `⋯` menyusida **"Ishlamayapti / eskirgan"** — GitHub issue sahifasini oldindan to'ldirilgan shablon bilan ochadi (tool, buyruq ID, versiya maydoni); ToolBook o'zi hech narsa yubormaydi.
- `W_DEPRECATED_NO_REPLACEMENT`: `deprecated` bor, lekin `replaced_by` ham, `note` ham yo'q — warning.

#### 6.9.6 Nom o'zgarishlari va barqarorlik

- `tool.slug`, `category.slug`, `command.id` — **o'zgarmas identifikatorlar**. Ko'rinadigan nomlar (`name`, `title`) erkin o'zgaradi.
- `tool.aliases` (ixtiyoriy massiv, masalan wireshark uchun `["tshark"]`, metasploit uchun `["msfconsole", "msfvenom"]`): qidiruvda topiladi, slug sifatida ishlatilmaydi, global unikal.
- Tool nomi o'zgarsa yoki ikki tool birlashsa: eski fayl o'chirilmaydi, `"moved_to": "<new-slug>"` bilan bo'sh qoldiriladi (bitta major versiya davomida), importer buyruqlarni yangi tool'ga ko'chiradi, ID'lar saqlanadi, favorites/history buzilmaydi.
- Kategoriya o'chirilsa — undagi buyruqlar avval boshqa kategoriyaga ko'chiriladi (§8.4: bo'sh bo'lmagan kategoriyani o'chirish → 409).

#### 6.9.7 Sxema versiyasi orqaga va oldinga moslik

- Yangi **ixtiyoriy** maydon qo'shish = minor o'zgarish, `schema_version` o'zgarmaydi, lekin eski ToolBook bu maydonni bilmasa `E_UNKNOWN_KEY` bermasligi uchun: ilova o'z versiyasidan **yangi** data'ni o'qiganda (`registry.json` dagi `min_app_version` > joriy versiya) noma'lum kalitlarni xato emas, ogohlantirish deb hisoblaydi va `extra` ga saqlaydi; UI'da "ToolBook'ni yangilang" banneri.
- Majburiy maydon qo'shish, nom o'zgartirish yoki ma'nosini o'zgartirish = `schema_version` +1 + importer'da migratsiya funksiyasi (§6.5) + golden test.
- `schema_version` ilova bilganidan katta bo'lsa — fayl o'tkazib yuboriladi, aniq xabar: "Bu ma'lumot ToolBook vX+ uchun, yangilang". Boshqa fayllar ishlashda davom etadi (bitta fayl butun ilovani to'xtatmaydi).

#### 6.9.8 Bir tool'dagi buzilgan fayl boshqalariga ta'sir qilmaydi

- Importer har bir faylni alohida tranzaksiyada yuklaydi. Xato bo'lgan fayl o'tkazib yuboriladi, xato `/settings` → "Ma'lumot holati" bo'limida va ishga tushish logida ko'rsatiladi; qolgan tool'lar ishlaydi.
- CI'da esa har qanday xato = fail (main'ga buzilgan ma'lumot tushmaydi).

## 7. Target va placeholder tizimi

### 7.1 Placeholder'lar (boshlang'ich ro'yxat, `data/registry.json` da — §6.9.2)

| Placeholder | Manba | Misol (data'da faqat shu kabi) |
|---|---|---|
| `{{IP}}` | target `ip` | `10.0.0.1` |
| `{{CIDR}}` | target `cidr` | `10.0.0.0/24` |
| `{{DOMAIN}}` | target `domain` | `example.com` |
| `{{SUBDOMAIN}}` | target `subdomain` | `api.example.com` |
| `{{URL}}` | target `url` yoki domen'dan `https://{{DOMAIN}}` | `https://example.com` |
| `{{FILE}}` | yuklangan `domains.txt` ning lokal absolyut yo'li | `domains.txt` |
| `{{PORT}}`, `{{PORTS}}` | sozlamalar (default `80`, `1-1000`) | `22,80,443` |
| `{{WORDLIST}}` | sozlamalar (default SecLists yo'li) | `/usr/share/seclists/Discovery/Web-Content/common.txt` |
| `{{OUTPUT}}` | sozlamalar (default `out`) | `out` |
| `{{LHOST}}`, `{{LPORT}}` | sozlamalar | `10.0.0.2`, `4444` |
| `{{USER}}`, `{{USERLIST}}`, `{{PASSLIST}}` | sozlamalar | `admin`, `users.txt` |
| `{{THREADS}}` | sozlamalar (default `50`) | `50` |

Sintaksis: `{{NAME}}`, NAME registrda bo'lishi kerak. Yangi placeholder (`{{INTERFACE}}`, `{{HASH}}`, `{{PCAP}}` …) `data/registry.json` ga qo'shiladi va kodda qat'iy belgilangan validatorlardan birini tanlaydi (§6.9.2); SPEC o'zgarishi kerak emas. Tool'ning o'z `{{…}}` sintaksisi bilan to'qnashuv qoidalari — §6.9.4.

### 7.2 Target turlari va validatsiya

| kind | Qabul qilinadigan format (regex/parser) |
|---|---|
| `ip` | Go `netip.ParseAddr` (IPv4 yoki IPv6), zona (`%eth0`) taqiqlangan |
| `cidr` | `netip.ParsePrefix` |
| `domain` | RFC 1123, `^(?=.{1,253}$)([a-z0-9](-?[a-z0-9])*\.)+[a-z]{2,63}$` (kichik harfga keltiriladi), IDN → punycode |
| `subdomain` | `domain` bilan bir xil, lekin kamida 3 label |
| `url` | `net/url`, sxema faqat `http`/`https`, userinfo yo'q, `\s"'\`<>` yo'q |
| `file` | `.txt`, ≤ 5 MB, ≤ 50 000 qator, har bir qator `domain`/`subdomain`/`ip` sifatida validatsiya qilinadi; noto'g'ri qatorlar tashlab yuboriladi va soni ko'rsatiladi |

**Shell injection himoyasi (MUST):** target qiymatlarida quyidagilar bo'lsa rad etiladi: bo'shliq, `; | & $ \` ( ) < > \ ' " * ? ! { } [ ] #` va har qanday boshqaruv belgisi (newline, tab, NUL). Validatsiya **ham backend'da (Go), ham frontend'da (TS)** bir xil qoidalar bilan; ikkalasi uchun umumiy test vektorlari fayli bor: `internal/placeholder/testdata/vectors.json` (frontend testlari ham shu faylni o'qiydi).

Settings placeholder'lari (`{{WORDLIST}}`, `{{OUTPUT}}` …) uchun ham xuddi shu qoida, lekin `/`, `\`(faqat Windows yo'li uchun), `.`, `-`, `_`, `:` ruxsat.

### 7.3 To'ldirish va saralash

- Faol target bitta (yoki bitta `file`). Target bar'da tanlanadi.
- UI buyruqni ko'rsatganda placeholder'lar ajratib ko'rsatiladi: to'ldirilgani `secondary` rangda, to'ldirilmagani `primary` rangda kesik chiziq bilan.
- Ro'yxat filtri: "Faqat mos buyruqlar" (default **o'chiq**) yoqilsa `target_mask & active_kind != 0` yoki `targets=[]` bo'lganlar ko'rsatiladi.
- Saralash (default): mos keluvchilar avval, keyin `category.ord`, keyin `id`. Backend `ORDER BY (target_mask & ?) = 0, cat_ord, id`.
- To'ldirish faqat **frontend'da** amalga oshadi (target serverdan bir marta olinadi), API buyruqlarni xom shablon ko'rinishida qaytaradi.
- `domain` target bo'lsa `{{URL}}` → `https://<domain>`; `subdomain` bo'lsa `{{DOMAIN}}` ham shu qiymat bilan to'ldiriladi (lekin aksi emas).

## 8. Backend: CLI va HTTP API

### 8.1 CLI

```
toolbook serve    [--port 7777] [--data-dir DIR] [--open] [--data-dir-repo PATH]
toolbook validate PATH...           # data fayllarni tekshiradi (CI shuni ishlatadi), exit 1 xatoda
toolbook import   FILE.zip          # backup'ni tiklash
toolbook import-json FILE.json [--tool SLUG] [--dry-run] [--fix-only --out F]  # §14.1
toolbook export   --out FILE.zip [--include-local-only]
toolbook export   --data-repo PATH  # data/*.json ni deterministik yozadi
toolbook sync     [--dry-run]       # §13
toolbook new-id                      # yangi ULID chiqaradi
toolbook version | --version         # "ToolBook vX.Y.Z (commit, date) — built by outis / Yescrypt"
```

- `--data-dir` default: `os.UserConfigDir()/ToolBook` (Linux `~/.config/ToolBook`, macOS `~/Library/Application Support/ToolBook`, Windows `%AppData%\ToolBook`). Ruxsatlar `0700`, DB fayli `0600`.
- `--port` band bo'lsa aniq xato chiqadi (avtomatik boshqa port tanlanmaydi).
- `--open` brauzerni ochadi (`xdg-open`/`open`/`rundll32`, URL fixed).
- `--listen` flagi **yo'q**. Manzil har doim `127.0.0.1`. Faqat `TOOLBOOK_IN_DOCKER=1` env bo'lsa `0.0.0.0` (§16.3).

### 8.2 HTTP server sozlamalari

`ReadHeaderTimeout 5s`, `ReadTimeout 30s`, `WriteTimeout 60s`, `IdleTimeout 120s`, `MaxHeaderBytes 64KB`. Graceful shutdown (SIGINT/SIGTERM, 10s). Panic recovery middleware (stack trace faqat logga, klientga emas).

Log: stdlib `log/slog`, text format stderr'ga; target qiymatlari va so'rov body'si **logga yozilmaydi**.

### 8.3 API umumiy qoidalari

- Prefiks: `/api/v1`. Format: JSON (UTF-8). Xatolar: RFC 9457 `application/problem+json`: `{ "type", "title", "status", "detail", "errors": [{ "field", "code", "message" }] }`.
- Pagination: `page` (1 dan), `per_page` **qat'iy 100** (boshqa qiymat e'tiborsiz). Javob:
  ```json
  { "items": [], "page": 3, "per_page": 100, "total": 1840, "pages": 19, "warnings": [] }
  ```
- Global qidiruvda maksimal 100 sahifa (10 000 natija); undan ko'p bo'lsa `"truncated": true` va UI "Qidiruvni aniqlashtiring" deydi.
- Tillar: kontent ikkala tilda qaytadi (`title: {uz, en}`); frontend tanlaydi.
- Barcha mutatsiyalar (POST/PUT/PATCH/DELETE) CSRF himoyasidan o'tadi (§12.2).
- Body limitlari: JSON 1 MB, ikon 256 KB, `domains.txt` 5 MB, backup zip 200 MB.

### 8.4 Endpointlar

| Metod | Yo'l | Vazifa |
|---|---|---|
| GET | `/health` | `{ "status": "ok", "version": "…" }` |
| GET | `/session` | `{ "csrf": "<token>", "first_run": bool, "disclaimer_accepted": bool }` |
| GET | `/sections` | section'lar + har biridagi tool soni |
| GET | `/tools?section=&q=&page=` | tool'lar ro'yxati (100 ta/sahifa) |
| POST | `/tools` | yangi tool (`source=local`) |
| GET | `/tools/{slug}` | tool + kategoriyalar + buyruqlar soni (kategoriya bo'yicha) |
| PATCH | `/tools/{slug}` | tahrirlash (core bo'lsa `override`) |
| DELETE | `/tools/{slug}` | local → o'chirish; core → tombstone |
| PUT | `/tools/{slug}/icon` | multipart, png/webp/svg ≤ 256 KB |
| GET | `/tools/{slug}/icon` | ikon (upload → simpleicons → letter avatar SVG) |
| POST | `/tools/{slug}/categories` | kategoriya qo'shish |
| PATCH/DELETE | `/tools/{slug}/categories/{cat}` | (bo'sh bo'lmagan kategoriyani o'chirish → 409) |
| GET | `/tools/{slug}/commands?category=&q=&tags=&risk=&target=&match_only=&page=` | buyruqlar, 100 ta/sahifa |
| POST | `/tools/{slug}/commands` | buyruq qo'shish (ULID server beradi) |
| GET | `/commands/{id}` | bitta buyruq |
| PATCH | `/commands/{id}` | tahrirlash |
| DELETE | `/commands/{id}` | o'chirish / tombstone |
| POST | `/commands/check-duplicate` | `{ tool, command }` → `{ duplicate: id\|null, near: [id] }` |
| GET | `/search?q=&section=&tool=&tags=&risk=&target=&page=` | FTS5 global qidiruv |
| GET | `/workflows`, `/workflows/{slug}` | |
| POST/PATCH/DELETE | `/workflows[/{slug}]` | |
| GET/POST/DELETE | `/favorites[/{command_id}]` | |
| GET | `/history?page=` · POST `/history` `{command_id}` · DELETE `/history` (tozalash) | |
| GET | `/targets` · POST `/targets` · PUT `/targets/{id}/activate` · DELETE `/targets/{id}` | |
| POST | `/targets/file` | multipart `domains.txt` → `{ accepted, rejected }` |
| GET/PUT | `/settings` | til, tema, placeholder default'lari, sync sozlamalari (token bundan tashqari) |
| PUT/DELETE | `/settings/github-token` | tokenni keyring'ga yozish/o'chirish; GET yo'q |
| POST | `/sync/run` · GET `/sync/status` | §13 |
| GET | `/export/backup` | zip yuklab olish |
| POST | `/import/backup` | zip yuklash (avval `?dry_run=1` bilan preview) |
| GET | `/export/cheatsheet?tool=&category=&lang=&format=md` | Markdown cheat-sheet |
| POST | `/import/parse`, `/import/format`, `/import/commit` · GET `/import/ai-prompt` | Ommaviy JSON import (§14.1.7) |

Qidiruv: foydalanuvchi so'rovi FTS5 sintaksisiga **xavfsiz** aylantiriladi (har bir token qo'shtirnoqqa olinadi, oxirgi tokenga prefiks `*`), xom FTS sintaksisi qabul qilinmaydi. Natija `bm25()` bo'yicha saralanadi, keyin target mosligi.

## 9. Frontend: sahifalar va UX

### 9.1 Sahifalar

| Yo'l | Mazmun |
|---|---|
| `/` | Dashboard: section kartalari (ikon + tool soni), "Sevimlilar" (8 ta), "Oxirgi nusxalanganlar" (10 ta), umumiy statistika. |
| `/section?s=recon` | Section ichidagi tool kartalari (grid), filtr: OS, teg. |
| `/tool?slug=nmap&cat=&page=` | Tool sahifasi (§9.3). |
| `/search?q=` | Global qidiruv natijalari (CommandRow'lar, qaysi tool'dan ekanligi bilan). |
| `/workflows`, `/workflow?slug=` | Workflow ro'yxati va qadamlar (har qadam CommandRow, raqamlangan, "Hammasini nusxalash"). |
| `/favorites`, `/history` | 100 ta/sahifa pagination bilan. |
| `/targets` | Targetlar boshqaruvi, `domains.txt` yuklash. |
| `/new?type=command&tool=nmap`, `/new?type=tool`, `/edit?id=` | Formalar (§9.5). |
| `/import` | Ommaviy JSON import: editor, auto-repair, formatlash, preview jadval, AI prompt (§14.1). |
| `/settings` | Til, tema, placeholder default'lari, sync, backup/restore. |
| `/about` | Loyiha haqida, **"Built by outis / Yescrypt"**, GitHub havolasi, litsenziya, disclaimer, versiya. |

### 9.2 App shell

- **Sidebar** (desktop ≥ 1024px doimiy, planshet/telefonda drawer): logo + "ToolBook", 8 ta section, pastda Favorites, History, Workflows, Settings, About.
- **Topbar:** qidiruv maydoni (placeholder: "Qidirish… ( / )"), **Target bar** (faol target chip: tur ikonkasi + qiymat + o'zgartirish), til toggle `UZ | EN`, tema toggle, "+ Qo'shish" tugmasi.
- **Footer:** `ToolBook vX.Y.Z · Built by outis / Yescrypt · MIT · GitHub`.

### 9.3 Tool sahifasi

1. **Tool header:** ikon (48px), nom, qisqa tavsif, section badge, OS badge'lari (Linux/macOS/Windows), havolalar (Official site, GitHub), **Install** bloki — tab'lar (`apt | brew | go | …`), har tab'da nusxalanadigan buyruq.
2. **Kategoriya tab'lari** (gorizontal, scroll qilinadigan; "Hammasi" + har kategoriya + soni). URL'da `cat=`.
3. **Filtr qatori:** tool ichida qidiruv, teglar (multi), risk (multi), "Faqat targetga moslar" switch.
4. **Buyruqlar ro'yxati:** 100 ta **CommandRow** (§9.4).
5. **Pagination** (§9.6).

### 9.4 CommandRow (eng muhim komponent)

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ ● [noisy]  Servis versiyalarini aniqlash                    [real][beginner] │
│ ┌──────────────────────────────────────────────────────────────────────────┐ │
│ │ $ nmap -sV -p 1-1000 10.0.0.1                                            │ │
│ └──────────────────────────────────────────────────────────────────────────┘ │
│                                        [☆]  [ⓘ Info]  [⧉ Copy]              │
├──────────────────────────────────────────────────────────────────────────────┤
│ (Info ochilganda)                                                            │
│ Nima qiladi: Ochiq portlarda qaysi servis va versiya ishlayotganini …        │
│ Flaglar:  -sV  Servis versiyasini aniqlash                                   │
│           -p   Skanerlanadigan portlar                                       │
│ Misol:    nmap -sV -p 22,80,443 10.0.0.1                     [⧉]             │
│ Eslatma:  …                                                                  │
│ Targetlar: ip, cidr, domain · OS: linux, macos, windows · muallif: outis     │
└──────────────────────────────────────────────────────────────────────────────┘
```

- Risk nuqta + badge (rang + matn, faqat rangga tayanilmaydi — accessibility).
- Buyruq `JetBrains Mono`, bir nechta qator bo'lsa saqlanadi, uzun qatorlar gorizontal scroll (wrap emas), placeholder highlight (§7.3).
- **Info** tugmasi — `aria-expanded`, panel ochiladi/yopiladi, animatsiya ≤ 150ms (`prefers-reduced-motion` da yo'q).
- **Copy** — `navigator.clipboard.writeText(filled)`; muvaffaqiyatda tugma 1.5s "✓ Nusxalandi" ga o'zgaradi + toast; to'ldirilmagan placeholder qolsa toast ogohlantiradi "{{DOMAIN}} to'ldirilmagan". `POST /history` chaqiriladi. Clipboard API ishlamasa fallback: matn tanlanadi va "Ctrl+C bosing" ko'rsatiladi.
- **☆ Favorite** toggle.
- Kontekst menyu (`⋯`): Tahrirlash, Dublikat yaratish, O'chirish (tasdiq modal bilan), ID'ni nusxalash.
- Tarjima yo'q bo'lsa: boshqa til matni ko'rsatiladi + `Tarjima kerak` / `Translation needed` badge.

### 9.5 Formalar

Buyruq qo'shishning ikki usuli bor: shu forma (bittalab) va `/import` (ommaviy JSON, §14.1).


- **Buyruq qo'shish/tahrirlash:** tool (select), kategoriya (select + "yangi"), sarlavha uz/en, buyruq (mono textarea, placeholder autocomplete `{{`), tushuntirish uz/en (summary, flaglar — dinamik qatorlar, misol, eslatma), targetlar (checkbox), teglar, risk (radio, majburiy), OS.
- Real vaqtda: dublikat tekshiruvi (debounce 400ms), placeholder validatsiyasi, taqiqlangan pattern tekshiruvi (§15.3 bilan bir xil qoidalar, API orqali), "kamida bitta til" qoidasi.
- **Tool qo'shish:** slug (nomdan avtomatik), nom, section, extra section, tavsif uz/en, homepage, repo, OS, install qatorlari, ikon (yuklash / Simple Icons qidiruvi / avtomatik harf).
- Saqlashda xatolar maydon yonida ko'rsatiladi (`problem+json.errors[].field`).

### 9.6 Pagination (endless scroll YO'Q)

- Ko'rinish: `‹ Oldingi  1 … 4 5 [6] 7 8 … 19  Keyingi ›` + "Sahifaga o'tish: [__]".
- Har doim 1 va oxirgi sahifa, joriydan ±2, oraliqda `…`.
- Holat URL'da (`page=`), brauzer "orqaga" ishlaydi, sahifa o'zgarganda ro'yxat tepasiga scroll.
- Keyingi sahifa prefetch qilinadi (TanStack Query `prefetchQuery`).
- `aria-label="Pagination"`, joriy sahifa `aria-current="page"`.

### 9.7 Klaviatura

| Tugma | Amal |
|---|---|
| `/` | Qidiruvga fokus |
| `Esc` | Modal/Info/drawer yopish, qidiruvdan chiqish |
| `j` / `k` | Keyingi/oldingi CommandRow'ga fokus |
| `c` | Fokusdagi buyruqni nusxalash |
| `i` | Info toggle |
| `f` | Sevimli toggle |
| `[` / `]` | Oldingi/keyingi sahifa |
| `t` | Target bar'ni ochish |
| `?` | Shortcutlar ro'yxati modali |

Input/textarea ichida bo'lganda (`/` va `Esc` dan tashqari) shortcutlar ishlamaydi.

### 9.8 Holatlar

Har bir ro'yxat uchun: loading (skeleton qatorlar, spinner emas), bo'sh holat (ikonka + matn + harakat tugmasi, masalan "Birinchi buyruqni qo'shing"), xato (matn + "Qayta urinish"). Server o'chib qolsa: topbar ostida banner "Server bilan aloqa yo'q".

### 9.9 Birinchi ochilish

Modal (yopib bo'lmaydi, faqat qabul qilish): **"Faqat ruxsat etilgan foydalanish uchun / For authorized use only"** — ToolBook'dagi buyruqlar faqat egasi bo'lgan yoki yozma ruxsat olingan tizimlarda ishlatilishi kerak; ruxsatsiz foydalanish qonunga zid; mualliflar javobgar emas. Tugma: "Tushundim va roziman". Qabul `settings.disclaimer_accepted` ga yoziladi. Shu modalda til tanlash ham bor.

## 10. Design system

### 10.1 Tokenlar

Barcha rang/o'lcham **faqat CSS o'zgaruvchilari** orqali (`web/src/styles/tokens.css`), Tailwind v4 `@theme` ularga bog'lanadi. Komponentlarda hex kod yozish **taqiqlangan** (lint qoidasi yoki review). Palitrani almashtirish = faqat `tokens.css` ni o'zgartirish.

Tanlangan palitra: **"Odyssey"** (foydalanuvchi tasdiqlagan, lekin tokenlar orqali oson almashtiriladi).

| Token | Dark (asosiy) | Light |
|---|---|---|
| `--color-bg` | `#0B1220` | `#F7F8FB` |
| `--color-surface` (kartalar) | `#111A2E` | `#FFFFFF` |
| `--color-surface-2` (hover, code bg) | `#16213A` | `#EEF2F7` |
| `--color-border` | `#1F2A44` | `#DCE3EC` |
| `--color-text` | `#E6EDF7` | `#0B1220` |
| `--color-text-muted` | `#94A3B8` | `#475569` |
| `--color-primary` (bronza-oltin) | `#E0A84F` | `#A86A12` |
| `--color-primary-fg` | `#0B1220` | `#FFFFFF` |
| `--color-secondary` (dengiz ko'ki) | `#38BDF8` | `#0369A1` |
| `--color-risk-passive` | `#22C55E` | `#15803D` |
| `--color-risk-noisy` | `#EAB308` | `#A16207` |
| `--color-risk-attack` | `#EF4444` | `#B91C1C` |
| `--color-focus` | `#38BDF8` | `#0369A1` |

Light qiymatlari oq fonda WCAG AA kontrastga erishish uchun to'qroq qilingan. Har bir matn/fon juftligi **WCAG AA** (oddiy matn ≥ 4.5:1, katta matn va UI ≥ 3:1) — P0 da avtomatik kontrast testi yoziladi.

Tema: default `dark`; `prefers-color-scheme` hurmat qilinadi agar foydalanuvchi tanlamagan bo'lsa; tanlov `settings` va `localStorage` da. `<html data-theme="dark|light">`. FOUC bo'lmasligi uchun tema skripti `<head>` da (CSP hash bilan, §12.3).

### 10.2 Tipografiya

- UI: **Inter** (400, 500, 600), kirill va lotin. Buyruqlar: **JetBrains Mono** (400, 600), ligature'lar **o'chiq** (`font-variant-ligatures: none`, aks holda `--`, `!=` buziladi).
- Shkala (rem): `xs 0.75`, `sm 0.875`, `base 1`, `lg 1.125`, `xl 1.25`, `2xl 1.5`, `3xl 1.875`. Qator balandligi: matn 1.5, kod 1.6.

### 10.3 O'lcham va shakl

- Spacing: 4px shkala (`1=4px … 16=64px`).
- Radius: `--radius-sm 6px` (badge, input), `--radius-md 10px` (tugma, code blok), `--radius-lg 14px` (karta, modal).
- Soya: dark temada soya o'rniga border + `surface` farqi; light temada `0 1px 2px rgb(0 0 0 / .06)`.
- Breakpointlar: `sm 640`, `md 768`, `lg 1024`, `xl 1280`. Kontent maksimal kengligi 1280px.

### 10.4 Komponentlar ro'yxati (`web/src/components/ui`)

`Button` (primary/secondary/ghost/danger; sm/md), `IconButton` (majburiy `aria-label` + tooltip), `Badge`, `RiskBadge`, `TagChip`, `Input`, `Textarea`, `Select`, `Checkbox`, `Radio`, `Switch`, `Tabs`, `Modal` (focus trap, `Esc`), `Drawer`, `Toast` (`aria-live="polite"`), `Tooltip`, `Skeleton`, `EmptyState`, `Pagination`, `CodeBlock` (mono, copy, placeholder highlight), `Kbd`.

Domen komponentlari: `AppShell`, `Sidebar`, `Topbar`, `SearchBox`, `TargetBar`, `LangToggle`, `ThemeToggle`, `SectionCard`, `ToolCard`, `ToolHeader`, `InstallTabs`, `CategoryTabs`, `FilterBar`, `CommandRow`, `CommandInfo`, `CommandList`, `WorkflowSteps`, `ToolIcon`, `DisclaimerModal`, `CommandForm`, `ToolForm`, `IconPicker`.

### 10.5 Accessibility va harakat

- Hamma narsa klaviatura bilan ishlaydi; ko'rinadigan fokus halqasi (`2px solid var(--color-focus)`, offset 2px).
- Ikon tugmalarda `aria-label`; rang hech qachon yagona ma'lumot manbai emas.
- `prefers-reduced-motion: reduce` — barcha animatsiyalar o'chadi.
- Animatsiyalar: 120–200ms, `ease-out`; faqat opacity/transform.

### 10.6 Ikonlar (tool)

Ustuvorlik tartibi:
1. Foydalanuvchi yuklagan ikon (`icon.type=upload`): png/webp/svg, ≤ 256 KB, ≤ 1024×1024. SVG sanitize qilinadi (§12.5). Faqat lokal saqlanadi (`<data-dir>/uploads/icons/<slug>.<ext>`).
2. Simple Icons (`icon.type=simpleicons`, `value` = simple-icons slug): build vaqtida `simple-icons` paketidan barcha SVG'lar Go binary'ga embed qilinadi (`internal/icons`), rang Simple Icons'ning brand rangi yoki `currentColor`. Tool qo'shishda nom bo'yicha avtomatik moslik taklif qilinadi.
3. Letter avatar (`icon.type=letter`): tool nomining birinchi 1–2 harfi, fon rangi `fnv32(slug)` dan 8 ta oldindan belgilangan tokenli rangdan biri, server SVG generatsiya qiladi.

Eslatma: Simple Icons — CC0, lekin brend belgilari egalariga tegishli; README'da shu haqda eslatma.

## 11. Ikki tillilik (i18n)

- Tillar: `uz` (o'zbek lotin, **default**) va `en`.
- **UI satrlari:** `web/src/i18n/uz.json` va `en.json`, kalitlar nuqtali (`command.copy`, `pagination.next`). Ikkala faylda kalitlar to'plami **bir xil bo'lishi MUST** — CI testi tekshiradi. Kodda qattiq yozilgan foydalanuvchi matni taqiqlangan.
- **Kontent** (tool tavsifi, kategoriya, buyruq sarlavhasi va tushuntirishi): har maydonda `uz`/`en` dan **kamida bittasi majburiy**, ikkinchisi ixtiyoriy.
- Tanlangan tilda matn bo'lmasa: boshqa til ko'rsatiladi + `Tarjima kerak`/`Translation needed` badge (`--color-text-muted` fon, kichik).
- UI'da filtr: "Tarjimasi yo'qlar" (contributorlar tarjima qilishi uchun).
- Til tanlovi: topbar toggle, `settings.lang` + `localStorage`, `<html lang>`.
- Sana formatlari: `Intl.DateTimeFormat` (`uz-Latn-UZ`, `en-US`).
- Texnik atamalar (flag, port, payload, subdomain) o'zbekcha matnda ham shunday qoladi; flaglar va buyruqlar hech qachon tarjima qilinmaydi.

## 12. Xavfsizlik

Model: ilova bitta foydalanuvchi uchun, lokal. Asosiy tahdidlar: (a) foydalanuvchi ochgan boshqa veb-sayt lokal serverga so'rov yuborishi (CSRF, DNS rebinding), (b) contributor yoki import qilingan ma'lumotdagi zararli matn (XSS), (c) zararli/xavfli buyruqlar repoga kirib qolishi, (d) maxfiy ma'lumot (target, token) sizib chiqishi, (e) supply chain.

### 12.1 Tarmoq

- Faqat `127.0.0.1:<port>` (Docker istisno, §16.3).
- **Host header tekshiruvi (DNS rebinding himoyasi):** `Host` faqat `127.0.0.1:<port>`, `localhost:<port>`, `[::1]:<port>` bo'lishi mumkin, aks holda `421 Misdirected Request`.
- CORS **o'chiq** (hech qanday `Access-Control-Allow-*` header yo'q).

### 12.2 CSRF

- `GET /api/v1/session` tasodifiy 32 baytli token beradi (server xotirasida, har ishga tushishda yangi).
- Har bir mutatsiya so'rovida `X-ToolBook-CSRF: <token>` header MUST, va `Origin` (bo'lsa) ruxsat etilgan host'lardan biri bo'lishi MUST. `Content-Type` faqat `application/json` yoki `multipart/form-data`. Aks holda `403`.

### 12.3 HTTP header'lar (har bir javobda)

```
Content-Security-Policy: default-src 'none'; script-src 'self' <sha256 hashes>; style-src 'self' 'unsafe-inline';
  img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self';
  frame-ancestors 'none'; object-src 'none'
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
X-Frame-Options: DENY
Permissions-Policy: camera=(), microphone=(), geolocation=(), usb=(), payment=()
Cross-Origin-Opener-Policy: same-origin
Cross-Origin-Resource-Policy: same-origin
Cache-Control: no-store            (API uchun; static uchun hash'li fayllar immutable)
```

Next.js static export HTML ichiga inline `<script>` qo'yadi. Shuning uchun `web/scripts/csp-hashes.mjs` build'dan keyin `web/out/**/*.html` dagi barcha inline skriptlarning `sha256` hash'ini `web/out/csp-hashes.json` ga yozadi; Go har bir HTML fayl uchun shu hash'lar bilan CSP header yasaydi. `'unsafe-inline'` va `'unsafe-eval'` `script-src` da **taqiqlangan**. (`style-src 'unsafe-inline'` faqat Next/Tailwind uchun qoldiriladi; imkon bo'lsa P0'da undan ham voz kechish sinab ko'riladi.)

### 12.4 Matnni tozalash (XSS)

- **Backend (saqlashdan oldin):** barcha matn maydonlari: UTF-8 tekshiruvi, NUL va boshqaruv belgilari olib tashlanadi (buyruqdagi `\n` va `\t` dan tashqari), uzunlik limitlari. Markdown ruxsat etilgan maydonlar (`notes`, workflow `note`) — `bluemonday.StrictPolicy()` bilan HTML teglar olib tashlanadi (markdown matn qoladi).
- **Frontend (ko'rsatishda):** hamma narsa React orqali matn sifatida. `dangerouslySetInnerHTML` **taqiqlangan** (ESLint `react/no-danger` = error). Markdown faqat `react-markdown` bilan, `skipHtml`, ruxsat etilgan elementlar: `p, strong, em, code, pre, ul, ol, li, a`. Havolalar faqat `http(s)`, `rel="noopener noreferrer nofollow"`, `target="_blank"`.
- Importer va API bitta `internal/sanitize` paketidan foydalanadi.

### 12.5 Fayl yuklash

- Ikon: magic bytes bo'yicha tur tekshiruvi (kengaytmaga ishonilmaydi). PNG/WebP qayta kodlanmaydi, lekin o'lcham tekshiriladi. SVG: XML parse qilinadi, faqat oq ro'yxatdagi element/atributlar qoldiriladi (`svg, g, path, circle, rect, ellipse, line, polyline, polygon, defs, linearGradient, radialGradient, stop, title`; `on*` atributlar, `href`/`xlink:href` (ichki `#id` dan tashqari), `style` ichidagi `url(`, `<script>`, `<foreignObject>` olib tashlanadi). Ikonlar `<img>` orqali ko'rsatiladi va `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; sandbox` header bilan beriladi.
- Fayl nomi foydalanuvchidan olinmaydi (server `<slug>.<ext>` qo'yadi) → path traversal yo'q.
- `domains.txt`: faqat matn, §7.2 validatsiya, `<data-dir>/targets/<ulid>.txt` ga yoziladi (`0600`).

### 12.6 Maxfiy ma'lumotlar

- GitHub token faqat OS keyring'da (`go-keyring`); keyring bo'lmasa — `gh auth token` orqali olinadi (agar `gh` o'rnatilgan bo'lsa); DB'da, logda, backup'da **hech qachon**.
- Targetlar, tarix, sevimlilar, sozlamalar `--include-local-only` bo'lmasa backup'ga ham kirmaydi; sync'ga **hech qachon** kirmaydi. Exporter'da buning uchun test bor (§18).

### 12.7 Supply chain

- `go.sum`, `pnpm-lock.yaml` commit qilinadi; CI'da `pnpm install --frozen-lockfile`.
- GitHub Actions faqat commit SHA bilan pin qilinadi; workflow'larda `permissions: contents: read` default.
- Dependabot (gomod, npm, github-actions) haftalik.
- CI: `govulncheck`, `pnpm audit --prod` (high+ da fail), CodeQL (go, javascript), gitleaks.
- Release'da checksum, SBOM (syft), build provenance attestation.

## 13. GitHub'ga kunlik sinxronizatsiya

Maqsad: foydalanuvchi ilovada qo'shgan/o'zgartirgan ma'lumot GitHub'da saqlanib qolsin, lekin `main` ga to'g'ridan-to'g'ri hech narsa tushmasin.

### 13.1 Sozlamalar (Settings → Sync)

- `sync.enabled` (default **off**).
- `sync.repo_path` — diskdagi ToolBook repo clone'i (foydalanuvchi o'zi `git clone` qiladi; egasi uchun asosiy repo, boshqalar uchun o'z fork'i).
- `sync.remote` (default `origin`), `sync.base` (default `main`), `sync.branch` (default `data-sync`).
- `sync.upstream` (default `Yescrypt/ToolBook`) — PR qaysi repoga ochiladi.
- `sync.time` (default `21:00` lokal vaqt).
- Token: §12.6.

### 13.2 Algoritm (`internal/sync`)

1. Agar `dirty` yozuvlar yo'q bo'lsa → "o'zgarish yo'q", tugadi.
2. `repo_path` ni tekshirish: git repo, working tree toza (aks holda xato, hech narsa qilinmaydi).
3. `git fetch <remote> <base>`; `git checkout -B <branch> <remote>/<base>` (agar branch remote'da bor va ochiq PR bo'lsa — `git checkout -B <branch> <remote>/<branch>` va rebase `<remote>/<base>` ga).
4. Exporter `data/tools/*.json` va `data/workflows/*.json` ni yozadi: **core + local + override, tombstone'larsiz**; faqat sync'lanadigan maydonlar; `upload` ikonlar → `simpleicons`/`letter`.
5. `toolbook validate data/` — xato bo'lsa to'xtaydi, xato UI'da ko'rsatiladi.
6. `git add data/` → diff bo'sh bo'lsa tugadi. `git commit -m "data: sync <YYYY-MM-DD> (+N commands, ~M edited, -K removed)"` (author = foydalanuvchining git config'i).
7. `git push <remote> <branch>` (oddiy push; `--force-with-lease` faqat 3-qadamda rebase bo'lgan bo'lsa).
8. GitHub REST API: shu branch uchun ochiq PR bormi tekshiriladi; yo'q bo'lsa `POST /repos/{upstream}/pulls` (`head` = `<owner>:<branch>`, `base` = `main`, draft emas, sarlavha `data: daily sync YYYY-MM-DD`, body'da qo'shilgan/o'zgargan/o'chirilgan ro'yxat va "Generated by ToolBook — built by outis / Yescrypt").
9. Muvaffaqiyatli → yozuvlarda `dirty=0`, `sync_log` ga commit SHA va PR URL.

- Barcha `git` chaqiruvlari `exec.CommandContext("git", args...)` bilan, **shell'siz**, argumentlar oq ro'yxatdagi qiymatlardan; `repo_path` absolyut va mavjud katalog ekanligi tekshiriladi; timeout 2 daqiqa.
- Rejalashtirish: ilova ishlab turganda har kuni `sync.time` da; ilova ishga tushganda oxirgi muvaffaqiyatli sync 24 soatdan eski bo'lsa — 2 daqiqadan keyin. Shuningdek `toolbook sync` CLI (cron/systemd timer/Task Scheduler uchun, README'da misollar).
- Xatolar UI'da Settings → Sync va topbar'da kichik ogohlantirish nuqtasi bilan ko'rsatiladi.

### 13.3 Deterministik eksport (MUST)

- Kalitlar tartibi schema'dagi tartibda (Go struct maydon tartibi), `categories` — `order`, keyin `slug` bo'yicha; `commands` — `id` bo'yicha; massivlar (`tags`, `os`, `targets`) — enum tartibida.
- 2 bo'shliq indent, LF, UTF-8, oxirida bitta `\n`, HTML escape **o'chiq** (`SetEscapeHTML(false)`).
- Bir xil DB holati → bayt-bayt bir xil fayllar (golden test).

## 14. Backup, import/export, cheat-sheet, ommaviy JSON import

- **Backup** (`/export/backup`, `toolbook export --out`): zip ichida `manifest.json` (`{ app_version, schema_version, created, includes_local_only }`), `data/tools/*.json`, `data/workflows/*.json`, `icons/` (yuklangan ikonlar), ixtiyoriy `local/{favorites,history,targets,settings}.json` (faqat "local-only ma'lumotni ham qo'shish" belgilansa, UI'da ogohlantirish bilan).
- **Import:** avval dry-run preview: qancha qo'shiladi/yangilanadi/dublikat/xato. Keyin tasdiq. Zip-slip himoyasi (yo'llar `data/`, `icons/`, `local/` dan tashqariga chiqmaydi), maksimal ochilgan hajm 1 GB, maksimal fayllar soni 100 000. Har bir fayl validator'dan o'tadi.
- **Markdown cheat-sheet:** tool yoki kategoriya bo'yicha, tanlangan tilda: sarlavha, har buyruq uchun `### title`, kod bloki, summary, flaglar jadvali. Placeholder'lar to'ldirilmagan holda (targetlar sizmasligi uchun). Fayl nomi `toolbook-<tool>-<lang>.md`.
- **PDF:** alohida kutubxona yo'q; `/tool?...&print=1` print-friendly ko'rinish (`@media print` uslublari, sidebar/tugmalarsiz, oq fon) va "PDF sifatida saqlash" tugmasi `window.print()` chaqiradi.

### 14.1 Ommaviy JSON import (bulk import) — buyruqlarni bittalab emas, to'plab kiritish

**Muammo:** rasm, PDF yoki cheat-sheet'dagi 20–500 ta buyruqni formadan bittalab kiritish juda sekin. **Yechim:** foydalanuvchi bitta JSON'ni (qo'lda yozilgan yoki AI generatsiya qilgan) joylashtiradi yoki fayl sifatida yuklaydi; ToolBook uni avtomatik tuzatadi, formatlaydi, tekshiradi, jadvalda ko'rsatadi va bitta tugma bilan saqlaydi.

**Ikkala usul ham bor (MUST):** (a) **bittalab** — §9.5 forma orqali bitta buyruq qo'shish/tahrirlash (tez, kichik o'zgarishlar uchun); (b) **ommaviy** — shu bo'limdagi JSON import (ko'p buyruq uchun). "➕ Qo'shish" tugmasi menyu ochadi: "Bitta buyruq" / "JSON import (ko'p buyruq)". Ikkalasi bir xil validator, dublikat tekshiruvi va saqlash kodidan foydalanadi. Bitta buyruq formasida ham "JSON'dan to'ldirish" kichik tugmasi bor: bitta buyruq JSON'ini joylashtirsa, forma maydonlari to'ladi.

Oqim (`/import` sahifasi, topbar'dagi "➕ Qo'shish" menyusida **"JSON import"**):

```
[1. Kiritish]  →  [2. Tuzatish + formatlash]  →  [3. Tekshirish (preview jadval)]  →  [4. Saqlash]
 paste / .json      tolerant parser, auto-fix       ✓ / 🔧 / ⚠ / ✗ har qator          bitta tranzaksiya
 drag&drop          pretty-print, saralash          tahrirlash, belgilash              hisobot
```

#### 14.1.1 Qabul qilinadigan formatlar (`schema/import.v1.json`)

Importer quyidagi uch shakldan istalganini taniydi (avtomatik aniqlanadi):

1. **To'liq tool fayli** — §6.3 formati (`tool` + `categories` + `commands`). `id` bo'lmagan buyruqlarga server yangi ULID beradi.
2. **Import bundle** (asosiy, AI uchun tavsiya etilgan format):
   ```json
   {
     "toolbook_import": 1,
     "tool": "wireshark",
     "tool_info": { "name": "Wireshark", "section": "scanning", "description": { "uz": "…", "en": "…" } },
     "categories": [ { "slug": "ip-filters", "name": { "uz": "IP filtrlar", "en": "IP filters" } } ],
     "commands": [
       {
         "category": "ip-filters",
         "title": { "uz": "…", "en": "…" },
         "command": "ip.addr == {{IP}}",
         "explanation": { "uz": { "summary": "…", "example": "ip.addr == 10.0.0.1" }, "en": { "summary": "…" } },
         "targets": ["ip"], "tags": ["beginner"], "risk": "passive"
       }
     ]
   }
   ```
   `tool_info` faqat tool hali mavjud bo'lmasa kerak. `categories` ixtiyoriy: buyruqdagi noma'lum kategoriya slug'i "yangi kategoriya" sifatida taklif qilinadi.
3. **Yalang'och massiv** — `[ {command…}, {command…} ]`. Tool va default kategoriya UI'da (yoki CLI flaglarida) tanlanadi.

Buyruq ichida faqat `command` majburiy. Qolganlari ixtiyoriy va default'ga ega: `category` → tanlangan default, `risk` → tanlangan default (UI'da majburiy tanlanadi, default `noisy` emas — foydalanuvchi o'zi belgilaydi), `tags`/`targets` → `[]` (targets placeholder'lardan avtomatik aniqlanadi: `{{IP}}` → `ip`, `{{DOMAIN}}` → `domain` …), `title` → bo'sh bo'lsa `explanation.*.summary` ning birinchi 80 belgisi. `id`, `created`, `updated`, `author` ni server qo'yadi (author = Settings'dagi ism).

Limitlar: kiritilgan matn ≤ 5 MB, bitta importda ≤ 5000 buyruq.

#### 14.1.2 Avtomatik tuzatish (auto-repair) — `internal/importer/repair`

Oddiy `json.Unmarshal` xato bersa, **tolerant parser** ishlaydi. Har bir tuzatish yozib boriladi va foydalanuvchiga ko'rsatiladi (qator:ustun + nima qilindi). Tuzatishlar tartibi:

| # | Muammo | Tuzatish |
|---|---|---|
| 1 | BOM, `\r\n`, nazorat belgilari | olib tashlanadi / `\n` |
| 2 | Markdown kod bloki (```` ```json … ``` ````), JSON'dan oldin/keyin matn (AI javoblari) | birinchi `{`/`[` dan mos yopilishgacha bo'lgan qism ajratib olinadi |
| 3 | `//` va `/* */` izohlar | olib tashlanadi (satr ichidagilarga tegilmaydi) |
| 4 | "Aqlli" qo'shtirnoqlar `“ ” „ ‘ ’` (struktura qismida) | `"` / `'` |
| 5 | Bitta qo'shtirnoqli satrlar `'abc'` | `"abc"` (ichidagi `"` escape qilinadi) |
| 6 | Qo'shtirnoqsiz kalitlar `{command: "…"}` | `{"command": "…"}` |
| 7 | Ortiqcha vergul `[1,2,]`, `{"a":1,}` | olib tashlanadi |
| 8 | Tushib qolgan vergul `} {`, `" "` (qatorlar orasida) | `},{` / `","` |
| 9 | Ketma-ket ob'ektlar massivsiz (`{…}{…}` yoki har qatorda bitta — JSON Lines) | `[ {…}, {…} ]` ga o'raladi |
| 10 | **Qavslar balansi**: yopilmagan `{` `[` yoki ortiqcha `}` `]` | stack bilan tekshiriladi: ortiqcha yopuvchi olib tashlanadi; yetishmagan yopuvchi eng mantiqiy joyga (keyingi ob'ekt boshlanishidan oldin yoki oxirga) qo'yiladi |
| 11 | Satr ichidagi escape qilinmagan `"` yoki haqiqiy yangi qator | `\"` / `\n` |
| 12 | `True/False/None/NaN` | `true/false/null`, `NaN` → xato |

Qoidalar:
- Repair faqat **sintaksisni** tuzatadi, ma'noni taxmin qilmaydi. Agar bitta joyda bir nechta tuzatish varianti bo'lsa yoki 50 tadan ortiq tuzatish kerak bo'lsa — to'xtaydi va xato joyini ko'rsatadi (qator:ustun, atrofidagi 3 qator, `^` ko'rsatkich).
- Repair natijasi har doim qayta `json.Unmarshal` dan o'tadi. Repair'dan keyin ham parse bo'lmasa — aniq xato xabari.
- Repair Go'da (backend). Frontend xuddi shu endpoint'ni chaqiradi (`/import/parse`), bir xil mantiqni ikki joyda yozmaslik uchun.
- Testlar: `internal/importer/repair/testdata/` da har bir # uchun `in.txt` → `out.json` + kutilgan tuzatishlar ro'yxati (golden).

#### 14.1.3 Normalizatsiya (ma'no darajasida auto-fix)

Parse'dan keyin har bir buyruq normalizatsiya qilinadi; har bir o'zgarish qator holatini `🔧 fixed` qiladi va sababi ko'rsatiladi:

| Kiritilgan | Natija |
|---|---|
| Kalitlar boshqacha: `cmd`, `syntax`, `filter` / `desc`, `description` / `name` | `command` / `explanation.<lang>.summary` / `title` (alias jadvali `internal/importer/aliases.go`) |
| Til ko'rsatilmagan oddiy satr: `"title": "Show TCP"` | tilni aniqlash (lotin o'zbek belgilari `o'`, `g'`, `sh`, `ch` chastotasi + lug'at) → `{ "en": "Show TCP" }`; aniqlanmasa — UI'da tanlanadi |
| `risk`: `low`, `safe`, `info` / `medium`, `active` / `high`, `exploit`, `dangerous` | `passive` / `noisy` / `attack` |
| Teglar katta harf / sinonim: `Beginner`, `easy`, `quiet` | `beginner`, `beginner`, `stealth`; noma'lum teg — olib tashlanadi + ogohlantirish |
| Placeholder variantlari: `{IP}`, `<IP>`, `$IP`, `[ip]`, `{{ ip }}`, `<target>`, `TARGET_IP` | `{{IP}}`; `<domain>`/`example.com`-ga o'xshash → `{{DOMAIN}}` (faqat buyruq maydonida va faqat aniq moslikda) |
| Real IP/domen misollarda (`8.8.8.8`, `cnn.com`, `www.abc.com`) | buyruqda → mos placeholder'ga (`{{IP}}`, `{{DOMAIN}}`); misollarda → `10.0.0.1` / `example.com`. Har biri alohida ko'rsatiladi, foydalanuvchi bekor qilishi mumkin |
| Bo'shliqlar, `$ ` prompt prefiksi, satr boshidagi `• - *` belgilar | olib tashlanadi |
| `targets` yo'q | placeholder'lardan aniqlanadi |
| Kategoriya nomi slug emas: `"IP Filters"` | slug `ip-filters` + nom `{ en: "IP Filters" }` |

#### 14.1.4 Formatlash va tartiblash

- **"Formatlash" tugmasi** (editor'da): repair + normalizatsiya natijasini chiroyli JSON qilib qaytaradi — 2 bo'shliq indent, kalitlar §6.3 tartibida, buyruqlar kategoriya `order` → kiritilgan tartib bo'yicha. Editor matni shu natija bilan almashtiriladi (Undo bilan qaytarish mumkin).
- Editor: mono shrift, qator raqamlari, xato qatorlari qizil chiziq bilan, qavslar juftligini ajratib ko'rsatish (oddiy textarea + overlay; og'ir kod-editor kutubxonasi qo'shilmaydi).
- **"Yuklab olish"**: tuzatilgan JSON'ni `.json` fayl sifatida saqlash (contributor uni to'g'ridan-to'g'ri PR'ga qo'yishi mumkin).

#### 14.1.5 Preview jadval va saqlash

Har bir buyruq bitta qator: `#`, holat, kategoriya, sarlavha, buyruq (mono, qisqartirilgan), risk, teglar, "sabablar" (ochiladigan).

| Holat | Ma'nosi | Default amal |
|---|---|---|
| ✓ `valid` | o'zgarishsiz o'tdi | saqlanadi |
| 🔧 `fixed` | avtomatik tuzatildi (sabablar ro'yxati) | saqlanadi |
| ⚠ `duplicate` | bazada (`norm_hash`) yoki shu importning o'zida bor; mavjud buyruqqa havola | o'tkazib yuboriladi; tanlov: o'tkazib yuborish / ustidan yozish / baribir qo'shish (faqat near-duplicate uchun) |
| ⚠ `warning` | near-duplicate, tarjima yo'q, noma'lum teg olib tashlandi | saqlanadi |
| ✗ `error` | validator xatosi (§15.3: `E_FORBIDDEN`, `E_SECRET`, `E_PLACEHOLDER`, …) | saqlanmaydi; qatorni joyida tahrirlash mumkin |

- Yuqorida xulosa: "120 ta: 98 ✓ · 15 🔧 · 4 ⚠ · 3 ✗".
- Filtr (holat bo'yicha), har qatorni belgilash/olib tashlash, inline tahrirlash (o'zgarishdan keyin shu qator qayta tekshiriladi).
- Ommaviy amallar: tanlanganlarga kategoriya / risk / teg berish.
- **Saqlash** — bitta SQLite tranzaksiyasi; yangi kategoriyalar ham yaratiladi; yozuvlar `source=local`, `dirty=1` (keyingi sync'da GitHub'ga ketadi). Natija: "112 ta qo'shildi, 5 ta o'tkazildi, 3 ta xato" + "Tool sahifasiga o'tish".
- Import qilingan matn va preview faqat xotirada/sessiyada; serverda vaqtinchalik fayl qolmaydi.

#### 14.1.6 AI uchun tayyor prompt

Rasm, PDF yoki saytdagi cheat-sheet'ni JSON'ga aylantirishning eng tez yo'li — AI. Shuning uchun `/import` sahifasida **"AI prompt"** paneli bor:

- Tool tanlanadi (yoki yangi tool nomi yoziladi) → ToolBook tayyor promptni generatsiya qiladi: unga tool slug'i, **mavjud kategoriyalar ro'yxati**, ruxsat etilgan section/teg/risk/placeholder/target qiymatlari, xavfsizlik qoidalari (real IP/domen/token yo'q) va §14.1.1 bundle formati namunasi bilan avtomatik qo'shiladi.
- Til: `uz` / `en` (prompt matni tili; natijada ikkala tilda tavsif so'raladi).
- **"Nusxalash"** tugmasi. Foydalanuvchi promptni + rasm/PDF'ni istalgan AI'ga (Claude, ChatGPT, Gemini …) beradi, javobni `/import` ga joylaydi — qolganini repair + preview hal qiladi.
- Prompt shabloni repoda: `docs/AI_IMPORT_PROMPT.md` (uz + en, qo'lda ishlatish uchun ham). Backend shabloni `internal/importer/aiprompt.tmpl` (Go `text/template`), `docs/` dagi fayl bilan bir xil matn — CI ular mosligini tekshiradi.
- ToolBook o'zi hech qanday AI API'ga murojaat qilmaydi (§2 telemetriya yo'q tamoyili). Hammasi copy/paste orqali.

#### 14.1.7 API va CLI

| Metod | Yo'l | Vazifa |
|---|---|---|
| POST | `/api/v1/import/parse` | `{ text, tool?, default_category?, default_risk? }` → `{ format, repaired_text, fixes[], items[{ index, status, command, reasons[], duplicate_of? }], summary }`. Hech narsa saqlamaydi. |
| POST | `/api/v1/import/format` | `{ text }` → `{ formatted_text, fixes[] }` (faqat repair + pretty-print) |
| POST | `/api/v1/import/commit` | `{ tool, items[] (preview'dan tanlanganlar, tahrirlangan holda), on_duplicate: "skip"\|"overwrite" }` → `{ added, overwritten, skipped, errors[] }`. Server **qayta** to'liq validatsiya qiladi (frontend'ga ishonmaydi). |
| GET | `/api/v1/import/ai-prompt?tool=&lang=` | generatsiya qilingan prompt matni |

CLI (contributor va skriptlar uchun):

```
toolbook import-json FILE.json [--tool SLUG] [--category SLUG] [--risk passive|noisy|attack] [--dry-run] [--fix-only --out FIXED.json]
```
`--fix-only` faqat repair + format qilib faylga yozadi (bazaga tegmaydi) — PR tayyorlash uchun qulay. `--dry-run` preview'ni jadval ko'rinishida terminalga chiqaradi.

#### 14.1.8 Xavfsizlik

- Kiritilgan matn faqat ma'lumot: hech qachon bajarilmaydi, `eval` qilinmaydi; repair o'zi yozilgan parser (regex bilan butun faylni "tuzatish" emas), kirish hajmi va chuqurlik (≤ 64 daraja) cheklangan — ReDoS/stack overflow yo'q.
- Barcha maydonlar odatdagi yo'l bilan sanitize va validatsiya qilinadi (§12.4, §15.3). Import validator'ni chetlab o'tmaydi.
- `/import/*` endpointlari CSRF himoyasida (§12.2), body limiti 5 MB.

## 15. Hissa qo'shish (contribution) va CI

### 15.1 Jarayon

1. Contributor fork qiladi, branch ochadi, `data/tools/<tool>.json` ni tahrirlaydi (yoki ToolBook'da qo'shib, `toolbook export --data-repo .` qiladi).
2. Lokal tekshiruv: `toolbook validate data/` (yoki `make validate`).
3. PR ochadi — PR template to'ldiriladi (checklist: ruxsatli foydalanish, example.com ishlatilgan, tushuntirish bor, dublikat emas).
4. CI (`data-validate.yml`) avtomatik tekshiradi; xatolar PR'da annotation sifatida.
5. CODEOWNERS (`* @Yescrypt`) review qiladi, **egasi qo'lda merge qiladi**.

### 15.2 Branch protection (egasi GitHub sozlamalarida qo'lda yoqadi; README/CONTRIBUTING'da yozilgan)

- `main`: PR majburiy, 1 ta approve (Code Owner), required status checks (`ci`, `data-validate`), eski approve'lar yangi commit'da bekor bo'ladi, force push va o'chirish taqiqlangan, linear history.
- Fork PR'lar uchun Actions "Require approval for first-time contributors".

### 15.3 `toolbook validate` qoidalari (CI va ilova bir xil kod)

Har bir xato: `fayl:JSON-pointer: kod: xabar`. Kodlar:

| Kod | Tekshiruv | Daraja |
|---|---|---|
| `E_SCHEMA` | JSON Schema mosligi | error |
| `E_SLUG_FILE` | `tool.slug` ≠ fayl nomi | error |
| `E_SECTION` | noma'lum section | error |
| `E_CATEGORY` | buyruq kategoriyasi mavjud emas / kategoriya dublikat | error |
| `E_ID` | ULID noto'g'ri yoki global dublikat | error |
| `E_ID_CHANGED` | PR'da mavjud buyruq ID'si o'zgargan (base bilan solishtirish) | error |
| `E_DUPLICATE` | bir tool ichida bir xil `norm_hash` | error |
| `W_NEAR_DUPLICATE` | token-saralangan hash bir xil | warning |
| `E_DESCRIPTION` | sarlavha yoki `summary` ikkala tilda ham yo'q | error |
| `W_TRANSLATION` | bitta til yo'q | info |
| `E_PLACEHOLDER` | noma'lum placeholder | error |
| `E_REAL_IP` | ruxsat etilmagan IP (quyida) | error |
| `E_REAL_DOMAIN` | ruxsat etilmagan domen (quyida) | error |
| `E_SECRET` | token/kalit pattern (quyida) | error |
| `E_FORBIDDEN` | `ci/forbidden-patterns.txt` dagi pattern | error |
| `E_HTML` | matnda HTML teg / `javascript:` | error |
| `E_LENGTH` | uzunlik limiti | error |
| `W_FILE_SIZE` | fayl > 20 MB | warning |
| `E_WORKFLOW_REF` | workflow qadami mavjud bo'lmagan buyruqqa havola | error |
| `E_DUP_KEY` | bitta ob'ektda takrorlangan kalit (§6.9.1) | error |
| `E_UNKNOWN_KEY` | noma'lum kalit, tuzatish taklifi bilan (§6.9.1) | error |
| `E_EXTRA_FIELD` | `x_*` maydon limiti yoki HTML | error |
| `W_UNKNOWN_PLACEHOLDER` | registrda yo'q `{{UPPER}}` (§6.9.4) | warning |
| `E_REGISTRY` | registr buzilgan / ishlatilayotgan placeholder o'chirilgan / noma'lum validator | error |
| `E_SCHEMA_FUTURE` | `schema_version` ilova bilganidan katta (§6.9.7) | error |
| `W_DEPRECATED_NO_REPLACEMENT` | `deprecated` da `replaced_by` ham `note` ham yo'q | warning |

**IP qoidasi:** buyruq, misol va eslatmalarda faqat: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `127.0.0.0/8`, `0.0.0.0`, RFC 5737 (`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`), IPv6 `::1`, `fe80::/10`, `2001:db8::/32`. Tavsiya etilgan misol: `10.0.0.1`. Versiya raqamlari (`1.2.3`) IP deb hisoblanmasligi uchun faqat to'liq 4 oktetli va so'z chegarasidagi qiymatlar tekshiriladi.

**Domen qoidasi:** misollarda faqat `example.com`, `example.org`, `example.net`, ularning subdomenlari, `*.test`, `*.local`, `localhost`, placeholder'lar; hamda `ci/allowed-domains.txt` dagilar (install va yuklab olish uchun: `github.com`, `raw.githubusercontent.com`, `objects.githubusercontent.com`, `go.dev`, `proxy.golang.org`, `pypi.org`, `crates.io`, `npmjs.com`, `nmap.org`, `portswigger.net`, `projectdiscovery.io` va h.k.) va tool'ning o'z `homepage`/`repo` domeni.

**Secret qoidasi:** AWS (`AKIA[0-9A-Z]{16}`), GitHub (`gh[pousr]_[A-Za-z0-9]{36,}`, `github_pat_`), Slack (`xox[baprs]-`), Google API (`AIza[0-9A-Za-z_-]{35}`), JWT (`eyJ[\w-]+\.[\w-]+\.[\w-]+`), private key (`-----BEGIN .*PRIVATE KEY-----`), `Bearer [A-Za-z0-9._-]{20,}`, umumiy yuqori entropiyali 32+ belgili satrlar (warning). Placeholder `{{TOKEN}}` kabi narsalar emas — misollarda `<TOKEN>` ishlatiladi. Qo'shimcha: CI'da gitleaks.

**Taqiqlangan patternlar** (`ci/forbidden-patterns.txt`, regex, har biri izoh bilan): `rm\s+-rf\s+/(\s|$)`, `rm\s+-rf\s+~`, fork bomb `:\(\)\s*\{`, `mkfs\.`, `dd\s+.*of=/dev/(sd|nvme|hd)`, `>\s*/dev/sd`, `chmod\s+-R\s+777\s+/(\s|$)`, ruxsat etilmagan domendan `curl|wget ... | (sudo )?(ba|z)?sh`, `base64\s+-d.*\|\s*(ba)?sh`, ransomware/wiper xarakteridagi buyruqlar, real kompaniya/shaxsga qaratilgan buyruqlar. Bunday holatda xato xabari: "Bu buyruq xavfli yoki zararli deb belgilangan; agar o'quv maqsadida kerak bo'lsa, issue oching."

### 15.4 Sifat qoidalari (review va CONTRIBUTING'da)

- Har buyruq amaliy, ishlaydigan va tool'ning joriy versiyasiga mos bo'lsin.
- Bir xil buyruqning faqat port yoki thread raqami bilan farq qiladigan nusxalari qo'shilmaydi — buning uchun placeholder bor.
- Tushuntirish o'z so'zlari bilan (man sahifadan ko'chirma emas), har bir muhim flag izohlangan.
- Risk darajasi halol belgilangan.

### 15.5 Repo hujjatlari (P8 da yaratiladi)

`CONTRIBUTING.md` (uz + en, jarayon, format, lokal tekshiruv, sifat qoidalari), `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), `SECURITY.md` (zaiflikni yopiq xabar qilish: GitHub Security Advisories, 90 kun), `.github/CODEOWNERS` (`* @Yescrypt`), `PULL_REQUEST_TEMPLATE.md`, issue formalar (bug, command-request, tool-request), `config.yml` (blank issue o'chiq).

### 15.6 CI workflow'lari

| Fayl | Trigger | Ishlar |
|---|---|---|
| `ci.yml` | PR, push main | Go: `gofmt -l` bo'sh, `go vet`, `golangci-lint`, `go test -race ./...`, `govulncheck`. Web: `pnpm install --frozen-lockfile`, `lint`, `typecheck`, `test`, `build`, CSP hash skripti. `scripts/check-headers.sh`. i18n kalitlar tengligi. Binary build (embed bilan). |
| `data-validate.yml` | PR (`data/**`, `schema/**`, `ci/**`) | `go run ./cmd/toolbook validate data/ --base origin/main`, natijani PR annotation'ga; gitleaks. |
| `codeql.yml` | haftalik + PR | CodeQL go, javascript-typescript. |
| `release.yml` | `v*` tag | GoReleaser, SBOM, checksums, attestation, GitHub Release. |

## 16. Build va release

### 16.1 Makefile maqsadlari

`make dev` (Go server `--data-dir-repo .` + `pnpm dev` proxy bilan), `make web` (`pnpm build` + csp-hashes), `make build` (web → embed → `go build -trimpath -ldflags "-s -w -X version…"`), `make test`, `make lint`, `make validate`, `make release-snapshot`.

Dev rejimda Next dev server `:3000` da, `/api` so'rovlari Go `:7777` ga proxy qilinadi (`next.config` `rewrites` faqat dev uchun; static export'da ishlatilmaydi).

### 16.2 Release

GoReleaser: `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`, `windows/amd64`; arxivlar `tar.gz`/`zip`, `checksums.txt`, SBOM. CGO o'chiq. Release notes CHANGELOG'dan. Versiya SemVer, `v0.x` P10 gacha.

### 16.3 Docker (MAY)

Distroless/static `nonroot` image, `TOOLBOOK_IN_DOCKER=1` (faqat shunda `0.0.0.0`), volume `/data`. README'da **faqat** `docker run -p 127.0.0.1:7777:7777 -v toolbook:/data ghcr.io/yescrypt/toolbook` ko'rsatiladi. Docker'da Host header tekshiruvi saqlanadi.

## 17. Unumdorlik talablari

O'lchov: o'rta noutbuk (4 yadro, 8 GB RAM, SSD), 1 000 000 buyruq, 600 tool.

| Ko'rsatkich | Maqsad |
|---|---|
| Tool sahifasi API (100 qator) p95 | < 30 ms |
| Global FTS qidiruv p95 | < 80 ms |
| Sovuq ishga tushish (DB tayyor) | < 1 s |
| Birinchi import 1M buyruq | < 90 s (progress bar UI'da) |
| Binary hajmi (seed data'siz) | < 40 MB |
| RAM (idle / qidiruvda) | < 120 MB / < 250 MB |
| Frontend JS (gzip, birinchi sahifa) | < 250 KB |
| Lighthouse (lokal) Performance / Accessibility | ≥ 90 / ≥ 95 |

- 100 qatorli ro'yxat virtualization'siz silliq render bo'lishi kerak (CommandRow `memo`, Info panel lazy).
- Benchmark: `internal/store/bench_test.go` 1M sintetik buyruq generatsiya qiladi (repoga commit qilinmaydi) va yuqoridagi so'rovlarni o'lchaydi.

## 18. Testlash

- **Go unit:** `placeholder` (validatsiya + umumiy vektorlar), `sanitize` (XSS vektorlari, SVG), `validate` (har bir xato kodi uchun kamida bitta ijobiy va salbiy test, `testdata/`), `exporter` (golden fayllar, determinizm, **targets/history/favorites/settings/token hech qachon chiqmasligi**), `importer` (core/local/override birlashuvi, tombstone), `store` (pagination, dublikat, FTS), `sync` (fake git repo `t.TempDir()` da, GitHub API `httptest` bilan), `server` (Host header, CSRF, CSP header, body limitlari).
- **API:** `httptest` bilan har endpoint uchun happy-path + validatsiya xatosi.
- **Frontend unit (vitest):** `placeholders.ts` (Go bilan bir xil vektorlar), `Pagination` (sahifa raqamlari logikasi), `CommandRow` (Info toggle, Copy, tarjima badge), i18n kalitlar tengligi.
- **E2E (Playwright, Chromium):** birinchi ochilish disclaimer → nmap sahifasi → target kiritish → Copy → clipboard tekshiruvi; pagination 1→2→orqaga; buyruq qo'shish → dublikat xatosi; til va tema almashish; `/` shortcut. `--trace off` bilan.
- **Accessibility:** `@axe-core/playwright` asosiy sahifalarda, jiddiy xato = fail.
- Coverage maqsadi: `internal/` ≥ 80%, `validate`, `sanitize`, `placeholder` ≥ 95%.

## 19. Mualliflik (authorship)

Quyidagi joylarda **"built by outis / Yescrypt"** bo'lishi MUST, va CI (`scripts/check-headers.sh`) tekshiradi:

1. `README.md` — "Author" bo'limi va pastki qism.
2. `LICENSE` — `Copyright (c) 2026 outis (Yescrypt)`.
3. Sayt footer'i va `/about` sahifasi.
4. `toolbook --version` va `toolbook serve` ishga tushgandagi banner.
5. Har bir manba fayl boshida header (Go, TS/TSX, CSS, shell, SQL, YAML):
   ```go
   // ToolBook — https://github.com/Yescrypt/ToolBook
   // Copyright (c) 2026 outis (Yescrypt). MIT License.
   ```
   (`#`, `/* */`, `<!-- -->`, `--` fayl turiga qarab.) JSON fayllar bundan mustasno.
6. Sync PR body'si va eksport qilingan cheat-sheet pastida: "Generated by ToolBook — built by outis / Yescrypt".
7. HTML `<meta name="author" content="outis / Yescrypt">`.

## 20. Bosqichlar va qabul mezonlari

Har bir bosqich = alohida branch + PR. Bosqich tugashi uchun: barcha qabul mezonlari bajarilgan, CI yashil, Opus review qilgan (PROMPT.md).

### P0 — Scaffold, xavfsizlik bazasi, design system
- Repo tuzilishi (§5), Go modul, Next.js + Tailwind v4 + TS strict, pnpm, Makefile, ESLint/Prettier/golangci-lint, `ci.yml`, `check-headers.sh`, LICENSE, README skeleti.
- Go server: loopback bind, Host header tekshiruvi, CSRF, barcha header'lar, CSP hash pipeline, static embed, `/api/v1/health`, `/session`, `--version`.
- Design system: `tokens.css` (dark + light), fontlar lokal, barcha `ui/` komponentlari, AppShell, tema/til toggle, `/about`, DisclaimerModal, kontrast testi, `/dev/ui` (faqat dev build'da) komponentlar ko'rgazmasi.
- **Qabul:** `make build` bitta binary beradi; `curl -H 'Host: evil.com' 127.0.0.1:7777/` → 421; CSRF'siz POST → 403; brauzer konsolida CSP xatosi yo'q; `0.0.0.0` ga bog'lanib bo'lmaydi; ikkala temada AA kontrast testlari o'tadi.

### P1 — Ma'lumot modeli, validator, importer
- `schema/*.json`, `data/registry.json` va uning schema'si, kalit-qiymat qoidalari (§6.9: takroriy kalit, noma'lum kalit + taklif, `x_*` round-trip, `kind`, `literal_braces`, versiya maydonlari), `internal/model`, migratsiyalar, `validate` (§15.3 barcha kodlar), `sanitize`, `importer`, `exporter` (deterministik), `toolbook validate/new-id`, 3 ta namunaviy tool (nmap, ffuf, git) har birida 20+ sifatli buyruq.
- **Qabul:** validator barcha xato kodlarini testdata'da ushlaydi; import → export → bayt-bayt bir xil; dublikat DB'ga tushmaydi.

### P2 — Core API
- §8.4 dagi barcha o'qish endpointlari + tool/category/command CRUD, check-duplicate, search (FTS5), favorites, history.
- **Qabul:** API testlari; 1M benchmark §17 maqsadlariga mos.

### P3 — UI asosiy oqim
- Dashboard, section, tool sahifasi, CategoryTabs, FilterBar, CommandRow + Info + Copy, Pagination, global qidiruv, klaviatura shortcutlari, loading/empty/error holatlari, responsive.
- **Qabul:** E2E: ko'rish, Info, Copy, pagination, `/`; axe jiddiy xatosiz.

### P4 — Targetlar va placeholder'lar
- `/targets`, TargetBar, `domains.txt` yuklash, to'ldirish, highlight, moslik filtri va saralash, settings default'lari.
- **Qabul:** umumiy vektorlar Go va TS'da o'tadi; injection urinishlari rad etiladi; to'ldirilmagan placeholder ogohlantirishi.

### P5 — Qo'shish/tahrirlash, ikonlar, i18n
- CommandForm, ToolForm, IconPicker (upload/Simple Icons/letter), override/tombstone UI, "Upstream'da yangilangan", tarjima badge'lari va filtr, to'liq uz/en UI.
- **Ommaviy JSON import (§14.1):** `/import` sahifasi, repair, normalizatsiya, formatlash, preview jadval, commit, AI prompt paneli, `toolbook import-json`, `schema/import.v1.json`, `docs/AI_IMPORT_PROMPT.md`.
- **Qabul:** yangi buyruq qayta ishga tushirishdan keyin saqlanib qoladi; SVG XSS vektorlari zararsizlanadi; i18n kalitlar tengligi testi; repair golden testlari (§14.1.2 jadvalining har bir qatori) o'tadi; `data/tools/wireshark.json` ni qasddan buzilgan (qavs/vergul tushirilgan, aqlli qo'shtirnoq, real IP) holda import qilish uni to'liq tiklaydi va preview to'g'ri holatlarni ko'rsatadi; 5000 buyruqli import < 5 s.

### P6 — Workflow, sevimlilar, tarix, backup, cheat-sheet
- Workflow ko'rish/yaratish, `/favorites`, `/history`, backup/restore (dry-run), Markdown cheat-sheet, print/PDF ko'rinishi.
- **Qabul:** backup → yangi data-dir'ga import → bir xil holat; zip-slip testi; cheat-sheet'da target yo'q.

### P7 — GitHub sync
- Settings → Sync, keyring, algoritm §13.2, rejalashtiruvchi, `toolbook sync`, status UI.
- **Qabul:** fake remote bilan to'liq test; `main` ga hech qachon push qilinmaydi (test); eksportda faqat ruxsat etilgan maydonlar.

### P8 — Contribution infratuzilmasi
- `data-validate.yml`, `codeql.yml`, gitleaks, dependabot, CODEOWNERS, CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, PR/issue template'lar, README to'liq (uz + en, o'rnatish, disclaimer, screenshotlar).
- **Qabul:** ataylab buzilgan data bilan test PR har bir xato kodini annotation sifatida ko'rsatadi.

### P9 — Seed data
- Kamida 30 tool (§20.1), har birida kamida 50 ta sifatli, ikki tilli (kamida uz) buyruq; 5+ workflow.
- **Qabul:** `toolbook validate` toza; Opus tasodifiy 10% namunani qo'lda tekshirgan.

### P10 — Release v1.0.0
- GoReleaser, Docker (ixtiyoriy), CHANGELOG, release notes, o'rnatish yo'riqnomasi (Linux/macOS/Windows), systemd/cron/Task Scheduler sync misollari.

### 20.1 Seed tool'lar (P9 boshlang'ich ro'yxati)

- **recon:** subfinder, amass, assetfinder, dnsx, whois/dig (`dns-basics`), theHarvester, waybackurls, gau, katana
- **scanning:** nmap, masscan, rustscan, naabu, httpx, wireshark/tshark (display filtrlar — namuna fayl `data/tools/wireshark.json` allaqachon bor)
- **web:** ffuf, gobuster, feroxbuster, dirsearch, nikto, whatweb, wpscan, sqlmap, burp-cli-tips (`curl` bilan)
- **exploitation:** metasploit (msfconsole, msfvenom), hydra, john, hashcat, netcat, impacket, linpeas/winpeas
- **bugbounty:** nuclei, dalfox, arjun, gf + qsreplace, interactsh-client
- **basic:** linux-basics, git, docker, curl, jq, tmux, ssh
- **wordlists:** seclists, assetnote-wordlists, payloads (xss, sqli, ssti namunalari)

## 21. Doiradan tashqari (out of scope)

- Buyruqlarni ilovadan ishga tushirish, terminal emulyator, natijalarni tahlil qilish.
- Ko'p foydalanuvchi, login, bulutli hosting, LAN'da ochish.
- Mobil ilova (lekin veb UI mobil brauzerda ishlaydi).
- AI orqali buyruq generatsiya qilish ilova ichida.
- Wordlist fayllarining o'zini saqlash/tarqatish.

---

*ToolBook — built by outis / Yescrypt. MIT License.*
