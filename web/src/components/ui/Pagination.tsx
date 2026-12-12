// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import clsx from 'clsx';
import { useI18n } from '@/lib/i18n';
import { Input } from './Input';

const ELLIPSIS = '…';

/** Always shows page 1, the last page, and current±2; gaps collapse to an ellipsis (SPEC §9.6). */
export function buildPageList(page: number, totalPages: number): (number | typeof ELLIPSIS)[] {
  const keep = new Set<number>([1, totalPages]);
  for (let p = page - 2; p <= page + 2; p++) {
    if (p >= 1 && p <= totalPages) keep.add(p);
  }
  const sorted = Array.from(keep).sort((a, b) => a - b);
  const result: (number | typeof ELLIPSIS)[] = [];
  let prev = 0;
  for (const p of sorted) {
    if (prev) {
      // A gap of exactly one page is cheaper to show than to collapse.
      if (p - prev === 2) result.push(prev + 1);
      else if (p - prev > 2) result.push(ELLIPSIS);
    }
    result.push(p);
    prev = p;
  }
  return result;
}

export function Pagination({
  page,
  totalPages,
  onPageChange,
  className,
  showGoto = true,
}: {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
  className?: string;
  showGoto?: boolean;
}) {
  const { t } = useI18n();
  const [goto, setGoto] = useState('');

  if (totalPages <= 1) return null;

  function go(p: number) {
    if (p >= 1 && p <= totalPages && p !== page) onPageChange(p);
  }

  function handleGotoKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key !== 'Enter') return;
    const n = Number(goto);
    if (Number.isInteger(n)) go(n);
    setGoto('');
  }

  return (
    <nav
      aria-label="Pagination"
      className={clsx('flex flex-wrap items-center gap-1 print:hidden', className)}
    >
      <button
        type="button"
        disabled={page === 1}
        onClick={() => go(page - 1)}
        className="rounded-md px-2 py-1 text-sm text-text disabled:opacity-40 hover:bg-surface-2"
      >
        ‹ {t('pagination.prev')}
      </button>
      {buildPageList(page, totalPages).map((entry, i) =>
        entry === ELLIPSIS ? (
          <span key={`ellipsis-${i}`} className="px-2 text-text-muted">
            {ELLIPSIS}
          </span>
        ) : (
          <button
            key={entry}
            type="button"
            aria-current={entry === page ? 'page' : undefined}
            onClick={() => go(entry)}
            className={clsx(
              'min-w-8 rounded-md px-2 py-1 text-sm',
              entry === page ? 'bg-primary text-primary-fg' : 'text-text hover:bg-surface-2',
            )}
          >
            {entry}
          </button>
        ),
      )}
      <button
        type="button"
        disabled={page === totalPages}
        onClick={() => go(page + 1)}
        className="rounded-md px-2 py-1 text-sm text-text disabled:opacity-40 hover:bg-surface-2"
      >
        {t('pagination.next')} ›
      </button>
      {showGoto && (
        <label className="ml-2 flex items-center gap-1 text-sm text-text-muted">
          {t('pagination.goto')}
          <Input
            type="number"
            min={1}
            max={totalPages}
            value={goto}
            onChange={(e) => setGoto(e.target.value)}
            onKeyDown={handleGotoKeyDown}
            className="h-8 w-16 px-2"
          />
        </label>
      )}
    </nav>
  );
}
