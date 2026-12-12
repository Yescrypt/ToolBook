// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import clsx from 'clsx';
import { useI18n } from '@/lib/i18n';
import type { Lang } from '@/lib/i18n';

const LANGS: Lang[] = ['uz', 'en'];

export function LangToggle() {
  const { lang, setLang, t } = useI18n();

  return (
    <div className="inline-flex rounded-md border border-border p-0.5 text-sm">
      {LANGS.map((candidate) => (
        <button
          key={candidate}
          type="button"
          aria-pressed={lang === candidate}
          onClick={() => setLang(candidate)}
          className={clsx(
            'rounded-sm px-2 py-1',
            lang === candidate
              ? 'bg-primary text-primary-fg'
              : 'bg-surface text-text-muted hover:text-text',
          )}
        >
          {t(`lang.${candidate}`)}
        </button>
      ))}
    </div>
  );
}
