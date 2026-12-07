// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { FileJson, PackagePlus, Plus, TerminalSquare } from 'lucide-react';
import { useI18n } from '@/lib/i18n';

/** The three ways to add data, shared by the topbar menu and the /new page. */
export function useAddOptions() {
  const { t } = useI18n();
  return [
    { href: '/new?type=tool', icon: PackagePlus, title: t('add.tool'), hint: t('add.tool_hint') },
    {
      href: '/new?type=command',
      icon: TerminalSquare,
      title: t('add.command'),
      hint: t('add.command_hint'),
    },
    { href: '/import', icon: FileJson, title: t('add.import'), hint: t('add.import_hint') },
  ] as const;
}

export function AddMenu() {
  const { t } = useI18n();
  const options = useAddOptions();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const pathname = usePathname();

  useEffect(() => {
    // The menu closes itself after navigating.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setOpen(false);
  }, [pathname]);

  useEffect(() => {
    if (!open) return;
    function onDown(e: MouseEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === 'Escape') setOpen(false);
    }
    document.addEventListener('mousedown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div ref={ref} className="relative">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        aria-haspopup="true"
        aria-label={t('topbar.add')}
        className="inline-flex h-9 shrink-0 items-center justify-center gap-1 rounded-full bg-primary px-2.5 text-sm font-medium text-primary-fg shadow-[0_0_20px_var(--color-glow)] transition-transform duration-150 hover:-translate-y-px hover:opacity-95 sm:px-3"
      >
        <Plus
          size={16}
          aria-hidden="true"
          className={open ? 'rotate-45 transition-transform' : 'transition-transform'}
        />
        <span className="hidden sm:inline">{t('topbar.add').replace(/^\+\s*/, '')}</span>
      </button>
      {open && (
        <div className="tb-rise absolute top-full right-0 z-40 mt-2 w-80 max-w-[calc(100vw-1.5rem)] rounded-lg border border-border bg-surface p-2 shadow-[var(--shadow-lift)]">
          <p className="tb-eyebrow px-3 pt-2 pb-1">{t('add.menu_title')}</p>
          <ul>
            {options.map(({ href, icon: Icon, title, hint }) => (
              <li key={href}>
                <Link
                  href={href}
                  className="group flex items-start gap-3 rounded-md px-3 py-2.5 transition-colors duration-150 hover:bg-surface-2"
                >
                  <span className="mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-border bg-surface-2 text-primary group-hover:border-primary/50">
                    <Icon size={16} aria-hidden="true" />
                  </span>
                  <span className="min-w-0">
                    <span className="block text-sm font-medium text-text">{title}</span>
                    <span className="block text-xs text-text-muted">{hint}</span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
