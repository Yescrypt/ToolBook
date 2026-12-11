// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import Link from 'next/link';
import { DatabaseBackup, X } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { API_BASE } from '@/lib/api';
import { useBackupStatus } from '@/hooks/useBackupStatus';

const SNOOZE_KEY = 'toolbook.backup.snoozedUntil';
const SNOOZE_MS = 7 * 24 * 60 * 60 * 1000;

/** Nudges the user to save a backup file once they own data and have none. */
export function BackupReminder() {
  const { t } = useI18n();
  const { data } = useBackupStatus();
  const [snoozed, setSnoozed] = useState(() =>
    typeof window === 'undefined'
      ? false
      : Number(window.localStorage.getItem(SNOOZE_KEY) ?? 0) > Date.now(),
  );
  if (!data?.remind || snoozed) return null;

  return (
    <div
      role="status"
      className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-border bg-risk-noisy/10 px-4 py-2 text-sm print:hidden"
    >
      <DatabaseBackup size={16} className="text-risk-noisy" aria-hidden="true" />
      <span className="text-text">
        {t('backup.reminder').replace('{n}', String(data.user_commands + data.user_tools))}
      </span>
      <a
        href={`${API_BASE}/export/backup?include_local_only=0`}
        className="rounded-md bg-primary px-3 py-1 text-xs font-medium text-primary-fg"
      >
        {t('backup.download_catalogue')}
      </a>
      <Link href="/settings/" className="text-xs text-secondary hover:underline">
        {t('backup.local_options')}
      </Link>
      <button
        type="button"
        aria-label={t('update.dismiss')}
        onClick={() => {
          window.localStorage.setItem(SNOOZE_KEY, String(Date.now() + SNOOZE_MS));
          setSnoozed(true);
        }}
        className="ml-auto text-text-muted hover:text-text"
      >
        <X size={15} aria-hidden="true" />
      </button>
    </div>
  );
}
