// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import Link from 'next/link';
import { useI18n } from '@/lib/i18n';
import { langText, osKey } from '@/lib/labels';
import { ToolIcon } from './ToolIcon';
import { Badge } from './ui/Badge';
import type { ToolListItem } from '@/lib/types';

export function ToolCard({ tool }: { tool: ToolListItem }) {
  const { t, lang } = useI18n();
  const description = langText(tool.description, lang);
  return (
    <Link
      href={`/tool?slug=${tool.slug}`}
      className="tb-rise group flex flex-col gap-2 tb-card rounded-lg border border-border bg-surface p-4 shadow-[var(--shadow-card)] transition-[transform,border-color,box-shadow] duration-200 hover:-translate-y-0.5 hover:border-primary/50 hover:shadow-lift"
    >
      <div className="flex items-center gap-3">
        <ToolIcon slug={tool.slug} name={tool.name} size={36} />
        <span className="font-medium text-text transition-colors group-hover:text-primary">
          {tool.name}
        </span>
      </div>
      {description && <p className="line-clamp-2 text-sm text-text-muted">{description}</p>}
      <div className="mt-auto flex flex-wrap items-center gap-1.5 pt-1">
        {tool.os.map((os) => (
          <Badge key={os}>{t(osKey(os))}</Badge>
        ))}
        <span className="ml-auto font-mono text-xs text-text-muted">
          <span className="font-semibold text-text">{tool.command_count}</span>{' '}
          {t('tool.commands_label')}
        </span>
      </div>
    </Link>
  );
}
