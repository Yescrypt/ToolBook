<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.
-->

# ToolBook'ga hissa qo'shish

**O'zbekcha** · [English](CONTRIBUTING.md)

Hissa qo'shishni o'ylaganingiz uchun rahmat! ToolBook'ning data qismi (tool'lar, buyruqlar,
workflow'lar) `data/tools/*.json` va `data/workflows/*.json` fayllarida saqlanadi — har bir
tool/workflow uchun bitta fayl, `schema/*.v1.json` bo'yicha tekshiriladi. Kod bo'yicha hissalar
ham oddiy PR jarayonidan o'tadi — lekin ko'pchilik uchun eng qulay yo'l data qo'shish, shuning
uchun bu hujjat avval shu haqida.

## Jarayon

1. Repo'ni **fork** qiling va branch oching.
2. `data/tools/<tool>.json` ni to'g'ridan-to'g'ri tahrirlang, yoki ToolBook'ni lokal ishga
   tushirib, buyruq/tool'ni UI orqali qo'shing. UI orqali qo'shgan bo'lsangiz: Settings → GitHub
   orqali PR avtomatik ochilishini kutib turing (§13 — xuddi `toolbook sync` CLI qiladigan export),
   yoki backup yuklab oling (Settings → Backup → "Backup'ni yuklab olish") va kerakli
   `data/tools/<slug>.json` faylini zip ichidagi `data/` papkasidan o'z fork'ingizga ko'chiring.
3. Lokal tekshiruv: `make validate` (yoki `go run ./cmd/toolbook validate data/`). PR ochishdan
   oldin har bir xatoni tuzating — xuddi shu tekshiruv CI'da ham ishlaydi va merge'ni to'xtatadi.
4. **Pull Request** oching (`main`'ga) va shablondagi checklist'ni to'ldiring.
5. CI (`data-validate.yml`) validatorni qayta ishga tushiradi va har bir muammoni diff'ning o'zida
   annotation sifatida ko'rsatadi. Repo egasi ([oultris](https://github.com/Yescrypt)) ko'rib
   chiqadi va qo'lda merge qiladi — `main`'ga hech narsa avtomatik tushmaydi.

## Format

Har bir tool fayli uch qismdan iborat:

- **`tool`** — slug, nom, section (`recon`, `scanning`, `web`, `exploitation`, `bugbounty`,
  `basic`, `wordlists` dan biri), tavsif, homepage/repo, OS ro'yxati, o'rnatish buyruqlari.
- **`categories`** — tool ichidagi buyruqlarning nomlangan guruhlari (masalan, "Port skanerlash").
- **`commands`** — har biri ULID `id` (`toolbook new-id` yangisini yaratadi), kategoriya,
  sarlavha, target'ga bog'liq narsalar uchun `{{PLACEHOLDER}}` bilan yozilgan buyruq matni
  (`{{IP}}`, `{{DOMAIN}}`, `{{PORT}}`, `{{WORDLIST}}`, ... to'liq ro'yxat `internal/placeholder` da), tushuntirish
  (xulosa + flag jadvali), target turlari, teglar va xavf darajasi.

Buyruqning `id`'si, merge qilingandan keyin, hech qachon o'zgarmasligi kerak — CI'dagi
`E_ID_CHANGED` tekshiruvi PR'ning base branch'i bilan solishtirib, agar mavjud buyruq matni
o'zgarmagan bo'lsa-yu, `id`'si o'zgargan bo'lsa, xato beradi.

## Lokal tekshiruv

`make validate` ma'lumot sifatining barcha tekshiruvlarini `data/` ustida ishga tushiradi: JSON Schema,
dublikat/yaqin-dublikat aniqlash, kamida bitta tilda tushuntirish borligi, noma'lum
placeholder'lar, ruxsat etilmagan haqiqiy IP/domen/sirlar, taqiqlangan (zararli) buyruq
pattern'lari va mavjud bo'lmagan buyruqqa havola qiladigan workflow qadamlari. Har bir xato
`fayl:pointer: KOD: xabar` ko'rinishida chiqadi — shu pointer'dagi faylni tuzatib, qayta ishga
tushiring.

## Sifat qoidalari

- Har bir buyruq amaliy, ishlaydigan va tool'ning joriy versiyasiga mos bo'lsin — nazariy yoki
  eskirgan versiyaga tegishli emas.
- Faqat port yoki thread raqami bilan farq qiladigan mavjud buyruqning nusxasini qo'shmang —
  o'rniga placeholder ishlating (`{{PORT}}`, `{{THREADS}}`).
- Tushuntirishni o'z so'zlaringiz bilan yozing, man sahifasidan ko'chirmang. Har qanday aniq
  bo'lmagan flag'ni tushuntiring.
- Xavf darajasida halol bo'ling: `passive` (target'ga tegmaydi), `noisy` (faol skanerlash),
  `attack` (ekspluatatsiya/brute force).
- Misollarda faqat `example.com`/`example.org`/`example.net` (yoki uning subdomeni) va
  `10.0.0.1`/boshqa RFC 1918 yoki RFC 5737 manzilidan foydalaning — hech qachon haqiqiy target
  emas.

## Kod bo'yicha hissalar

Go/TypeScript o'zgarishlari uchun hujjatlashtirilgan xatti-harakatni o'zgartiradigan ishdan oldin
issue oching va PR'da buni aniq ayting.
PR ochishdan oldin `make lint && make test` ishga tushiring; CI xuddi shu tekshiruvlarni qiladi.

## Xulq-atvor kodeksi

Loyihada ishtirok etish [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) bilan tartibga solinadi.

## Zaiflik haqida xabar berish

Xavfsizlik zaifligi uchun ochiq issue ochmang — [SECURITY.md](SECURITY.md) ga qarang.

### Himoyalangan branch orqali reliz chiqarish

PR tekshiruvlari majburiy bo‘lsa, `scripts/publish.sh --pr --wait -m "release changes"` buyrug‘ini ishlating. Repozitoriyda merge commit yoqilgan bo‘lishi kerak. Skript majburiy tekshiruvlarni kutadi, PR’ni merge qiladi va merge commitga teg qo‘yadi. Review kutilayotgan bo‘lsa, tugagach shu buyruqni qayta bajaring.
