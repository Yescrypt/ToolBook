// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useI18n } from '@/lib/i18n';
import type { ImportReport } from '@/hooks/useBackup';

/** What a restore did (or, as a preview, would do) — shared by the .zip and GitHub restores. */
export function ReportSummary({ report }: { report: ImportReport }) {
  const { t } = useI18n();
  return (
    <ul className="space-y-1 text-sm text-text-muted">
      <li>
        {t('settings.tools_added')}: {report.tools_added} · {t('settings.tools_updated')}:{' '}
        {report.tools_updated}
      </li>
      <li>
        {t('settings.workflows_added')}: {report.workflows_added} ·{' '}
        {t('settings.workflows_updated')}: {report.workflows_updated}
      </li>
      <li>
        {t('settings.icons_restored')}: {report.icons_restored}
      </li>
      {report.local_only_restored && <li>{t('settings.local_only_restored')}</li>}
      {report.errors.length > 0 && (
        <li className="text-risk-attack">
          {report.errors.length} {t('settings.import_errors')}
        </li>
      )}
    </ul>
  );
}
