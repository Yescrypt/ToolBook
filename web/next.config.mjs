// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { copyFileSync, cpSync, mkdirSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { PHASE_DEVELOPMENT_SERVER, PHASE_PRODUCTION_BUILD } from 'next/constants.js';

const isDev = process.env.NODE_ENV === 'development';

function preparePdfAssets() {
  const require = createRequire(import.meta.url);
  const source = dirname(require.resolve('pdfjs-dist/package.json'));
  const destination = fileURLToPath(new URL('./public/pdfjs/', import.meta.url));
  mkdirSync(destination, { recursive: true });
  copyFileSync(join(source, 'build/pdf.worker.min.mjs'), join(destination, 'pdf.worker.min.mjs'));
  copyFileSync(join(source, 'LICENSE'), join(destination, 'LICENSE.txt'));
  for (const directory of ['cmaps', 'standard_fonts', 'iccs', 'wasm']) {
    cpSync(join(source, directory), join(destination, directory), { recursive: true });
  }
}

/** @type {import('next').NextConfig} */
const nextConfig = {
  // output: 'export' and rewrites() are mutually exclusive in `next build`,
  // so output is only set for the production export build; `next dev`
  // leaves it unset and uses the proxy rewrite instead (SPEC §16.1).
  ...(isDev ? {} : { output: 'export' }),
  images: { unoptimized: true },
  trailingSlash: true,
  ...(isDev
    ? {
        async rewrites() {
          return [{ source: '/api/:path*', destination: 'http://127.0.0.1:7777/api/:path*' }];
        },
      }
    : {}),
};

export default function config(phase) {
  if (phase === PHASE_DEVELOPMENT_SERVER || phase === PHASE_PRODUCTION_BUILD) preparePdfAssets();
  return nextConfig;
}
