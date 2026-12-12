// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useRef, useState } from 'react';
import type { KeyboardEvent } from 'react';
import Link from 'next/link';
import { ChevronDown, Crosshair, FileText, Globe, Network } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { targetKey } from '@/lib/labels';
import { useActivateTarget, useTargets } from '@/hooks/useTargets';
import { useTargetEntry } from '@/hooks/useTargetEntry';
import type { KindChoice } from '@/hooks/useTargetEntry';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Button } from '@/components/ui/Button';
import type { Target, TargetKind } from '@/lib/types';

export const TARGET_BAR_BUTTON_ID = 'target-bar-trigger';

const KIND_ICON: Record<TargetKind, typeof Globe> = {
  ip: Network,
  cidr: Network,
  domain: Globe,
  subdomain: Globe,
  url: Globe,
  file: FileText,
};

const QUICK_KINDS: Exclude<TargetKind, 'file'>[] = ['ip', 'domain', 'subdomain', 'url', 'cidr'];

export function TargetBar() {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const entry = useTargetEntry();
  const panelRef = useRef<HTMLDivElement>(null);
  const { data: targets } = useTargets();
  const activate = useActivateTarget();
  const active = targets?.find((item) => item.active) ?? null;
  const Icon = active ? KIND_ICON[active.kind] : Crosshair;

  function close() {
    setOpen(false);
  }

  function handleActivate(target: Target) {
    activate.mutate(target.id, { onSuccess: close });
  }

  function handleQuickAdd() {
    entry.submit((target) => activate.mutate(target.id, { onSuccess: close }));
  }

  function handleKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    if (e.key === 'Escape') close();
  }

  return (
    <div className="relative">
      <button
        id={TARGET_BAR_BUTTON_ID}
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-label={active?.value || t('target.none')}
        aria-expanded={open}
        aria-haspopup="true"
        className="flex h-9 items-center gap-2 rounded-md border border-border bg-surface/80 px-3 text-sm text-text transition-colors duration-150 hover:border-primary/50"
      >
        {active ? (
          <span className="relative flex h-2 w-2" aria-hidden="true">
            <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-risk-passive opacity-60 motion-reduce:hidden" />
            <span className="relative inline-flex h-2 w-2 rounded-full bg-risk-passive" />
          </span>
        ) : (
          <Icon size={14} aria-hidden="true" className="text-text-muted" />
        )}
        <span
          className={
            active
              ? 'max-w-[5.5rem] truncate font-mono text-xs sm:max-w-[10rem]'
              : 'hidden max-w-[10rem] truncate text-text-muted sm:inline'
          }
        >
          {active ? active.value : t('target.none')}
        </span>
        <ChevronDown size={12} aria-hidden="true" />
      </button>

      {open && (
        <>
          <button
            type="button"
            tabIndex={-1}
            aria-hidden="true"
            onClick={close}
            className="fixed inset-0 z-10 cursor-default"
          />
          <div
            ref={panelRef}
            onKeyDown={handleKeyDown}
            className="absolute right-0 top-full z-20 mt-1 w-80 rounded-md border border-border bg-surface p-3 shadow-[var(--shadow-card)]"
          >
            {targets && targets.length > 0 && (
              <ul className="mb-3 max-h-40 space-y-1 overflow-y-auto">
                {targets.map((item) => {
                  const ItemIcon = KIND_ICON[item.kind];
                  return (
                    <li key={item.id}>
                      <button
                        type="button"
                        onClick={() => handleActivate(item)}
                        aria-pressed={item.active}
                        className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-surface-2 aria-pressed:bg-primary/10"
                      >
                        <ItemIcon size={14} className="text-text-muted" aria-hidden="true" />
                        <span className="flex-1 truncate text-text">{item.value}</span>
                        {item.active && (
                          <span className="text-xs text-primary">{t('target.active_label')}</span>
                        )}
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}

            <div className="flex items-center gap-2">
              <div className="w-28 flex-none">
                <Select
                  value={entry.choice}
                  onChange={(e) => entry.setChoice(e.target.value as KindChoice)}
                  aria-label={t('target.kind_label')}
                  className="h-9"
                >
                  <option value="auto">{t('target.kind_auto')}</option>
                  {QUICK_KINDS.map((k) => (
                    <option key={k} value={k}>
                      {t(targetKey(k))}
                    </option>
                  ))}
                </Select>
              </div>
              <Input
                value={entry.value}
                onChange={(e) => entry.setValue(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleQuickAdd()}
                placeholder={t('target.value_placeholder')}
                aria-label={t('target.value_placeholder')}
                aria-invalid={entry.error ? true : undefined}
                spellCheck={false}
                autoCapitalize="off"
                autoComplete="off"
                className="h-9 flex-1 font-mono"
              />
            </div>
            {entry.error ? (
              <p className="mt-1 text-xs text-risk-attack" role="alert">
                {entry.error}
              </p>
            ) : (
              entry.choice === 'auto' &&
              entry.detected && (
                <p className="mt-1 text-xs text-text-muted">
                  {t('target.detected')}:{' '}
                  <span className="font-mono text-secondary">{t(targetKey(entry.detected))}</span>
                </p>
              )
            )}

            <div className="mt-3 flex items-center justify-between">
              <Button
                size="sm"
                variant="secondary"
                onClick={handleQuickAdd}
                disabled={entry.pending}
              >
                {t('target.add_cta')}
              </Button>
              <Link
                href="/targets"
                onClick={close}
                className="text-sm text-secondary hover:underline"
              >
                {t('target.manage')}
              </Link>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
