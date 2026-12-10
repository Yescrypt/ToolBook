// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import type { KeyboardEvent } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { Menu, PanelLeftClose, PanelLeftOpen, Search } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSyncStatus } from '@/hooks/useSync';
import { Input } from '@/components/ui/Input';
import { IconButton } from '@/components/ui/IconButton';
import { ThemeToggle } from './ThemeToggle';
import { LangToggle } from './LangToggle';
import { TargetBar } from './TargetBar';
import { AddMenu } from './AddMenu';

export const SEARCH_INPUT_ID = 'topbar-search';

// A small dot next to Settings when the last GitHub sync failed (SPEC §13.2).
function SyncWarningDot() {
  const { t } = useI18n();
  const status = useSyncStatus(true);
  if (status.data?.last?.status !== 'error' && status.data?.backup?.status !== 'error') return null;
  return (
    <Link
      href="/settings"
      title={t('sync.warning')}
      aria-label={t('sync.warning')}
      className="h-2 w-2 rounded-full bg-risk-attack"
    />
  );
}

export function Topbar({
  drawerOpen,
  onMenuClick,
  sidebarCollapsed,
  onSidebarToggle,
}: {
  drawerOpen: boolean;
  onMenuClick: () => void;
  sidebarCollapsed: boolean;
  onSidebarToggle: () => void;
}) {
  const { t } = useI18n();
  const router = useRouter();
  const [value, setValue] = useState('');
  const SidebarIcon = sidebarCollapsed ? PanelLeftOpen : PanelLeftClose;

  function handleKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter' && value.trim() !== '') {
      router.push(`/search?q=${encodeURIComponent(value.trim())}`);
    } else if (e.key === 'Escape') {
      e.currentTarget.blur();
    }
  }

  return (
    <header className="flex h-(--topbar-height) items-center gap-2 border-b border-border bg-bg/75 px-3 backdrop-blur-md sm:gap-3 sm:px-5">
      <div className="shrink-0 lg:hidden">
        <IconButton
          type="button"
          aria-label={t('sidebar.toggle_open')}
          aria-expanded={drawerOpen}
          onClick={onMenuClick}
        >
          <Menu size={20} aria-hidden="true" />
        </IconButton>
      </div>
      <div className="hidden shrink-0 lg:block">
        <IconButton
          type="button"
          size="sm"
          aria-label={t(sidebarCollapsed ? 'sidebar.expand' : 'sidebar.collapse')}
          aria-controls="desktop-sidebar"
          aria-expanded={!sidebarCollapsed}
          onClick={onSidebarToggle}
        >
          <SidebarIcon size={18} aria-hidden="true" />
        </IconButton>
      </div>
      <div className="relative min-w-0 flex-1">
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
      <div className="hidden sm:block">
        <LangToggle />
      </div>
      <AddMenu />
    </header>
  );
}
