// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { Search } from 'lucide-react';
import clsx from 'clsx';
import { useI18n } from '@/lib/i18n';
import { riskKey, tagKey } from '@/lib/labels';
import { Input } from '@/components/ui/Input';
import { Switch } from '@/components/ui/Switch';
import { useActiveTarget } from '@/hooks/useTargets';
import type { Risk, Tag } from '@/lib/types';

const ALL_TAGS: Tag[] = ['real', 'beginner', 'noisy', 'stealth'];
// SPEC §9.3 describes risk as a multi-select filter, but the live API
// (SPEC §8.4 /tools/{slug}/commands?risk=) accepts exactly one risk value —
// so this stays single-select to match what the backend actually filters.
const ALL_RISKS: Risk[] = ['passive', 'noisy', 'attack'];

export function FilterBar({
  q,
  onQChange,
  tags,
  onTagsChange,
  risk,
  onRiskChange,
  matchOnly,
  onMatchOnlyChange,
}: {
  q: string;
  onQChange: (q: string) => void;
  tags: Tag[];
  onTagsChange: (tags: Tag[]) => void;
  risk: Risk | undefined;
  onRiskChange: (risk: Risk | undefined) => void;
  matchOnly: boolean;
  onMatchOnlyChange: (matchOnly: boolean) => void;
}) {
  const { t } = useI18n();
  const activeTarget = useActiveTarget();

  function toggleTag(tag: Tag) {
    onTagsChange(tags.includes(tag) ? tags.filter((x) => x !== tag) : [...tags, tag]);
  }

  return (
    <div className="flex flex-wrap items-center gap-3 border-b border-border pb-3 print:hidden">
      <div className="relative min-w-56 flex-1 basis-80">
        <Search
          size={16}
          className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-text-muted"
          aria-hidden="true"
        />
        <Input
          value={q}
          onChange={(e) => onQChange(e.target.value)}
          placeholder={t('filter.search_placeholder')}
          aria-label={t('filter.search_placeholder')}
          className="h-9 pl-9"
        />
      </div>
      <div
        className="flex flex-wrap items-center gap-1.5"
        role="group"
        aria-label={t('filter.tags')}
      >
        {ALL_TAGS.map((tag) => (
          <button
            key={tag}
            type="button"
            aria-pressed={tags.includes(tag)}
            onClick={() => toggleTag(tag)}
            className={clsx(
              'rounded-sm px-2 py-1 text-xs',
              tags.includes(tag)
                ? 'bg-primary text-primary-fg'
                : 'bg-surface-2 text-text-muted hover:text-text',
            )}
          >
            {t(tagKey(tag))}
          </button>
        ))}
      </div>
      <span className="hidden h-5 w-px bg-border sm:block" aria-hidden="true" />
      <div
        className="flex flex-wrap items-center gap-1.5"
        role="group"
        aria-label={t('filter.risk')}
      >
        {ALL_RISKS.map((r) => (
          <button
            key={r}
            type="button"
            aria-pressed={risk === r}
            onClick={() => onRiskChange(risk === r ? undefined : r)}
            className={clsx(
              'rounded-sm px-2 py-1 text-xs',
              risk === r
                ? 'bg-primary text-primary-fg'
                : 'bg-surface-2 text-text-muted hover:text-text',
            )}
          >
            {t(riskKey(r))}
          </button>
        ))}
      </div>
      <Switch
        checked={matchOnly}
        onChange={onMatchOnlyChange}
        label={t('filter.match_only')}
        className={activeTarget ? undefined : 'opacity-50'}
      />
      <span className="text-xs text-text-muted">{t('filter.match_only')}</span>
    </div>
  );
}
