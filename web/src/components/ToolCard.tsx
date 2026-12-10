// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import Link from 'next/link';
import { ArrowUpRight, Terminal } from 'lucide-react';
import clsx from 'clsx';
import type { CSSProperties } from 'react';
import { useI18n } from '@/lib/i18n';
import { langText, osKey } from '@/lib/labels';
import { ToolIcon } from './ToolIcon';
import { SECTION_GROUPS } from './sectionIcons';
import type { ToolListItem } from '@/lib/types';

export function ToolCard({
  tool,
  sectionLabel,
  terminal = false,
}: {
  tool: ToolListItem;
  sectionLabel?: string;
  terminal?: boolean;
}) {
  const { t, lang } = useI18n();
  const description = langText(tool.description, lang);
  const hue = SECTION_GROUPS.find((group) => group.sections.includes(tool.section))?.hue ?? 40;
  const countLabel = terminal ? 'tool.example_count' : 'tool.command_count';
  return (
    <Link
      href={`/tool/?slug=${encodeURIComponent(tool.slug)}`}
      data-tool-card={tool.slug}
      style={{ '--tool-accent': `hsl(${hue} 72% 57%)` } as CSSProperties}
      className="group flex h-full min-w-0 flex-col gap-3 rounded-xl border border-border border-l-[3px] border-l-(--tool-accent) bg-surface p-4 shadow-sm transition-[background-color,box-shadow] hover:bg-surface-2 hover:shadow-lift focus-visible:bg-surface-2"
    >
      <div className="flex min-w-0 items-start gap-3">
        {terminal ? (
          <span className="grid size-10 shrink-0 place-items-center rounded-lg border border-border bg-surface-2 text-primary">
            <Terminal size={18} aria-hidden="true" />
          </span>
        ) : (
          <ToolIcon
            slug={tool.slug}
            name={tool.name}
            size={42}
            lazy
            className="rounded-lg object-contain"
          />
        )}
        <span className="min-w-0 flex-1 self-center">
          <span
            className={clsx(
              'block wrap-anywhere text-base leading-tight font-semibold text-text group-hover:text-primary',
              terminal && 'font-mono',
            )}
          >
            {tool.name}
          </span>
          {sectionLabel && (
            <span className="mt-1 block text-xs text-text-muted">{sectionLabel}</span>
          )}
        </span>
        <ArrowUpRight
          size={16}
          aria-hidden="true"
          className="mt-0.5 shrink-0 text-text-muted group-hover:text-primary"
        />
      </div>
      {description && (
        <p className="line-clamp-3 wrap-anywhere text-sm leading-5 text-text-muted">
          {description}
        </p>
      )}
      <div className="mt-auto flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2.5 text-xs">
        {!terminal && tool.os.length > 0 && (
          <span className="text-text-muted">{tool.os.map((os) => t(osKey(os))).join(' · ')}</span>
        )}
        <span className="font-medium whitespace-nowrap text-text tabular-nums">
          {t(tool.command_count === 1 ? `${countLabel}_one` : countLabel).replace(
            '{n}',
            String(tool.command_count),
          )}
        </span>
      </div>
    </Link>
  );
}
