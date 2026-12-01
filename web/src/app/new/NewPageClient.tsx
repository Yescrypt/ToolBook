// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { PackagePlus } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { CommandForm } from '@/components/CommandForm';
import { ToolForm } from './ToolForm';

function TypeChooser() {
  const { t } = useI18n();
  return (
    <div className="flex max-w-md flex-col gap-3">
      <h1 className="text-xl font-semibold text-text">{t('new.choose_title')}</h1>
      <Link
        href="/new?type=tool"
        className="flex items-center gap-3 rounded-lg border border-border bg-surface p-4 hover:bg-surface-2"
      >
        <PackagePlus size={20} aria-hidden="true" />
        <span>{t('tool.new')}</span>
      </Link>
      <p className="text-sm text-text-muted">{t('new.choose_command_hint')}</p>
    </div>
  );
}

export function NewPageClient() {
  const searchParams = useSearchParams();
  const type = searchParams.get('type');
  const tool = searchParams.get('tool') ?? '';

  if (type === 'tool') return <ToolForm />;
  if (type === 'command' && tool) return <CommandForm toolSlug={tool} />;
  return <TypeChooser />;
}
