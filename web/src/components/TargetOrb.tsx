// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import Link from 'next/link';
import { useI18n } from '@/lib/i18n';
import { targetKey } from '@/lib/labels';
import { useActiveTarget } from '@/hooks/useTargets';

/** Glowing orb card: shows the active target, or invites setting one. */
export function TargetOrb() {
  const { t } = useI18n();
  const target = useActiveTarget();

  return (
    <div className="flex h-full flex-col items-center justify-center gap-4 text-center">
      <div className="tb-orb h-20 w-20" data-idle={target ? 'false' : 'true'} aria-hidden="true" />
      <div>
        <p className="tb-eyebrow">{t('dashboard.active_target')}</p>
        {target ? (
          <>
            <p className="font-numeral mt-2 max-w-full truncate text-2xl text-text">
              {target.value}
            </p>
            <p className="mt-1 text-xs text-text-muted">{t(targetKey(target.kind))}</p>
          </>
        ) : (
          <p className="mt-2 max-w-[16rem] text-sm text-text-muted">
            {t('dashboard.no_target_hint')}
          </p>
        )}
      </div>
      <Link
        href="/targets"
        className="inline-flex h-9 items-center rounded-full bg-primary px-4 text-sm font-semibold text-primary-fg shadow-[0_0_24px_var(--color-glow)] transition-transform duration-150 hover:-translate-y-px"
      >
        {target ? t('target.manage') : t('target.add')}
      </Link>
    </div>
  );
}
