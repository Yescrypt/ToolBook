// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import Link from 'next/link';
import { ExternalLink, FileJson, FolderGit2, Pencil, Plus, Printer } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { langText, osKey } from '@/lib/labels';
import { useSections } from '@/hooks/useTools';
import { ToolIcon } from './ToolIcon';
import { InstallTabs } from './InstallTabs';
import { Badge } from '@/components/ui/Badge';
import { Tooltip } from '@/components/ui/Tooltip';
import type { ToolDetail } from '@/lib/types';

export function ToolHeader({ tool }: { tool: ToolDetail }) {
  const { t, lang } = useI18n();
  const description = langText(tool.description, lang);
  const { data: sections } = useSections();
  const section = sections?.find((s) => s.slug === tool.section);
  const sectionLabel = section ? (lang === 'en' ? section.en : section.uz) : tool.section;
  const commandCount = tool.categories.reduce((n, c) => n + c.command_count, 0);
  const action =
    'inline-flex h-9 items-center gap-1.5 rounded-md border border-border bg-surface-2 px-3 text-sm text-text transition-colors hover:border-primary print:hidden';
  const iconAction =
    'inline-flex h-9 w-9 items-center justify-center rounded-md border border-border bg-surface-2 text-text-muted transition-colors hover:border-primary hover:text-text';
  return (
    <div className="space-y-5 border-b border-border pb-6">
      <div className="tb-card flex flex-col gap-6 rounded-xl border border-border bg-surface p-5 sm:flex-row sm:p-6">
        <ToolIcon slug={tool.slug} name={tool.name} size={112} className="self-start" />
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="text-3xl font-semibold text-text">{tool.name}</h1>
            <Badge>{sectionLabel}</Badge>
          </div>
          {description && <p className="mt-2 max-w-3xl text-base text-text-muted">{description}</p>}
          <dl className="mt-3 flex flex-wrap gap-x-6 gap-y-1 text-sm text-text-muted">
            <div className="flex gap-1.5">
              <dt>{t('tool.stat_commands')}:</dt>
              <dd className="font-medium text-text">{commandCount}</dd>
            </div>
            <div className="flex gap-1.5">
              <dt>{t('tool.stat_categories')}:</dt>
              <dd className="font-medium text-text">{tool.categories.length}</dd>
            </div>
            <div className="flex gap-1.5">
              <dt>{t('form.os')}:</dt>
              <dd className="font-medium text-text">
                {tool.os.map((o) => t(osKey(o))).join(', ')}
              </dd>
            </div>
          </dl>
          <div className="mt-4 flex flex-wrap items-center gap-2 print:hidden">
            <Link
              href={`/new?type=command&tool=${encodeURIComponent(tool.slug)}`}
              className="inline-flex h-9 items-center gap-1.5 rounded-md bg-primary px-3.5 text-sm font-medium text-primary-fg hover:opacity-90"
            >
              <Plus size={15} aria-hidden="true" />
              {t('command.new')}
            </Link>
            <Link href={`/import?tool=${encodeURIComponent(tool.slug)}`} className={action}>
              <FileJson size={15} aria-hidden="true" />
              {t('add.import')}
            </Link>
            <Link href={`/edit?tool=${encodeURIComponent(tool.slug)}`} className={action}>
              <Pencil size={15} aria-hidden="true" />
              {t('tool.edit')}
            </Link>
            <span className="mx-1 hidden h-6 w-px bg-border sm:inline-block" aria-hidden="true" />
            {tool.homepage && (
              <Tooltip label={t('tool.homepage')}>
                <a
                  href={tool.homepage}
                  target="_blank"
                  rel="noreferrer noopener"
                  aria-label={t('tool.homepage')}
                  className={iconAction}
                >
                  <ExternalLink size={16} aria-hidden="true" />
                </a>
              </Tooltip>
            )}
            {tool.repo && (
              <Tooltip label={t('tool.repo')}>
                <a
                  href={tool.repo}
                  target="_blank"
                  rel="noreferrer noopener"
                  aria-label={t('tool.repo')}
                  className={iconAction}
                >
                  <FolderGit2 size={16} aria-hidden="true" />
                </a>
              </Tooltip>
            )}
            <Tooltip label={t('tool.save_pdf')}>
              <button
                type="button"
                onClick={() => window.print()}
                aria-label={t('tool.save_pdf')}
                className={iconAction}
              >
                <Printer size={16} aria-hidden="true" />
              </button>
            </Tooltip>
          </div>
        </div>
      </div>
      {tool.install && tool.install.length > 0 && <InstallTabs install={tool.install} />}
    </div>
  );
}
