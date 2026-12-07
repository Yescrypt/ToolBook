#!/usr/bin/env node
// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Scans web/out/**/*.html for inline <script> tags (Next.js static export
// emits a few for hydration data, plus our theme-init script) and writes
// web/out/csp-hashes.json: { "<html path>": ["sha256-<base64>", …] }.
// internal/server reads this to build a per-file script-src CSP (SPEC §12.3)
// without 'unsafe-inline'.

import { createHash } from 'node:crypto';
import { readdir, readFile, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const SCRIPT_DIR = path.dirname(fileURLToPath(import.meta.url));
const OUT_DIR = path.resolve(SCRIPT_DIR, '..', 'out');

async function listHtmlFiles(dir) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...(await listHtmlFiles(full)));
    } else if (entry.name.endsWith('.html')) {
      files.push(full);
    }
  }
  return files;
}

const SCRIPT_TAG_RE = /<script\b([^>]*)>([\s\S]*?)<\/script\b[^>]*>/gi;

function extractInlineScriptHashes(html) {
  const hashes = [];
  for (const match of html.matchAll(SCRIPT_TAG_RE)) {
    const [, attrs, body] = match;
    if (/\bsrc\s*=/i.test(attrs)) continue; // external script, no hash needed
    if (body.trim() === '') continue;
    const hash = createHash('sha256').update(body, 'utf8').digest('base64');
    hashes.push(`sha256-${hash}`);
  }
  return hashes;
}

async function main() {
  const files = await listHtmlFiles(OUT_DIR);
  const result = {};
  for (const file of files) {
    const html = await readFile(file, 'utf8');
    const hashes = extractInlineScriptHashes(html);
    if (hashes.length === 0) continue;
    const rel = path.relative(OUT_DIR, file).split(path.sep).join('/');
    result[rel] = hashes;
  }
  await writeFile(path.join(OUT_DIR, 'csp-hashes.json'), JSON.stringify(result, null, 2) + '\n');
  console.log(`csp-hashes: wrote hashes for ${Object.keys(result).length} html file(s)`);
}

await main();
