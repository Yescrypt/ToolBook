// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useRef, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { PageHeader } from '@/components/ui/PageHeader';
import clsx from 'clsx';
import {
  DatabaseBackup,
  Download,
  GitBranch,
  LifeBuoy,
  RefreshCw,
  ShieldCheck,
  Upload,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { API_BASE, ApiError } from '@/lib/api';
import { useImportBackup } from '@/hooks/useBackup';
import type { ImportReport } from '@/hooks/useBackup';
import { Button } from '@/components/ui/Button';
import { CodeBlock } from '@/components/ui/CodeBlock';
import { HelpSection } from './HelpSection';
import { GithubSection } from './GithubSection';
import { SecuritySection } from './SecuritySection';
import { ReportSummary } from './ReportSummary';
import { Checkbox } from '@/components/ui/Checkbox';
import { Switch } from '@/components/ui/Switch';
import { useToast } from '@/components/ui/Toast';
import {
  useApplyUpdate,
  useCheckUpdateNow,
  useSetUpdateCheck,
  useUpdateInfo,
} from '@/hooks/useUpdate';

function BackupExport() {
  const { t } = useI18n();
  const [includeLocalOnly, setIncludeLocalOnly] = useState(false);

  return (
    <div className="space-y-3 rounded-lg border border-border bg-surface p-4">
      <h2 className="font-medium text-text">{t('settings.backup_export_title')}</h2>
      <p className="text-sm text-text-muted">{t('backup.catalogue_contents')}</p>
      <p className="text-sm text-text-muted">{t('backup.file_coverage')}</p>
      <CodeBlock code="toolbook backup NEW_DIRECTORY" />
      <Checkbox
        label={t('settings.include_local_only')}
        checked={includeLocalOnly}
        onChange={(e) => setIncludeLocalOnly(e.target.checked)}
      />
      {includeLocalOnly && (
        <p className="text-xs text-risk-noisy">{t('settings.include_local_only_warning')}</p>
      )}
      <a
        href={`${API_BASE}/export/backup?include_local_only=${includeLocalOnly ? '1' : '0'}`}
        className="inline-flex h-9 items-center gap-1.5 rounded-md bg-primary px-3 text-sm font-medium text-primary-fg hover:opacity-90"
      >
        <Download size={16} aria-hidden="true" />
        {t(includeLocalOnly ? 'backup.download_with_local' : 'backup.download_catalogue')}
      </a>
    </div>
  );
}

function BackupImport() {
  const { t } = useI18n();
  const { show, error } = useToast();
  const fileRef = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<ImportReport | null>(null);
  const importBackup = useImportBackup();

  function handleFile(f: File | undefined) {
    if (!f || importBackup.isPending) return;
    setFile(f);
    setPreview(null);
    importBackup.mutate(
      { file: f, dryRun: true },
      { onSuccess: setPreview, onError: () => error(t('error.load_failed')) },
    );
  }

  function handleApply() {
    if (!file || !preview || importBackup.isPending) return;
    importBackup.mutate(
      { file, dryRun: false },
      {
        onSuccess: (report) => {
          if (report.errors.length) {
            setPreview(report);
            error(t('settings.import_partial'));
            return;
          }
          show(t('settings.import_applied'));
          setFile(null);
          setPreview(null);
        },
        onError: () => error(t('error.load_failed')),
      },
    );
  }

  return (
    <div className="space-y-3 rounded-lg border border-border bg-surface p-4">
      <h2 className="font-medium text-text">{t('settings.backup_import_title')}</h2>
      <Button
        type="button"
        variant="secondary"
        onClick={() => fileRef.current?.click()}
        disabled={importBackup.isPending}
      >
        <Upload size={16} aria-hidden="true" />
        {t('settings.choose_backup_file')}
      </Button>
      <input
        ref={fileRef}
        type="file"
        accept=".zip"
        className="hidden"
        onChange={(event) => {
          const chosen = event.target.files?.[0];
          event.target.value = '';
          handleFile(chosen);
        }}
      />
      {preview && (
        <div className="space-y-2">
          <ReportSummary report={preview} />
          {preview.dry_run && (
            <Button onClick={handleApply} disabled={importBackup.isPending}>
              {t('settings.apply_import')}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}

function UpdateSection() {
  const { t } = useI18n();
  const { show, error } = useToast();
  const { data } = useUpdateInfo();
  const setCheck = useSetUpdateCheck();
  const checkNow = useCheckUpdateNow();
  const apply = useApplyUpdate();
  const info = data;
  return (
    <div className="space-y-3 rounded-lg border border-border bg-surface p-4">
      <h2 className="font-medium text-text">{t('update.title')}</h2>
      <Switch
        checked={data?.enabled ?? true}
        onChange={(v) => setCheck.mutate(v)}
        label={t('update.auto_check')}
      />
      <p className="text-xs text-text-muted">{t('update.privacy')}</p>
      <div className="flex flex-wrap items-center gap-3 text-sm">
        <Button
          variant="secondary"
          size="sm"
          disabled={checkNow.isPending}
          onClick={() =>
            checkNow.mutate(undefined, {
              onSuccess: (d) =>
                show(
                  d.check_error
                    ? t('update.check_failed')
                    : d.available
                      ? `${t('update.available')} v${d.latest}`
                      : t('update.up_to_date'),
                ),
              onError: () => error(t('error.load_failed')),
            })
          }
        >
          {t('update.check_now')}
        </Button>
        {info && (
          <span className="text-text-muted">
            v{info.current}
            {info.latest ? ` → v${info.latest}` : ''}
          </span>
        )}
      </div>
      {info?.available && (
        <div className="space-y-3 border-t border-border pt-3">
          {info.command && <CodeBlock code={info.command} />}
          <div className="flex flex-wrap items-center gap-3">
            {info.can_apply && (
              <Button
                size="sm"
                disabled={apply.isPending || apply.isSuccess}
                onClick={() =>
                  apply.mutate(undefined, {
                    onError: (err) =>
                      error(err instanceof ApiError ? err.message : t('error.load_failed')),
                  })
                }
              >
                {t(apply.isPending ? 'update.updating' : 'update.apply')}
              </Button>
            )}
            {info.release_url && (
              <a
                href={info.release_url}
                target="_blank"
                rel="noopener noreferrer"
                className="text-sm text-secondary hover:underline"
              >
                {t('update.whats_new')}
              </a>
            )}
          </div>
          {apply.isSuccess && (
            <p role="status" className="text-sm text-text-muted">
              {t('update.done')}
            </p>
          )}
        </div>
      )}
    </div>
  );
}

type SettingsTab = 'backup' | 'github' | 'updates' | 'security' | 'help';

const SETTINGS_TABS: { id: SettingsTab; icon: LucideIcon; key: string }[] = [
  { id: 'backup', icon: DatabaseBackup, key: 'settings.tab_backup' },
  { id: 'github', icon: GitBranch, key: 'settings.tab_github' },
  { id: 'updates', icon: RefreshCw, key: 'settings.tab_updates' },
  { id: 'security', icon: ShieldCheck, key: 'settings.tab_security' },
  { id: 'help', icon: LifeBuoy, key: 'settings.tab_help' },
];

export function SettingsPageClient() {
  const { t } = useI18n();
  const requestedTab = useSearchParams().get('tab');
  const [selectedTab, setTab] = useState<SettingsTab>();
  const tab = selectedTab ?? SETTINGS_TABS.find((item) => item.id === requestedTab)?.id ?? 'backup';
  return (
    <div className="space-y-6">
      <PageHeader title={t('nav.settings')} description={t('settings.sub')} />
      <div className="grid gap-6 md:grid-cols-[13rem_minmax(0,1fr)]">
        <nav
          role="tablist"
          aria-label={t('settings.nav_label')}
          className="flex gap-1 overflow-x-auto md:flex-col md:self-start"
        >
          {SETTINGS_TABS.map(({ id, icon: Icon, key }) => (
            <button
              key={id}
              type="button"
              role="tab"
              aria-selected={tab === id}
              onClick={() => setTab(id)}
              className={clsx(
                'flex items-center gap-2.5 rounded-md px-3 py-2 text-left text-sm font-medium whitespace-nowrap transition-colors',
                tab === id
                  ? 'bg-primary/15 text-text shadow-[inset_2px_0_0_var(--color-primary)]'
                  : 'text-text-muted hover:bg-surface-2 hover:text-text',
              )}
            >
              <Icon size={16} className={tab === id ? 'text-primary' : ''} aria-hidden="true" />
              {t(key)}
            </button>
          ))}
        </nav>
        <div className={clsx('min-w-0 space-y-5', tab === 'help' ? 'max-w-5xl' : 'max-w-3xl')}>
          {tab === 'backup' && (
            <div className="space-y-6">
              <p className="text-sm text-text-muted">{t('settings.backup_intro')}</p>
              <BackupExport />
              <BackupImport />
            </div>
          )}
          {tab === 'github' && <GithubSection />}
          {tab === 'updates' && <UpdateSection />}
          {tab === 'security' && <SecuritySection onOpenUpdates={() => setTab('updates')} />}
          {tab === 'help' && <HelpSection />}
          <p className="text-sm text-text-muted">
            {t('settings.placeholder_defaults_hint')}{' '}
            <Link href="/targets" className="text-secondary hover:underline">
              {t('targets.title')}
            </Link>
          </p>
        </div>
      </div>
    </div>
  );
}
