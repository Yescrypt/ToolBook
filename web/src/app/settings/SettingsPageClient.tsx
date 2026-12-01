// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { useRef, useState } from 'react';
import Link from 'next/link';
import { Download, Upload } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { API_BASE } from '@/lib/api';
import { useImportBackup } from '@/hooks/useBackup';
import type { ImportReport } from '@/hooks/useBackup';
import { Button } from '@/components/ui/Button';
import { Checkbox } from '@/components/ui/Checkbox';
import { useToast } from '@/components/ui/Toast';

function BackupExport() {
  const { t } = useI18n();
  const [includeLocalOnly, setIncludeLocalOnly] = useState(false);

  return (
    <div className="space-y-3 rounded-lg border border-border bg-surface p-4">
      <h2 className="font-medium text-text">{t('settings.backup_export_title')}</h2>
      <Checkbox
        label={t('settings.include_local_only')}
        checked={includeLocalOnly}
        onChange={(e) => setIncludeLocalOnly(e.target.checked)}
      />
      {includeLocalOnly && <p className="text-xs text-risk-noisy">{t('settings.include_local_only_warning')}</p>}
      <a
        href={`${API_BASE}/export/backup?include_local_only=${includeLocalOnly ? '1' : '0'}`}
        className="inline-flex h-9 items-center gap-1.5 rounded-md bg-primary px-3 text-sm font-medium text-primary-fg hover:opacity-90"
      >
        <Download size={16} aria-hidden="true" />
        {t('settings.download_backup')}
      </a>
    </div>
  );
}

function ReportSummary({ report }: { report: ImportReport }) {
  const { t } = useI18n();
  return (
    <ul className="space-y-1 text-sm text-text-muted">
      <li>
        {t('settings.tools_added')}: {report.tools_added} · {t('settings.tools_updated')}: {report.tools_updated}
      </li>
      <li>
        {t('settings.workflows_added')}: {report.workflows_added} · {t('settings.workflows_updated')}: {report.workflows_updated}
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

function BackupImport() {
  const { t } = useI18n();
  const { show } = useToast();
  const fileRef = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<ImportReport | null>(null);
  const importBackup = useImportBackup();

  function handleFile(f: File | undefined) {
    if (!f) return;
    setFile(f);
    setPreview(null);
    importBackup.mutate(
      { file: f, dryRun: true },
      { onSuccess: setPreview, onError: () => show(t('error.load_failed')) },
    );
  }

  function handleApply() {
    if (!file) return;
    importBackup.mutate(
      { file, dryRun: false },
      {
        onSuccess: () => {
          show(t('settings.import_applied'));
          setFile(null);
          setPreview(null);
        },
        onError: () => show(t('error.load_failed')),
      },
    );
  }

  return (
    <div className="space-y-3 rounded-lg border border-border bg-surface p-4">
      <h2 className="font-medium text-text">{t('settings.backup_import_title')}</h2>
      <Button type="button" variant="secondary" onClick={() => fileRef.current?.click()}>
        <Upload size={16} aria-hidden="true" />
        {t('settings.choose_backup_file')}
      </Button>
      <input ref={fileRef} type="file" accept=".zip" className="hidden" onChange={(e) => handleFile(e.target.files?.[0])} />
      {preview && (
        <div className="space-y-2">
          <ReportSummary report={preview} />
          <Button onClick={handleApply} disabled={importBackup.isPending}>
            {t('settings.apply_import')}
          </Button>
        </div>
      )}
    </div>
  );
}

export function SettingsPageClient() {
  const { t } = useI18n();
  return (
    <div className="max-w-xl space-y-6">
      <h1 className="text-xl font-semibold text-text">{t('nav.settings')}</h1>
      <BackupExport />
      <BackupImport />
      <p className="text-sm text-text-muted">
        {t('settings.placeholder_defaults_hint')}{' '}
        <Link href="/targets" className="text-secondary hover:underline">
          {t('targets.title')}
        </Link>
      </p>
    </div>
  );
}
