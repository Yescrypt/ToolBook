// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

'use client';

import { Suspense, useEffect, useState } from 'react';
import Link from 'next/link';
import { usePathname, useSearchParams } from 'next/navigation';
import clsx from 'clsx';
import {
  Crosshair,
  History,
  Info,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
  Star,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { LayoutGrid } from 'lucide-react';
import { DownloadLinks } from './DownloadLinks';
import { SocialLinks } from './SocialLinks';
import { useI18n } from '@/lib/i18n';
import { SIDEBAR_STORAGE_KEY } from '@/lib/theme';
import { useSections, useTools } from '@/hooks/useTools';
import { SECTION_ICONS, sectionHref } from './sectionIcons';

const LIBRARY_NAV = [
  { href: '/favorites', icon: Star, key: 'nav.favorites' },
  { href: '/history', icon: History, key: 'nav.history' },
  { href: '/targets', icon: Crosshair, key: 'targets.title' },
  { href: '/settings', icon: Settings, key: 'nav.settings' },
  { href: '/about', icon: Info, key: 'nav.about' },
] as const;

function stripSlash(p: string): string {
  return p.length > 1 && p.endsWith('/') ? p.slice(0, -1) : p;
}

function NavItem({
  href,
  icon: Icon,
  label,
  active,
  count,
}: {
  href: string;
  icon: LucideIcon;
  label: string;
  active: boolean;
  count?: number;
}) {
  return (
    <Link
      href={href}
      title={label}
      aria-current={active ? 'page' : undefined}
      className={clsx(
        'tb-sidebar-item group relative flex items-center gap-3 rounded-full px-3 py-2 text-sm transition-colors duration-150',
        active
          ? 'border border-border bg-surface-2 text-text shadow-[inset_0_1px_0_color-mix(in_srgb,var(--color-text)_6%,transparent)]'
          : 'border border-transparent text-text-muted hover:bg-surface-2/70 hover:text-text',
      )}
    >
      <span
        aria-hidden="true"
        className={clsx(
          'absolute top-1.5 bottom-1.5 left-0 w-0.5 rounded-full bg-primary transition-opacity duration-150',
          active ? 'opacity-100' : 'opacity-0',
        )}
      />
      <Icon
        size={18}
        aria-hidden="true"
        className={clsx('shrink-0', active ? 'text-primary' : 'group-hover:text-primary')}
      />
      <span className="tb-sidebar-label min-w-0 flex-1 truncate">{label}</span>
      {count !== undefined && count > 0 && (
        <span className="tb-sidebar-label rounded-sm bg-surface-2 px-1.5 font-mono text-[0.7rem] text-text-muted">
          {count}
        </span>
      )}
    </Link>
  );
}

function NavList({ path, section }: { path: string; section: string | null }) {
  const { t, lang } = useI18n();
  const { data: sections } = useSections();
  const { data: all } = useTools('', '', 1);

  return (
    <>
      <p className="tb-sidebar-label tb-eyebrow mt-2 mb-1 px-3">{t('sidebar.sections')}</p>
      <NavItem
        href={sectionHref('all')}
        icon={LayoutGrid}
        label={t('sidebar.all')}
        active={path === '/section' && section === 'all'}
        count={all?.total}
      />
      {sections?.map((s) => {
        const href = sectionHref(s.slug);
        const active =
          s.slug === 'workflows'
            ? path.startsWith('/workflow')
            : path === '/section' && section === s.slug;
        return (
          <NavItem
            key={s.slug}
            href={href}
            icon={SECTION_ICONS[s.slug] ?? Info}
            label={lang === 'en' ? s.en : s.uz}
            active={active}
            count={s.slug === 'workflows' ? undefined : s.tool_count}
          />
        );
      })}
      <p className="tb-sidebar-label tb-eyebrow mt-5 mb-1 px-3">{t('sidebar.library')}</p>
      {LIBRARY_NAV.map(({ href, icon, key }) => (
        <NavItem key={href} href={href} icon={icon} label={t(key)} active={path === href} />
      ))}
    </>
  );
}

function NavListWithParams() {
  const path = stripSlash(usePathname() ?? '/');
  const section = useSearchParams()?.get('s') ?? null;
  return <NavList path={path} section={section} />;
}

function Brand() {
  const { t } = useI18n();
  return (
    <Link
      href="/"
      title={t('app.name')}
      className="tb-sidebar-item mb-4 flex items-center gap-3 px-3 py-1"
    >
      <span
        aria-hidden="true"
        className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-primary font-mono text-sm font-semibold text-primary-fg shadow-[0_0_24px_var(--color-glow)]"
      >
        &gt;_
      </span>
      <span className="tb-sidebar-label flex min-w-0 flex-col leading-tight">
        <span className="text-base font-medium tracking-tight text-text">{t('app.name')}</span>
        <span className="truncate text-[0.7rem] text-text-muted">{t('app.tagline')}</span>
      </span>
    </Link>
  );
}

export function SidebarContent() {
  const { t } = useI18n();
  const path = stripSlash(usePathname() ?? '/');
  return (
    <nav
      aria-label={t('app.name')}
      className="tb-scroll flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto overflow-x-hidden"
    >
      <Brand />
      <Suspense fallback={<NavList path={path} section={null} />}>
        <NavListWithParams />
      </Suspense>
    </nav>
  );
}

function CollapseToggle() {
  const { t } = useI18n();
  const [collapsed, setCollapsed] = useState(false);

  useEffect(() => {
    // Syncs with the attribute the inline init script already applied.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setCollapsed(document.documentElement.getAttribute('data-sidebar') === 'collapsed');
  }, []);

  function toggle() {
    const next = !collapsed;
    setCollapsed(next);
    const root = document.documentElement;
    if (next) root.setAttribute('data-sidebar', 'collapsed');
    else root.removeAttribute('data-sidebar');
    try {
      window.localStorage.setItem(SIDEBAR_STORAGE_KEY, next ? 'collapsed' : 'expanded');
    } catch {
      // storage unavailable (private mode) — the toggle still works for this page
    }
  }

  const label = t(collapsed ? 'sidebar.expand' : 'sidebar.collapse');
  const Icon = collapsed ? PanelLeftOpen : PanelLeftClose;
  return (
    <button
      type="button"
      onClick={toggle}
      aria-expanded={!collapsed}
      aria-label={label}
      title={label}
      className="tb-sidebar-item mt-2 flex items-center gap-3 rounded-md px-3 py-2 text-sm text-text-muted transition-colors duration-150 hover:bg-surface-2 hover:text-text"
    >
      <Icon size={18} aria-hidden="true" className="shrink-0" />
      <span className="tb-sidebar-label">{label}</span>
    </button>
  );
}

export function Sidebar() {
  return (
    <aside className="tb-sidebar tb-slide-in tb-card sticky top-0 z-20 hidden h-screen shrink-0 flex-col border-r border-border bg-surface/80 p-3 backdrop-blur-md lg:flex">
      <SidebarContent />
      <div className="border-t border-border pt-1">
        <DownloadLinks />
        <SocialLinks />
        <CollapseToggle />
      </div>
    </aside>
  );
}
