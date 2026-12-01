// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { Menu, Search } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSyncStatus } from '@/hooks/useSync';
import { Input } from '@/components/ui/Input';
import { IconButton } from '@/components/ui/IconButton';
import { ThemeToggle } from './ThemeToggle';
import { LangToggle } from './LangToggle';
import { TargetBar } from './TargetBar';

export const SEARCH_INPUT_ID = 'topbar-search';

// A small dot next to Settings when the last GitHub sync failed (SPEC §13.2).
function SyncWarningDot() {
  const { t } = useI18n();
  const status = useSyncStatus(true);
  if (status.data?.last?.status !== 'error') return null;
  return (
    <Link
      href="/settings"
      title={t('sync.warning')}
      aria-label={t('sync.warning')}
      className="h-2 w-2 rounded-full bg-risk-attack"
    />
  );
}

export function Topbar({ onMenuClick }: { onMenuClick: () => void }) {
  const { t } = useI18n();
  const router = useRouter();
  const [value, setValue] = useState('');

  function handleKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter' && value.trim() !== '') {
      router.push(`/search?q=${encodeURIComponent(value.trim())}`);
    } else if (e.key === 'Escape') {
      e.currentTarget.blur();
    }
  }

  return (
    <header className="flex items-center gap-3 border-b border-border bg-surface px-3 py-2">
      <IconButton aria-label={t('sidebar.toggle_open')} onClick={onMenuClick} className="lg:hidden">
        <Menu size={20} />
      </IconButton>
      <div className="relative flex-1">
        <Search
          size={16}
          className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-text-muted"
          aria-hidden="true"
        />
        <Input
          id={SEARCH_INPUT_ID}
          name="search"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          onKeyDown={handleKeyDown}
          aria-label={t('topbar.search_placeholder')}
          placeholder={t('topbar.search_placeholder')}
          className="pl-9"
        />
      </div>
      <TargetBar />
      <SyncWarningDot />
      <ThemeToggle />
      <LangToggle />
      <Link
        href="/new"
        className="inline-flex h-8 items-center justify-center rounded-md bg-primary px-3 text-sm font-medium text-primary-fg hover:opacity-90"
      >
        {t('topbar.add')}
      </Link>
    </header>
  );
}
