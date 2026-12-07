// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { ArrowRight } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useAllTools } from '@/hooks/useImport';
import { useAddOptions } from '@/components/AddMenu';
import { CommandForm } from '@/components/CommandForm';
import { Button } from '@/components/ui/Button';
import { Select } from '@/components/ui/Select';
import { ToolForm } from './ToolForm';

/** Step before the single-command form: which tool does it belong to? */
function ToolPicker() {
  const { t } = useI18n();
  const router = useRouter();
  const { data } = useAllTools();
  const [slug, setSlug] = useState('');
  return (
    <div className="tb-card tb-rise max-w-lg space-y-4 rounded-lg border border-border bg-surface p-6">
      <h1 className="text-2xl text-text">{t('add.command')}</h1>
      <label className="block text-sm text-text-muted">
        {t('new.pick_tool')}
        <Select value={slug} onChange={(e) => setSlug(e.target.value)} className="mt-1">
          <option value="">{t('new.pick_tool_placeholder')}</option>
          {data?.items.map((tool) => (
            <option key={tool.slug} value={tool.slug}>
              {tool.name}
            </option>
          ))}
        </Select>
        <span className="mt-1 block text-xs">{t('new.pick_tool_hint')}</span>
      </label>
      {data && data.items.length === 0 && (
        <p className="text-sm text-text-muted">{t('new.no_tools')}</p>
      )}
      <p className="text-sm text-text-muted">
        {t('new.tool_missing')}{' '}
        <Link href="/new?type=tool" className="text-primary hover:underline">
          {t('add.tool')}
        </Link>
      </p>
      <Button
        disabled={!slug}
        onClick={() => router.push(`/new?type=command&tool=${encodeURIComponent(slug)}`)}
      >
        {t('new.continue')}
      </Button>
    </div>
  );
}

function TypeChooser() {
  const { t } = useI18n();
  const options = useAddOptions();
  return (
    <div className="space-y-8">
      <header className="tb-rise">
        <p className="tb-eyebrow">{t('add.menu_title')}</p>
        <h1 className="mt-2 text-4xl text-text">{t('new.page_title')}</h1>
        <p className="mt-2 text-text-muted">{t('new.page_sub')}</p>
      </header>
      <div className="grid gap-4 md:grid-cols-3">
        {options.map(({ href, icon: Icon, title, hint }, i) => (
          <Link
            key={href}
            href={href}
            style={{ animationDelay: `${100 + i * 90}ms` }}
            className="tb-card tb-rise group relative flex flex-col gap-5 rounded-lg border border-border bg-surface p-6 transition-[transform,border-color,box-shadow] duration-200 hover:-translate-y-0.5 hover:border-primary/50 hover:shadow-lift"
          >
            <span className="flex items-start justify-between">
              <span className="inline-flex h-11 w-11 items-center justify-center rounded-md border border-border bg-surface-2 text-primary transition-colors group-hover:border-primary/50">
                <Icon size={22} aria-hidden="true" />
              </span>
              {href === '/import' && (
                <span className="rounded-full bg-primary/15 px-2.5 py-0.5 text-xs font-medium text-primary">
                  {t('new.badge_fast')}
                </span>
              )}
            </span>
            <span>
              <span className="flex items-center justify-between text-lg font-medium text-text">
                {title}
                <ArrowRight
                  size={16}
                  aria-hidden="true"
                  className="text-text-muted transition-transform duration-200 group-hover:translate-x-1 group-hover:text-primary"
                />
              </span>
              <span className="mt-1 block text-sm text-text-muted">{hint}</span>
            </span>
          </Link>
        ))}
      </div>
      <ul className="max-w-3xl space-y-2 rounded-lg border border-border bg-surface p-5 text-sm text-text-muted">
        <li className="font-medium text-text">{t('new.which_title')}</li>
        <li>• {t('new.which_one')}</li>
        <li>• {t('new.which_tool')}</li>
        <li>• {t('new.which_json')}</li>
      </ul>
    </div>
  );
}

export function NewPageClient() {
  const searchParams = useSearchParams();
  const type = searchParams.get('type');
  const tool = searchParams.get('tool') ?? '';

  if (type === 'tool') return <ToolForm />;
  if (type === 'command') return tool ? <CommandForm toolSlug={tool} /> : <ToolPicker />;
  return <TypeChooser />;
}
