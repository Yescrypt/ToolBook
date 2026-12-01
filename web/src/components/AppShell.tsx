// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import type { ReactNode } from 'react';
import { useI18n } from '@/lib/i18n';
import { useKeyboardShortcuts } from '@/hooks/useKeyboardShortcuts';
import { useServerHealth } from '@/hooks/useServerHealth';
import { Drawer } from '@/components/ui/Drawer';
import { Sidebar, SidebarContent } from './Sidebar';
import { Topbar } from './Topbar';
import { Footer } from './Footer';
import { KeyboardShortcutsModal } from './KeyboardShortcutsModal';

export function AppShell({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const { shortcutsOpen, setShortcutsOpen } = useKeyboardShortcuts();
  const { unreachable } = useServerHealth();

  return (
    <div className="flex min-h-screen">
      <div className="print:hidden">
        <Sidebar />
      </div>
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} title={t('app.name')}>
        <SidebarContent />
      </Drawer>
      <div className="flex min-h-screen flex-1 flex-col">
        <div className="print:hidden">
          <Topbar onMenuClick={() => setDrawerOpen(true)} />
        </div>
        {unreachable && (
          <div className="bg-risk-attack px-4 py-2 text-center text-sm text-primary-fg print:hidden" role="alert">
            {t('server.unreachable')}
          </div>
        )}
        <main className="mx-auto w-full max-w-(--content-max-width) flex-1 px-4 py-6 print:max-w-none">
          {children}
        </main>
        <div className="print:hidden">
          <Footer />
        </div>
      </div>
      <KeyboardShortcutsModal open={shortcutsOpen} onClose={() => setShortcutsOpen(false)} />
    </div>
  );
}
