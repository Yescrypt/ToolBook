// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import Link from 'next/link';
import { Terminal } from 'lucide-react';
import type { SectionSummary } from '@/lib/types';
import type { Lang } from '@/lib/i18n';
import { SECTION_ICONS } from './sectionIcons';

export function SectionCard({ section, lang }: { section: SectionSummary; lang: Lang }) {
  const Icon = SECTION_ICONS[section.slug] ?? Terminal;
  const name = lang === 'en' ? section.en : section.uz;
  return (
    <Link
      href={`/section?s=${section.slug}`}
      className="flex items-center gap-3 rounded-lg border border-border bg-surface p-4 shadow-[var(--shadow-card)] transition-colors duration-150 hover:bg-surface-2"
    >
      <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-surface-2 text-primary">
        <Icon size={20} aria-hidden="true" />
      </span>
      <span className="flex flex-col">
        <span className="font-medium text-text">{name}</span>
        <span className="text-sm text-text-muted">{section.tool_count}</span>
      </span>
    </Link>
  );
}
