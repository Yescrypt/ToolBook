// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import type { ReactNode } from 'react';
import { useI18n } from '@/lib/i18n';
import { Drawer } from '@/components/ui/Drawer';
import { Sidebar, SidebarContent } from './Sidebar';
import { Topbar } from './Topbar';
import { Footer } from './Footer';

export function AppShell({ children }: { children: ReactNode }) {
  const { t } = useI18n();
  const [drawerOpen, setDrawerOpen] = useState(false);

  return (
    <div className="flex min-h-screen">
      <Sidebar />
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} title={t('app.name')}>
        <SidebarContent />
      </Drawer>
      <div className="flex min-h-screen flex-1 flex-col">
        <Topbar onMenuClick={() => setDrawerOpen(true)} />
        <main className="mx-auto w-full max-w-(--content-max-width) flex-1 px-4 py-6">
          {children}
        </main>
        <Footer />
      </div>
    </div>
  );
}
