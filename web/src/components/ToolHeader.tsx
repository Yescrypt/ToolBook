// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

import Link from 'next/link';
import { ExternalLink, FileJson, FolderGit2, Pencil, Plus, Printer } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { langText, osKey } from '@/lib/labels';
import { useSections } from '@/hooks/useTools';
import { ToolIcon } from './ToolIcon';
import { InstallTabs } from './InstallTabs';
import { Badge } from '@/components/ui/Badge';
import type { ToolDetail } from '@/lib/types';

export function ToolHeader({ tool }: { tool: ToolDetail }) {
  const { t, lang } = useI18n();
  const description = langText(tool.description, lang);
  const { data: sections } = useSections();
  const section = sections?.find((s) => s.slug === tool.section);
  const sectionLabel = section ? (lang === 'en' ? section.en : section.uz) : tool.section;
  return (
    <div className="space-y-4 border-b border-border pb-6">
      <div className="flex flex-wrap items-start gap-4">
        <ToolIcon slug={tool.slug} name={tool.name} size={48} />
        <div className="flex-1">
          <h1 className="text-2xl font-semibold text-text">{tool.name}</h1>
          {description && <p className="mt-1 text-text-muted">{description}</p>}
          <div className="mt-2 flex flex-wrap items-center gap-1.5">
            <Badge>{sectionLabel}</Badge>
            {tool.os.map((os) => (
              <Badge key={os}>{t(osKey(os))}</Badge>
            ))}
          </div>
        </div>
        <div className="flex items-center gap-3">
          <Link
            href={`/new?type=command&tool=${encodeURIComponent(tool.slug)}`}
            className="inline-flex items-center gap-1.5 text-sm text-secondary hover:underline print:hidden"
          >
            <Plus size={14} aria-hidden="true" />
            {t('command.new')}
          </Link>
          <Link
            href={`/import?tool=${encodeURIComponent(tool.slug)}`}
            className="inline-flex items-center gap-1.5 text-sm text-secondary hover:underline print:hidden"
          >
            <FileJson size={14} aria-hidden="true" />
            {t('add.import')}
          </Link>
          <Link
            href={`/edit?tool=${encodeURIComponent(tool.slug)}`}
            className="inline-flex items-center gap-1.5 text-sm text-secondary hover:underline print:hidden"
          >
            <Pencil size={14} aria-hidden="true" />
            {t('tool.edit')}
          </Link>
          {tool.homepage && (
            <a
              href={tool.homepage}
              target="_blank"
              rel="noreferrer noopener"
              className="inline-flex items-center gap-1.5 text-sm text-secondary hover:underline"
            >
              <ExternalLink size={14} aria-hidden="true" />
              {t('tool.homepage')}
            </a>
          )}
          {tool.repo && (
            <a
              href={tool.repo}
              target="_blank"
              rel="noreferrer noopener"
              className="inline-flex items-center gap-1.5 text-sm text-secondary hover:underline"
            >
              <FolderGit2 size={14} aria-hidden="true" />
              {t('tool.repo')}
            </a>
          )}
          <button
            type="button"
            onClick={() => window.print()}
            className="inline-flex items-center gap-1.5 text-sm text-secondary hover:underline print:hidden"
          >
            <Printer size={14} aria-hidden="true" />
            {t('tool.save_pdf')}
          </button>
        </div>
      </div>
      {tool.install && tool.install.length > 0 && <InstallTabs install={tool.install} />}
    </div>
  );
}
