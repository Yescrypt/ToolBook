#!/usr/bin/env node
// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Writes web/out/components.json: { "<npm package>": "<installed version>" }
// for the runtime dependencies that ship inside the UI (devDependencies don't).
// internal/security reads it from the embedded UI for Settings → Security.

import { readFile, writeFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const web = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const pkg = JSON.parse(await readFile(path.join(web, 'package.json'), 'utf8'));
const out = {};
for (const name of Object.keys(pkg.dependencies ?? {}).sort()) {
  const installed = JSON.parse(
    await readFile(path.join(web, 'node_modules', name, 'package.json'), 'utf8'),
  );
  out[name] = installed.version;
}
await writeFile(path.join(web, 'out', 'components.json'), JSON.stringify(out, null, 2) + '\n');
console.log(`components.json: ${Object.keys(out).length} packages`);
