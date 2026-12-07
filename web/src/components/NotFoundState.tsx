// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { Home, Search } from 'lucide-react';
import { useI18n } from '@/lib/i18n';

/** Terminal-flavoured "not found" panel with a way back, used for 404s and missing tools/workflows/sections. */
export function NotFoundState({ title, path }: { title?: string; path?: string }) {
  const { t } = useI18n();
  const pathname = usePathname();
  return (
    <div className="tb-rise mx-auto flex max-w-xl flex-col items-center py-16 text-center">
      <p className="font-display text-7xl font-semibold text-primary/80">404</p>
      <div className="mt-6 w-full rounded-lg border border-border bg-surface/80 p-4 text-left font-mono text-sm">
        <p className="text-text-muted">
          <span className="text-primary">$</span> cd {path ?? pathname ?? '…'}
        </p>
        <p className="mt-1 text-risk-attack">{t('notfound.shell')}</p>
      </div>
      <h1 className="mt-6 text-xl font-semibold text-text">{title ?? t('notfound.title')}</h1>
      <p className="mt-1 text-sm text-text-muted">{t('notfound.body')}</p>
      <div className="mt-6 flex gap-3">
        <Link
          href="/"
          className="inline-flex h-10 items-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-fg"
        >
          <Home size={16} aria-hidden="true" />
          {t('notfound.home')}
        </Link>
        <Link
          href="/search"
          className="inline-flex h-10 items-center gap-2 rounded-md border border-border px-4 text-sm text-text hover:border-primary/50"
        >
          <Search size={16} aria-hidden="true" />
          {t('notfound.search')}
        </Link>
      </div>
    </div>
  );
}
