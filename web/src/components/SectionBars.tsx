// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import clsx from 'clsx';
import { useI18n } from '@/lib/i18n';
import type { SectionSummary } from '@/lib/types';
import { SECTION_ICONS, sectionHref } from './sectionIcons';

/** Tools-per-section chart: bars rise in, the hovered/focused column highlights and shows a tooltip, click opens the section. */
export function SectionBars({ sections }: { sections: SectionSummary[] }) {
  const { t, lang } = useI18n();
  const router = useRouter();
  const [active, setActive] = useState<string | null>(null);
  const max = Math.max(1, ...sections.map((s) => s.tool_count));
  const current = sections.find((s) => s.slug === active);

  return (
    <div className="flex h-full flex-col">
      <div className="flex items-baseline justify-between gap-3">
        <h2 className="tb-eyebrow">{t('dashboard.by_section')}</h2>
        <p className="text-xs text-text-muted" aria-live="polite">
          {current
            ? `${lang === 'en' ? current.en : current.uz} · ${current.tool_count} ${t('section.tools_label')}`
            : t('dashboard.hover_hint')}
        </p>
      </div>
      <div className="mt-5 flex min-h-44 flex-1 items-end gap-2 sm:gap-3" role="list">
        {sections.map((s, i) => {
          const Icon = SECTION_ICONS[s.slug];
          const pct = Math.max(6, (s.tool_count / max) * 100);
          const on = active === s.slug;
          const name = lang === 'en' ? s.en : s.uz;
          return (
            <button
              key={s.slug}
              type="button"
              role="listitem"
              aria-label={`${name}: ${s.tool_count} ${t('section.tools_label')}`}
              onMouseEnter={() => setActive(s.slug)}
              onMouseLeave={() => setActive(null)}
              onFocus={() => setActive(s.slug)}
              onBlur={() => setActive(null)}
              onClick={() => router.push(sectionHref(s.slug))}
              className={clsx(
                'group relative flex h-44 flex-1 flex-col items-center justify-end gap-2 rounded-md px-0.5 transition-colors duration-200',
                on ? 'bg-primary/10' : 'hover:bg-surface-2/60',
              )}
            >
              <span className="font-numeral text-sm text-text-muted transition-colors group-hover:text-text">
                {s.tool_count}
              </span>
              <span
                className="tb-bar block w-full max-w-9 rounded-sm"
                style={{
                  height: `${pct * 0.62}%`,
                  ['--i' as string]: i,
                  background: on
                    ? 'var(--color-primary)'
                    : 'color-mix(in srgb, var(--color-primary) 38%, var(--color-surface-2))',
                  boxShadow: on ? '0 0 22px var(--color-glow)' : undefined,
                  transition: 'background 200ms, box-shadow 200ms',
                }}
              />
              {Icon && (
                <Icon
                  size={14}
                  aria-hidden="true"
                  className={on ? 'text-primary' : 'text-text-muted'}
                />
              )}
            </button>
          );
        })}
      </div>
    </div>
  );
}
