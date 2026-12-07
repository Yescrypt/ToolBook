<!--
  ToolBook — https://github.com/Yescrypt/ToolBook
  Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.
-->

# AI uchun import prompti / AI import prompt

Rasm, PDF yoki cheat-sheet'dagi buyruqlarni ToolBook'ga tez kiritish uchun:

1. Quyidagi promptni nusxalang (o'zbekcha yoki inglizcha).
2. `<TOOL>` va `<KATEGORIYALAR>` joylarini to'ldiring (ToolBook'ning `/import` sahifasidagi **AI prompt** paneli buni avtomatik qiladi).
3. Promptni rasm/PDF bilan birga istalgan AI'ga yuboring (Claude, ChatGPT, Gemini …).
4. AI qaytargan JSON'ni ToolBook → **➕ Qo'shish → JSON import** ga joylang. Kichik xatolar (qavs, vergul, qo'shtirnoq) avtomatik tuzatiladi, keyin preview'da tekshirib saqlaysiz.

> Bitta buyruq qo'shish uchun oddiy forma ham bor: **➕ Qo'shish → Bitta buyruq**.

---

## 🇺🇿 O'zbekcha prompt

````text
Sen ToolBook uchun ma'lumot tayyorlovchisan. Ilova qilingan rasm/PDF/matndagi BARCHA buyruqlarni (yoki filtrlarni) quyidagi JSON formatiga aylantir.

Tool: <TOOL>            (masalan: wireshark, nmap, ffuf)
Mavjud kategoriyalar: <KATEGORIYALAR>   (mos kelsa shulardan foydalan; mos kelmasa yangi kategoriya qo'sh)

QOIDALAR:
1. Faqat bitta JSON blok qaytar, boshqa hech qanday matn yozma.
2. Manbadagi har bir buyruq = bitta element. Hech birini tashlab ketma, o'zingdan ma'nosiz variantlar qo'shma.
3. "command" — buyruqning o'zi, aniq manbadagidek; faqat target qiymatlarini placeholder bilan almashtir:
   IP → {{IP}}, subnet → {{CIDR}}, domen → {{DOMAIN}}, subdomen → {{SUBDOMAIN}}, URL → {{URL}}, domenlar fayli → {{FILE}},
   port → {{PORT}} yoki {{PORTS}}, wordlist → {{WORDLIST}}, chiqish fayli → {{OUTPUT}}, LHOST/LPORT → {{LHOST}}/{{LPORT}},
   foydalanuvchi → {{USER}}, foydalanuvchilar/parollar ro'yxati → {{USERLIST}}/{{PASSLIST}}, threadlar → {{THREADS}}, MAC → {{MAC}}, tarmoq interfeysi → {{IFACE}}, host → {{HOST}}, email → {{EMAIL}}, hash → {{HASH}}, parol → {{PASSWORD}}, versiya/teg → {{TAG}}. Boshqa {{NOMLAR}} o'ylab topmang: o'zgaruvchi boshqa qiymat uchun neytral misol yozing (masalan output.txt, 8080).
   Boshqa placeholder ishlatma. Ikkinchi IP kerak bo'lsa 10.0.0.2 yoz.
4. Real IP, domen, token, parol, kalit YO'Q. Misollarda faqat 10.0.0.1, 10.0.0.0/24, example.com, api.example.com, 00:11:22:33:44:55 ishlat.
5. "title" va "explanation" — o'zbekcha (uz) VA inglizcha (en). O'zbekcha tabiiy lotin yozuvida; texnik atamalar (port, payload, flag, subdomain, filter) va buyruq/flaglar tarjima qilinmaydi.
6. "explanation.<til>.summary" — nima qiladi va qachon kerak (1–2 gap). "flags" — har bir muhim flag/maydon izohi. "example" — placeholder'lar to'ldirilgan aniq misol.
7. "risk": "passive" (targetga tegmaydi / faqat tahlil), "noisy" (aktiv skan, ko'p so'rov), "attack" (ekspluatatsiya, brute-force, payload).
8. "tags" faqat: "real", "beginner", "noisy", "stealth".
9. "targets" faqat: "ip", "cidr", "domain", "subdomain", "url", "file" (buyruqdagi placeholder'larga mos); target kerak bo'lmasa [].
10. Kategoriya "slug" — kichik harf, lotin, chiziqcha bilan (masalan "ip-filters").
11. Faqat formatda ko'rsatilgan kalitlarni ishlat, kalitlarni takrorlama, kalit nomlarini o'zgartirma. null yozma — qiymat yo'q bo'lsa kalitni tashlab ket.
12. Agar tool'ning o'z sintaksisida {{...}} bo'lsa (masalan nuclei {{BaseURL}}, SSTI {{7*7}}), uni o'zgartirma va buyruqqa "literal_braces": true qo'sh.

FORMAT:
{
  "toolbook_import": 1,
  "tool": "<TOOL>",
  "tool_info": {
    "name": "<Tool nomi>",
    "section": "recon | osint | scanning | web | exploitation | ad | passwords | wireless | network | social | forensics | ai | bugbounty | workflows | basic | wordlists",
    "default_kind": "bash | powershell | cmd | filter | msfconsole | sql | payload | regex | config | gui",
    "description": { "uz": "...", "en": "..." },
    "homepage": "https://...",
    "os": ["linux", "macos", "windows"],
    "install": [ { "method": "apt", "command": "sudo apt install -y ..." } ]
  },
  "categories": [
    { "slug": "kategoriya-slug", "name": { "uz": "...", "en": "..." } }
  ],
  "commands": [
    {
      "category": "kategoriya-slug",
      "title": { "uz": "...", "en": "..." },
      "command": "...",
      "explanation": {
        "uz": { "summary": "...", "flags": [ { "flag": "...", "desc": "..." } ], "example": "..." },
        "en": { "summary": "...", "flags": [ { "flag": "...", "desc": "..." } ], "example": "..." }
      },
      "targets": [],
      "tags": [],
      "risk": "passive"
    }
  ]
}
````

---

## 🇬🇧 English prompt

````text
You prepare data for ToolBook. Convert EVERY command (or filter) in the attached image/PDF/text into the JSON format below.

Tool: <TOOL>            (e.g. wireshark, nmap, ffuf)
Existing categories: <CATEGORIES>   (use them when they fit; otherwise add a new category)

RULES:
1. Return exactly one JSON block and no other text.
2. One element per command in the source. Do not skip any, and do not invent pointless variants.
3. "command" is the command exactly as in the source; only replace target values with placeholders:
   IP → {{IP}}, subnet → {{CIDR}}, domain → {{DOMAIN}}, subdomain → {{SUBDOMAIN}}, URL → {{URL}}, domains file → {{FILE}},
   port → {{PORT}} or {{PORTS}}, wordlist → {{WORDLIST}}, output file → {{OUTPUT}}, LHOST/LPORT → {{LHOST}}/{{LPORT}},
   user → {{USER}}, user/password lists → {{USERLIST}}/{{PASSLIST}}, threads → {{THREADS}}, MAC → {{MAC}}, network interface → {{IFACE}}, host → {{HOST}}, email → {{EMAIL}}, hash → {{HASH}}, password → {{PASSWORD}}, version/tag → {{TAG}}. Never invent other {{NAMES}}: for any other changing value write a neutral example (e.g. output.txt, 8080).
   Use no other placeholders. If a second IP is needed, write 10.0.0.2.
4. NO real IPs, domains, tokens, passwords or keys. Examples use only 10.0.0.1, 10.0.0.0/24, example.com, api.example.com, 00:11:22:33:44:55.
5. "title" and "explanation" in Uzbek (uz) AND English (en). Uzbek in natural Latin script; technical terms (port, payload, flag, subdomain, filter) and commands/flags are never translated.
6. "explanation.<lang>.summary": what it does and when to use it (1–2 sentences). "flags": explain every important flag/field. "example": a concrete command with placeholders filled in.
7. "risk": "passive" (doesn't touch the target / analysis only), "noisy" (active scanning, many requests), "attack" (exploitation, brute force, payloads).
8. "tags" only from: "real", "beginner", "noisy", "stealth".
9. "targets" only from: "ip", "cidr", "domain", "subdomain", "url", "file" (matching the placeholders used); [] if no target is needed.
10. Category "slug": lowercase Latin with hyphens (e.g. "ip-filters").
11. Use only the keys shown in the format; never repeat or rename a key. Never write null: leave the key out if there is no value.
12. If the tool's own syntax contains {{...}} (e.g. nuclei {{BaseURL}}, SSTI {{7*7}}), keep it as is and add "literal_braces": true to that command.

FORMAT:
{
  "toolbook_import": 1,
  "tool": "<TOOL>",
  "tool_info": {
    "name": "<Tool name>",
    "section": "recon | osint | scanning | web | exploitation | ad | passwords | wireless | network | social | forensics | ai | bugbounty | workflows | basic | wordlists",
    "default_kind": "bash | powershell | cmd | filter | msfconsole | sql | payload | regex | config | gui",
    "description": { "uz": "...", "en": "..." },
    "homepage": "https://...",
    "os": ["linux", "macos", "windows"],
    "install": [ { "method": "apt", "command": "sudo apt install -y ..." } ]
  },
  "categories": [
    { "slug": "category-slug", "name": { "uz": "...", "en": "..." } }
  ],
  "commands": [
    {
      "category": "category-slug",
      "title": { "uz": "...", "en": "..." },
      "command": "...",
      "explanation": {
        "uz": { "summary": "...", "flags": [ { "flag": "...", "desc": "..." } ], "example": "..." },
        "en": { "summary": "...", "flags": [ { "flag": "...", "desc": "..." } ], "example": "..." }
      },
      "targets": [],
      "tags": [],
      "risk": "passive"
    }
  ]
}
````

---

## Namuna / Example

Wireshark filtrlari rasmidan shu prompt bilan olingan natija: [`data/tools/wireshark.json`](../data/tools/wireshark.json).

*ToolBook — built by Omadbek Xusanboyev / Yescrypt. MIT License.*
