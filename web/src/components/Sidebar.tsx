// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import Link from 'next/link';
import { History, Info, Settings, Star, Workflow } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSections } from '@/hooks/useTools';
import { SECTION_ICONS } from './sectionIcons';

const BOTTOM_NAV = [
  { href: '/favorites', icon: Star, key: 'nav.favorites' },
  { href: '/history', icon: History, key: 'nav.history' },
  { href: '/workflows', icon: Workflow, key: 'nav.workflows' },
  { href: '/settings', icon: Settings, key: 'nav.settings' },
  { href: '/about', icon: Info, key: 'nav.about' },
] as const;

export function SidebarContent() {
  const { t, lang } = useI18n();
  const { data: sections } = useSections();

  return (
    <nav aria-label={t('app.name')} className="flex h-full flex-col gap-1 overflow-y-auto">
      <Link href="/" className="mb-4 flex items-center gap-2 px-2 text-lg font-semibold text-text">
        {t('app.name')}
      </Link>
      {sections?.map((section) => {
        const Icon = SECTION_ICONS[section.slug] ?? Info;
        return (
          <Link
            key={section.slug}
            href={`/section?s=${section.slug}`}
            className="flex items-center gap-3 rounded-md px-2 py-2 text-sm text-text hover:bg-surface-2"
          >
            <Icon size={18} aria-hidden="true" />
            {lang === 'en' ? section.en : section.uz}
          </Link>
        );
      })}
      <hr className="my-2 border-border" />
      {BOTTOM_NAV.map(({ href, icon: Icon, key }) => (
        <Link
          key={href}
          href={href}
          className="flex items-center gap-3 rounded-md px-2 py-2 text-sm text-text hover:bg-surface-2"
        >
          <Icon size={18} aria-hidden="true" />
          {t(key)}
        </Link>
      ))}
    </nav>
  );
}

export function Sidebar() {
  return (
    <aside className="hidden w-60 shrink-0 border-r border-border bg-surface p-3 lg:block">
      <SidebarContent />
    </aside>
  );
}
