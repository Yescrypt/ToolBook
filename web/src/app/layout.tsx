// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import type { Metadata } from 'next';
import type { ReactNode } from 'react';

import '@fontsource/inter/300.css';
import '@fontsource/inter/400.css';
import '@fontsource/inter/500.css';
import '@fontsource/inter/600.css';
import '@fontsource/jetbrains-mono/400.css';
import '@fontsource/jetbrains-mono/600.css';
import '@/styles/globals.css';

import { THEME_INIT_SCRIPT } from '@/lib/theme';
import { AUTHOR } from '@/lib/version';
import { Providers } from './providers';

export const metadata: Metadata = {
  title: 'ToolBook',
  description:
    "ToolBook — pentest / bug bounty / kundalik CLI vositalar uchun lokal, faqat-nusxalash buyruqlar ma'lumotnomasi.",
  other: { author: AUTHOR },
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="uz" suppressHydrationWarning>
      <head>
        {/* Static, developer-authored script (no user data) — sets data-theme
            before paint to avoid a flash of the wrong theme (SPEC §10.1).
            Its hash is picked up by web/scripts/csp-hashes.mjs. */}
        {/* eslint-disable-next-line react/no-danger */}
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
