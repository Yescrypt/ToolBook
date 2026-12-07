// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import Link from 'next/link';
import clsx from 'clsx';
import { ArrowUpRight, Terminal } from 'lucide-react';
import type { SectionSummary } from '@/lib/types';
import type { Lang } from '@/lib/i18n';
import { SECTION_ICONS, sectionHref } from './sectionIcons';

export function SectionCard({
  section,
  lang,
  index = 0,
  countLabel,
}: {
  section: SectionSummary;
  lang: Lang;
  index?: number;
  countLabel: string;
}) {
  const Icon = SECTION_ICONS[section.slug] ?? Terminal;
  const name = lang === 'en' ? section.en : section.uz;
  const empty = section.slug !== 'workflows' && section.tool_count === 0;
  return (
    <Link
      href={sectionHref(section.slug)}
      style={{ animationDelay: `${index * 55}ms` }}
      className={clsx(
        'tb-rise group relative flex min-h-28 flex-col justify-between gap-4 overflow-hidden tb-card rounded-lg border border-border bg-surface p-4 shadow-[var(--shadow-card)] transition-[transform,border-color,box-shadow] duration-200 hover:-translate-y-0.5 hover:border-primary/50 hover:shadow-lift',
        empty && 'opacity-60 hover:opacity-100',
      )}
    >
      <span
        aria-hidden="true"
        className="pointer-events-none absolute -top-10 -right-10 h-28 w-28 rounded-full bg-primary/10 blur-2xl transition-opacity duration-300 group-hover:bg-primary/25"
      />
      <span className="flex items-start justify-between">
        <span className="inline-flex h-10 w-10 items-center justify-center rounded-md border border-border bg-surface-2 text-primary transition-colors duration-200 group-hover:border-primary/50">
          <Icon size={20} aria-hidden="true" />
        </span>
        <ArrowUpRight
          size={16}
          aria-hidden="true"
          className="text-text-muted opacity-0 transition-all duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-primary group-hover:opacity-100"
        />
      </span>
      <span className="flex items-end justify-between gap-2">
        <span className="font-medium leading-snug text-text">{name}</span>
        {section.slug !== 'workflows' && (
          <span className="shrink-0 text-right font-mono text-xs text-text-muted">
            <span className="text-base font-semibold text-text">{section.tool_count}</span>{' '}
            {countLabel}
          </span>
        )}
      </span>
    </Link>
  );
}
