// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { usePathname } from 'next/navigation';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { useI18n } from '@/lib/i18n';
import { useKeyboardShortcuts } from '@/hooks/useKeyboardShortcuts';
import { useServerHealth } from '@/hooks/useServerHealth';
import { Drawer } from '@/components/ui/Drawer';
import { Sidebar, SidebarContent } from './Sidebar';
import { Topbar } from './Topbar';
import { Footer } from './Footer';
import { UpdateBanner } from './UpdateBanner';
import { WhatsNew } from './WhatsNew';
import { BackupReminder } from './BackupReminder';
import { LangToggle } from './LangToggle';
import { KeyboardShortcutsModal } from './KeyboardShortcutsModal';

export function AppShell({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  // the map page uses the whole area under the top bar, edge to edge
  const bleed = (usePathname() ?? '').replace(/\/$/, '') === '/map';
  const [drawerOpen, setDrawerOpen] = useState(false);
  const { shortcutsOpen, setShortcutsOpen } = useKeyboardShortcuts();
  const { unreachable } = useServerHealth();

  return (
    <div className="relative flex min-h-screen">
      <WhatsNew />
      <div className="tb-glow print:hidden" aria-hidden="true" />
      <div className="contents print:hidden">
        <Sidebar />
      </div>
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} title={t('app.name')}>
        <div className="flex h-full flex-col">
          <SidebarContent />
          <div className="mt-3 border-t border-border pt-3 sm:hidden">
            <LangToggle />
          </div>
        </div>
      </Drawer>
      {/* min-w-0 lets wide children (category tabs, long commands) scroll
          inside their own box instead of pushing the whole page sideways. */}
      <div className="flex min-h-screen min-w-0 flex-1 flex-col overflow-x-clip">
        <div className="sticky top-0 z-30 print:hidden">
          <Topbar onMenuClick={() => setDrawerOpen(true)} />
        </div>
        <UpdateBanner />
        <BackupReminder />
        {unreachable && (
          <div
            className="bg-risk-attack px-4 py-2 text-center text-sm text-primary-fg print:hidden"
            role="alert"
          >
            {t('server.unreachable')}
          </div>
        )}
        <main
          className={
            bleed
              ? 'relative flex w-full flex-1 flex-col'
              : 'mx-auto w-full max-w-(--content-max-width) flex-1 px-4 py-6 print:max-w-none'
          }
        >
          {children}
        </main>
        {!bleed && (
          <div className="print:hidden">
            <Footer />
          </div>
        )}
      </div>
      <KeyboardShortcutsModal open={shortcutsOpen} onClose={() => setShortcutsOpen(false)} />
    </div>
  );
}
