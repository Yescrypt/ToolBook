// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { useRef, useState } from 'react';
import type { KeyboardEvent } from 'react';
import Link from 'next/link';
import { ChevronDown, Crosshair, FileText, Globe, Network } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { targetKey } from '@/lib/labels';
import { useActivateTarget, useAddTarget, useTargets } from '@/hooks/useTargets';
import { validateTargetValue } from '@/lib/placeholders';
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

const QUICK_KINDS: TargetKind[] = ['ip', 'domain', 'url', 'cidr'];

export function TargetBar() {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [kind, setKind] = useState<TargetKind>('ip');
  const [value, setValue] = useState('');
  const [error, setError] = useState<string | null>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const { data: targets } = useTargets();
  const activate = useActivateTarget();
  const add = useAddTarget();
  const active = targets?.find((item) => item.active) ?? null;
  const Icon = active ? KIND_ICON[active.kind] : Crosshair;

  function close() {
    setOpen(false);
    setError(null);
  }

  function handleActivate(target: Target) {
    activate.mutate(target.id, { onSuccess: close });
  }

  function handleQuickAdd() {
    const trimmed = value.trim();
    const err = validateTargetValue(kind, trimmed);
    if (err) {
      setError(err);
      return;
    }
    add.mutate(
      { kind, value: trimmed },
      {
        onSuccess: (created) => {
          activate.mutate(created.id);
          setValue('');
          close();
        },
        onError: () => setError(t('error.load_failed')),
      },
    );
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
        aria-expanded={open}
        aria-haspopup="true"
        className="flex h-8 items-center gap-1.5 rounded-md border border-border bg-surface px-2.5 text-sm text-text hover:bg-surface-2"
      >
        <Icon size={14} aria-hidden="true" />
        <span className="max-w-[9rem] truncate">{active ? active.value : t('target.none')}</span>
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
                        {item.active && <span className="text-xs text-primary">{t('target.active_label')}</span>}
                      </button>
                    </li>
                  );
                })}
              </ul>
            )}

            <div className="flex items-center gap-2">
              <Select
                value={kind}
                onChange={(e) => setKind(e.target.value as TargetKind)}
                aria-label={t('target.kind_label')}
                className="h-9 w-28 flex-none"
              >
                {QUICK_KINDS.map((k) => (
                  <option key={k} value={k}>
                    {t(targetKey(k))}
                  </option>
                ))}
              </Select>
              <Input
                value={value}
                onChange={(e) => setValue(e.target.value)}
                onKeyDown={(e) => e.key === 'Enter' && handleQuickAdd()}
                placeholder={t('target.value_placeholder')}
                aria-label={t('target.value_placeholder')}
                className="h-9 flex-1"
              />
            </div>
            {error && <p className="mt-1 text-xs text-risk-attack">{error}</p>}

            <div className="mt-3 flex items-center justify-between">
              <Button size="sm" variant="secondary" onClick={handleQuickAdd}>
                {t('target.add_cta')}
              </Button>
              <Link href="/targets" onClick={close} className="text-sm text-secondary hover:underline">
                {t('target.manage')}
              </Link>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
