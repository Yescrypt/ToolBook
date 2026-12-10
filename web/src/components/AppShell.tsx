// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useI18n } from '@/lib/i18n';
import { BleedContext } from '@/lib/bleed';
import { SIDEBAR_STORAGE_KEY } from '@/lib/theme';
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
  // Some pages (the tool map, the notes graph) want the whole area under
  // the top bar, edge to edge, no footer — they ask for it via useBleed().
  const [bleed, setBleed] = useState(false);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const { shortcutsOpen, setShortcutsOpen } = useKeyboardShortcuts();
  const { unreachable } = useServerHealth();

  useEffect(() => {
    // The theme script restores the saved sidebar width before hydration.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setSidebarCollapsed(document.documentElement.dataset.sidebar === 'collapsed');
  }, []);

  function changeSidebar(collapsed: boolean) {
    setSidebarCollapsed(collapsed);
    if (collapsed) document.documentElement.dataset.sidebar = 'collapsed';
    else delete document.documentElement.dataset.sidebar;
    try {
      window.localStorage.setItem(SIDEBAR_STORAGE_KEY, collapsed ? 'collapsed' : 'expanded');
    } catch {
      // Keep the in-page controls usable when storage is unavailable.
    }
  }

  return (
    <div className="relative flex min-h-screen">
      <WhatsNew />
      <div className="tb-glow print:hidden" aria-hidden="true" />
      <div className="contents print:hidden">
        <Sidebar collapsed={sidebarCollapsed} onCollapsedChange={changeSidebar} />
      </div>
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} title={t('app.name')}>
        <div className="flex h-full flex-col">
          <SidebarContent onNavigate={() => setDrawerOpen(false)} />
          <div className="mt-3 border-t border-border pt-3 sm:hidden">
            <LangToggle />
          </div>
        </div>
      </Drawer>
      {/* min-w-0 lets wide children (category tabs, long commands) scroll
          inside their own box instead of pushing the whole page sideways. */}
      <div className="flex min-h-screen min-w-0 flex-1 flex-col overflow-x-clip">
        <div className="sticky top-0 z-30 print:hidden">
          <Topbar
            drawerOpen={drawerOpen}
            onMenuClick={() => setDrawerOpen(!drawerOpen)}
            sidebarCollapsed={sidebarCollapsed}
            onSidebarToggle={() => changeSidebar(!sidebarCollapsed)}
          />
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
          <BleedContext.Provider value={setBleed}>{children}</BleedContext.Provider>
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
