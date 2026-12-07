// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useRef, useState } from 'react';
import Link from 'next/link';
import { PageHeader } from '@/components/ui/PageHeader';
import clsx from 'clsx';
import { DatabaseBackup, Download, GitBranch, LifeBuoy, RefreshCw, Upload } from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { API_BASE } from '@/lib/api';
import { useImportBackup } from '@/hooks/useBackup';
import type { ImportReport } from '@/hooks/useBackup';
import {
  useClearGithubToken,
  useSetGithubToken,
  useSyncSettings,
  useSyncStatus,
  useTriggerSync,
  useUpdateSyncSettings,
} from '@/hooks/useSync';
import type { SyncSettingsInput } from '@/hooks/useSync';
import { Button } from '@/components/ui/Button';
import { HelpSection } from './HelpSection';
import { Checkbox } from '@/components/ui/Checkbox';
import { Input } from '@/components/ui/Input';
import { Switch } from '@/components/ui/Switch';
import { useToast } from '@/components/ui/Toast';
import { useCheckUpdateNow, useSetUpdateCheck, useUpdateInfo } from '@/hooks/useUpdate';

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
      {includeLocalOnly && (
        <p className="text-xs text-risk-noisy">{t('settings.include_local_only_warning')}</p>
      )}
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

function BackupImport() {
  const { t } = useI18n();
  const { show, error } = useToast();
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
      { onSuccess: setPreview, onError: () => error(t('error.load_failed')) },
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
        onError: () => error(t('error.load_failed')),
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
      <input
        ref={fileRef}
        type="file"
        accept=".zip"
        className="hidden"
        onChange={(e) => handleFile(e.target.files?.[0])}
      />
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

function SyncSettingsSection() {
  const { data } = useSyncSettings();
  if (!data) return null;
  // Keyed on the loaded settings so a later external change (e.g. another
  // tab) remounts the form with fresh initial state instead of fighting it.
  return <SyncSettingsForm key={JSON.stringify(data)} data={data} />;
}

function SyncSettingsForm({
  data,
}: {
  data: NonNullable<ReturnType<typeof useSyncSettings>['data']>;
}) {
  const { t } = useI18n();
  const { show, error } = useToast();
  const status = useSyncStatus(true);
  const update = useUpdateSyncSettings();
  const setToken = useSetGithubToken();
  const clearToken = useClearGithubToken();
  const triggerSync = useTriggerSync();

  const [draft, setDraft] = useState<SyncSettingsInput>({
    enabled: data.enabled,
    repo_path: data.repo_path,
    remote: data.remote,
    base: data.base,
    branch: data.branch,
    upstream: data.upstream,
    time: data.time,
  });
  const [tokenInput, setTokenInput] = useState('');

  function field<K extends keyof SyncSettingsInput>(key: K, value: SyncSettingsInput[K]) {
    setDraft((d) => ({ ...d, [key]: value }));
  }

  function handleSave() {
    update.mutate(draft, {
      onSuccess: () => show(t('targets.saved')),
      onError: () => error(t('error.load_failed')),
    });
  }

  function handleSetToken() {
    if (!tokenInput) return;
    setToken.mutate(tokenInput, {
      onSuccess: () => {
        setTokenInput('');
        show(t('sync.token_saved'));
      },
      onError: () => error(t('error.load_failed')),
    });
  }

  function handleSyncNow() {
    triggerSync.mutate(undefined, {
      onSuccess: () => show(t('sync.started')),
      onError: () => error(t('error.load_failed')),
    });
  }

  const last = status.data?.last;

  return (
    <div className="space-y-3 rounded-lg border border-border bg-surface p-4">
      <h2 className="font-medium text-text">{t('sync.title')}</h2>
      <Switch
        checked={draft.enabled ?? false}
        onChange={(v) => field('enabled', v)}
        label={t('sync.enabled')}
      />
      <label className="block text-sm text-text-muted">
        {t('sync.repo_path')}
        <Input
          value={draft.repo_path ?? ''}
          onChange={(e) => field('repo_path', e.target.value)}
          placeholder="/home/user/ToolBook"
          className="mt-1"
        />
      </label>
      <div className="grid grid-cols-2 gap-3">
        <label className="block text-sm text-text-muted">
          {t('sync.remote')}
          <Input
            value={draft.remote ?? ''}
            onChange={(e) => field('remote', e.target.value)}
            className="mt-1"
          />
        </label>
        <label className="block text-sm text-text-muted">
          {t('sync.base')}
          <Input
            value={draft.base ?? ''}
            onChange={(e) => field('base', e.target.value)}
            className="mt-1"
          />
        </label>
        <label className="block text-sm text-text-muted">
          {t('sync.branch')}
          <Input
            value={draft.branch ?? ''}
            onChange={(e) => field('branch', e.target.value)}
            className="mt-1"
          />
        </label>
        <label className="block text-sm text-text-muted">
          {t('sync.time')}
          <Input
            value={draft.time ?? ''}
            onChange={(e) => field('time', e.target.value)}
            placeholder="21:00"
            className="mt-1"
          />
        </label>
      </div>
      <label className="block text-sm text-text-muted">
        {t('sync.upstream')}
        <Input
          value={draft.upstream ?? ''}
          onChange={(e) => field('upstream', e.target.value)}
          placeholder="Yescrypt/ToolBook"
          className="mt-1"
        />
      </label>
      <Button onClick={handleSave} disabled={update.isPending}>
        {t('form.save')}
      </Button>

      <div className="space-y-2 border-t border-border pt-3">
        <p className="text-sm text-text-muted">
          {data?.has_token ? t('sync.token_set') : t('sync.token_unset')}
        </p>
        <div className="flex gap-2">
          <Input
            type="password"
            value={tokenInput}
            onChange={(e) => setTokenInput(e.target.value)}
            placeholder={t('sync.token_placeholder')}
            className="flex-1"
          />
          <Button
            variant="secondary"
            onClick={handleSetToken}
            disabled={setToken.isPending || !tokenInput}
          >
            {t('sync.save_token')}
          </Button>
          {data?.has_token && (
            <Button
              variant="danger"
              onClick={() => clearToken.mutate()}
              disabled={clearToken.isPending}
            >
              {t('sync.clear_token')}
            </Button>
          )}
        </div>
      </div>

      <div className="space-y-2 border-t border-border pt-3">
        <Button onClick={handleSyncNow} disabled={status.data?.running || triggerSync.isPending}>
          {status.data?.running ? t('sync.running') : t('sync.run_now')}
        </Button>
        {last && (
          <p
            className={clsx(
              'text-sm',
              last.status === 'error' ? 'text-risk-attack' : 'text-text-muted',
            )}
          >
            {last.status === 'success' ? t('sync.last_success') : t('sync.last_error')}:{' '}
            {new Date(last.finished).toLocaleString()}
            {last.pr_url && (
              <>
                {' · '}
                <a
                  href={last.pr_url}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  className="text-secondary hover:underline"
                >
                  {t('sync.view_pr')}
                </a>
              </>
            )}
            {last.status === 'error' && last.message && <> — {last.message}</>}
          </p>
        )}
      </div>
    </div>
  );
}

function UpdateSection() {
  const { t } = useI18n();
  const { show, error } = useToast();
  const { data } = useUpdateInfo();
  const setCheck = useSetUpdateCheck();
  const checkNow = useCheckUpdateNow();
  const info = checkNow.data ?? data;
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
    </div>
  );
}

type SettingsTab = 'backup' | 'github' | 'updates' | 'help';

const SETTINGS_TABS: { id: SettingsTab; icon: LucideIcon; key: string }[] = [
  { id: 'backup', icon: DatabaseBackup, key: 'settings.tab_backup' },
  { id: 'github', icon: GitBranch, key: 'settings.tab_github' },
  { id: 'updates', icon: RefreshCw, key: 'settings.tab_updates' },
  { id: 'help', icon: LifeBuoy, key: 'settings.tab_help' },
];

export function SettingsPageClient() {
  const { t } = useI18n();
  const [tab, setTab] = useState<SettingsTab>('backup');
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
          {tab === 'github' && (
            <div className="space-y-4">
              <p className="text-sm text-text-muted">{t('settings.github_intro')}</p>
              <SyncSettingsSection />
            </div>
          )}
          {tab === 'updates' && <UpdateSection />}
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
