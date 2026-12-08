// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { Suspense, useEffect, useState } from 'react';
import Link from 'next/link';
import { usePathname, useSearchParams } from 'next/navigation';
import { Logo } from './Logo';
import clsx from 'clsx';
import {
  ChevronDown,
  Crosshair,
  History,
  Info,
  LayoutGrid,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
  Star,
  StickyNote,
  Waypoints,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { DownloadLinks } from './DownloadLinks';
import { SocialLinks } from './SocialLinks';
import { useI18n } from '@/lib/i18n';
import { SIDEBAR_STORAGE_KEY } from '@/lib/theme';
import { useSections, useTools } from '@/hooks/useTools';
import { SECTION_ICONS, groupSections, sectionHref } from './sectionIcons';

const LIBRARY_NAV = [
  { href: '/map', icon: Waypoints, key: 'nav.map', hue: 38 },
  { href: '/favorites', icon: Star, key: 'nav.favorites', hue: 48 },
  { href: '/history', icon: History, key: 'nav.history', hue: 205 },
  { href: '/notes', icon: StickyNote, key: 'nav.notes', hue: 265 },
  { href: '/targets', icon: Crosshair, key: 'targets.title', hue: 5 },
  { href: '/settings', icon: Settings, key: 'nav.settings', hue: 220 },
  { href: '/about', icon: Info, key: 'nav.about', hue: 175 },
] as const;

const tint = (hue: number) => `hsl(${hue} 72% 64%)`;

/** The desktop sidebar is collapsed to the icon rail (attribute set on <html>). */
function railMode(): boolean {
  return document.documentElement.getAttribute('data-sidebar') === 'collapsed';
}

function stripSlash(p: string): string {
  return p.length > 1 && p.endsWith('/') ? p.slice(0, -1) : p;
}

function NavItem({
  href,
  icon: Icon,
  label,
  active,
  count,
  hue,
  branch,
  onNavigate,
}: {
  onNavigate?: () => void;
  href: string;
  icon?: LucideIcon;
  label: string;
  active: boolean;
  count?: number;
  hue?: number;
  /** child of a group: draws the tree branch and a colored dot instead of an icon */
  branch?: boolean;
}) {
  const color = hue !== undefined ? tint(hue) : undefined;
  return (
    <div className={clsx('relative', branch && 'tb-branch')}>
      {branch && (
        <span
          aria-hidden="true"
          className="tb-branch-line pointer-events-none absolute -left-3 -top-1 h-[calc(50%+0.25rem)] w-3 rounded-bl-lg border-b border-l border-border"
        />
      )}
      <Link
        href={href}
        title={label}
        data-tip={label}
        onClick={onNavigate}
        aria-current={active ? 'page' : undefined}
        className={clsx(
          'tb-sidebar-item group relative flex items-center gap-3 rounded-full border text-sm transition-colors duration-200',
          branch ? 'px-3 py-1.5' : 'px-3 py-2',
          active
            ? 'border-border bg-surface-2/90 text-text shadow-[inset_0_1px_0_color-mix(in_srgb,var(--color-text)_8%,transparent),0_0_18px_-6px_var(--item-glow,transparent)]'
            : 'border-transparent text-text-muted hover:bg-surface-2/60 hover:text-text',
        )}
        style={{ ['--item-glow' as string]: color }}
      >
        {branch ? (
          <span
            aria-hidden="true"
            className="h-2 w-2 shrink-0 rounded-full transition-transform duration-200 group-hover:scale-125"
            style={{ background: color, boxShadow: active ? `0 0 8px ${color}` : undefined }}
          />
        ) : (
          Icon && (
            <Icon
              size={18}
              aria-hidden="true"
              className="shrink-0 transition-transform duration-200 group-hover:scale-110"
              style={{ color }}
            />
          )
        )}
        <span className="tb-sidebar-label min-w-0 flex-1 truncate">{label}</span>
        {count !== undefined && count > 0 && (
          <span className="tb-sidebar-label rounded-sm bg-surface-2 px-1.5 font-mono text-[0.7rem] text-text-muted">
            {count}
          </span>
        )}
      </Link>
    </div>
  );
}

function SidebarGroup({
  group,
  label,
  count,
  open,
  active,
  onToggle,
  children,
}: {
  group: { key: string; icon: LucideIcon; hue: number };
  label: string;
  count: number;
  open: boolean;
  /** one of its sections is the current page */
  active: boolean;
  onToggle: () => void;
  children: React.ReactNode;
}) {
  const Icon = group.icon;
  return (
    <div className="tb-group">
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={open}
        title={label}
        data-tip={label}
        data-active={active || undefined}
        className={clsx(
          'tb-group-head tb-sidebar-item group flex w-full items-center gap-3 rounded-full border px-3 py-2 text-sm transition-colors duration-200',
          open
            ? 'border-border bg-surface-2/50 text-text'
            : 'border-transparent text-text-muted hover:bg-surface-2/60 hover:text-text',
        )}
      >
        <Icon
          size={18}
          aria-hidden="true"
          className="shrink-0 transition-transform duration-200 group-hover:scale-110"
          style={{ color: tint(group.hue) }}
        />
        <span className="tb-sidebar-label min-w-0 flex-1 truncate text-left">{label}</span>
        <span className="tb-sidebar-label rounded-sm bg-surface-2 px-1.5 font-mono text-[0.7rem] text-text-muted">
          {count}
        </span>
        <ChevronDown
          size={14}
          aria-hidden="true"
          className={clsx(
            'tb-sidebar-label shrink-0 transition-transform duration-500 ease-in-out',
            open && 'rotate-180',
          )}
        />
      </button>
      {/* grid-rows 0fr -> 1fr animates the height without measuring it */}
      <div
        className={clsx(
          'tb-group-wrap grid transition-[grid-template-rows,opacity] duration-500 ease-in-out',
          open ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0',
        )}
      >
        <div className="overflow-hidden" inert={!open}>
          <div className="tb-group-children ml-[1.6rem] flex flex-col pt-1 pb-1 pl-3">
            {children}
          </div>
        </div>
      </div>
    </div>
  );
}

function NavList({ path, section }: { path: string; section: string | null }) {
  const { t, lang } = useI18n();
  const { data: sections } = useSections();
  const { data: all } = useTools('', '', 1);
  const groups = groupSections(sections ?? []);
  const isActive = (slug: string) =>
    slug === 'workflows' ? path.startsWith('/workflow') : path === '/section' && section === slug;
  const activeGroup = groups.find((g) => g.items.some((s) => isActive(s.slug)))?.group.key ?? null;
  // accordion: opening one group closes the others; following a link opens its group
  const [openGroup, setOpenGroup] = useState<string | null>(null);
  useEffect(() => {
    // in the collapsed rail an open group is a flyout, so it must not pop open on its own
    if (activeGroup && !railMode())
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setOpenGroup(activeGroup);
  }, [activeGroup]);
  useEffect(() => {
    // rail flyouts close on a click outside them or on Escape
    function onDown(e: MouseEvent) {
      if (railMode() && !(e.target as Element).closest?.('.tb-group')) setOpenGroup(null);
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape' && railMode()) setOpenGroup(null);
    }
    document.addEventListener('mousedown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, []);

  return (
    <>
      <p className="tb-sidebar-label tb-eyebrow mt-2 mb-1 px-3">{t('sidebar.sections')}</p>
      <NavItem
        href={sectionHref('all')}
        icon={LayoutGrid}
        label={t('sidebar.all')}
        active={path === '/section' && section === 'all'}
        count={all?.total}
        hue={38}
      />
      {groups.map(({ group, items }) => (
        <SidebarGroup
          key={group.key}
          group={group}
          label={lang === 'en' ? group.en : group.uz}
          count={items.reduce(
            (n, s) => n + (s.slug === 'workflows' || s.slug === 'linux' ? 0 : s.tool_count),
            0,
          )}
          open={openGroup === group.key}
          active={group.key === activeGroup}
          onToggle={() => setOpenGroup((g) => (g === group.key ? null : group.key))}
        >
          {items.map((s, i) => (
            <NavItem
              onNavigate={() => railMode() && setOpenGroup(null)}
              key={s.slug}
              href={sectionHref(s.slug)}
              label={lang === 'en' ? s.en : s.uz}
              active={isActive(s.slug)}
              count={s.slug === 'workflows' ? undefined : s.tool_count}
              hue={group.hue + i * 14}
              branch
            />
          ))}
        </SidebarGroup>
      ))}
      <p className="tb-sidebar-label tb-eyebrow mt-5 mb-1 px-3">{t('sidebar.library')}</p>
      {LIBRARY_NAV.map(({ href, icon, key, hue }) => (
        <NavItem
          key={href}
          href={href}
          icon={icon}
          label={t(key)}
          active={path === href}
          hue={hue}
        />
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
      <Logo animated className="h-9 w-9 shrink-0 drop-shadow-[0_0_14px_var(--color-glow)]" />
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
