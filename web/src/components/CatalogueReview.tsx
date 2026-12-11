// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { Check, CircleHelp, TriangleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { useI18n } from '@/lib/i18n';

export type ReviewCheck = { label: string; state: 'ok' | 'missing' | 'pending' };

export function CatalogueReview({ checks, action }: { checks: ReviewCheck[]; action?: ReactNode }) {
  const { t } = useI18n();
  return (
    <section className="space-y-3 rounded-xl border border-border bg-surface p-4">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-base font-semibold text-text">{t('review.title')}</h2>
        {action}
      </div>
      <ul className="grid gap-2 sm:grid-cols-2">
        {checks.map(({ label, state }) => {
          const Icon = state === 'ok' ? Check : state === 'missing' ? TriangleAlert : CircleHelp;
          return (
            <li
              key={label}
              className="flex items-center gap-2 rounded-lg bg-surface-2/60 px-3 py-2 text-sm"
            >
              <Icon
                size={16}
                aria-hidden="true"
                className={
                  state === 'ok'
                    ? 'text-secondary'
                    : state === 'missing'
                      ? 'text-primary'
                      : 'text-text-muted'
                }
              />
              <span className="flex-1">{t(label)}</span>
              <span className="text-xs text-text-muted">{t(`review.${state}`)}</span>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
