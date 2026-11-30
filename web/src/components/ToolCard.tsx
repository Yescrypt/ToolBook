// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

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
      className="flex flex-col gap-2 rounded-lg border border-border bg-surface p-4 shadow-[var(--shadow-card)] transition-colors duration-150 hover:bg-surface-2"
    >
      <div className="flex items-center gap-3">
        <ToolIcon slug={tool.slug} name={tool.name} size={36} />
        <span className="font-medium text-text">{tool.name}</span>
      </div>
      {description && <p className="line-clamp-2 text-sm text-text-muted">{description}</p>}
      <div className="mt-auto flex flex-wrap items-center gap-1.5 pt-1">
        {tool.os.map((os) => (
          <Badge key={os}>{t(osKey(os))}</Badge>
        ))}
        <span className="ml-auto text-xs text-text-muted">{tool.command_count}</span>
      </div>
    </Link>
  );
}
