// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import clsx from 'clsx';
import { CloudUpload, ExternalLink, GitPullRequest, History, Lock, LogOut } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { ApiError } from '@/lib/api';
import {
  useCancelGithubLogin,
  useClearGithubToken,
  useGithubBackup,
  useGithubLogin,
  useGithubRestore,
  useSetGithubToken,
  useSyncSettings,
  useSyncStatus,
  useTriggerSync,
  useUpdateSyncSettings,
} from '@/hooks/useSync';
import type { SyncStatus } from '@/hooks/useSync';
import type { ImportReport } from '@/hooks/useBackup';
import { Button } from '@/components/ui/Button';
import { CodeBlock } from '@/components/ui/CodeBlock';
import { Input } from '@/components/ui/Input';
import { Switch } from '@/components/ui/Switch';
import { useToast } from '@/components/ui/Toast';
import { ReportSummary } from './ReportSummary';

function errText(e: unknown, fallback: string) {
  return e instanceof ApiError && e.problem.detail ? e.problem.detail : fallback;
}

function Card({ children, disabled }: { children: React.ReactNode; disabled?: boolean }) {
  return (
    <section
      className={clsx(
        'space-y-3 rounded-lg border border-border bg-surface p-4',
        disabled && 'opacity-50',
      )}
      inert={disabled}
    >
      {children}
    </section>
  );
}

function StepTitle({ n, children }: { n: number; children: React.ReactNode }) {
  return (
    <h2 className="flex items-center gap-2 font-medium text-text">
      <span className="grid h-6 w-6 place-items-center rounded-full bg-primary/15 text-xs text-primary">
        {n}
      </span>
      {children}
    </h2>
  );
}

/** Step 1: connect with a device code — no token to copy, same on every OS. */
function ConnectCard({ status }: { status: SyncStatus }) {
  const { t } = useI18n();
  const { show, error } = useToast();
  const login = useGithubLogin();
  const cancel = useCancelGithubLogin();
  const logout = useClearGithubToken();
  const setToken = useSetGithubToken();
  const [token, setTokenInput] = useState('');

  if (status.connected) {
    return (
      <Card>
        <StepTitle n={1}>{t('gh.connect_title')}</StepTitle>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm text-text">
            {t('gh.connected_as')}{' '}
            <strong className="font-mono">{status.login ? `@${status.login}` : 'GitHub'}</strong>
          </p>
          <Button
            variant="secondary"
            size="sm"
            onClick={() =>
              logout.mutate(undefined, { onSuccess: () => show(t('gh.disconnected')) })
            }
            disabled={logout.isPending}
          >
            <LogOut size={14} aria-hidden="true" />
            {t('gh.disconnect')}
          </Button>
        </div>
      </Card>
    );
  }

  return (
    <Card>
      <StepTitle n={1}>{t('gh.connect_title')}</StepTitle>
      {status.login_configured && (
        <p className="text-sm text-text-muted">{t('gh.connect_intro')}</p>
      )}
      {status.device ? (
        <div className="space-y-3 rounded-md border border-primary/40 bg-primary/5 p-3">
          <ol className="list-decimal space-y-1 pl-5 text-sm text-text">
            <li>{t('gh.step_open')}</li>
            <li>{t('gh.step_code')}</li>
            <li>{t('gh.step_authorize')}</li>
          </ol>
          <CodeBlock
            code={status.device.user_code}
            openUrl={status.device.verification_uri}
            className="text-lg tracking-widest"
          />
          <div className="flex items-center justify-between gap-3">
            <p className="animate-pulse text-xs text-text-muted" role="status">
              {t('gh.waiting')}
            </p>
            <Button variant="ghost" size="sm" onClick={() => cancel.mutate()}>
              {t('gh.cancel')}
            </Button>
          </div>
        </div>
      ) : status.login_configured ? (
        <Button
          onClick={() =>
            login.mutate(undefined, {
              onSuccess: (d) => window.open(d.verification_uri, '_blank', 'noopener,noreferrer'),
              onError: (e) => error(`${t('gh.no_internet')} (${errText(e, '…')})`),
            })
          }
          disabled={login.isPending}
        >
          {t('gh.connect')}
        </Button>
      ) : (
        // A build without ToolBook's GitHub app id (dev, or a fork): paste a token instead.
        <div className="space-y-2">
          <p className="text-xs text-text-muted">{t('gh.token_hint')}</p>
          <div className="flex gap-2">
            <Input
              type="password"
              value={token}
              onChange={(e) => setTokenInput(e.target.value)}
              placeholder={t('sync.token_placeholder')}
              className="flex-1"
              aria-label={t('sync.token_placeholder')}
            />
            <Button
              variant="secondary"
              disabled={!token || setToken.isPending}
              onClick={() =>
                setToken.mutate(token, {
                  onSuccess: () => {
                    setTokenInput('');
                    show(t('sync.token_saved'));
                  },
                  onError: (e) => error(errText(e, t('error.load_failed'))),
                })
              }
            >
              {t('sync.save_token')}
            </Button>
          </div>
        </div>
      )}
      {status.device_error && !status.device && (
        <p className="text-sm text-risk-attack">{status.device_error}</p>
      )}
    </Card>
  );
}

function when(iso?: string) {
  return iso ? new Date(iso).toLocaleString() : '';
}

/** Step 2: everything, private data included, to the user's own private repo. */
function BackupCard({ status }: { status: SyncStatus }) {
  const { t } = useI18n();
  const { show, error } = useToast();
  const backup = useGithubBackup();
  const restore = useGithubRestore();
  const { data: settings } = useSyncSettings();
  const updateSettings = useUpdateSyncSettings();
  const [preview, setPreview] = useState<ImportReport | null>(null);
  const b = status.backup;

  function saveAuto(patch: { enabled?: boolean; time?: string }) {
    updateSettings.mutate(patch, {
      onSuccess: () => show(t('targets.saved')),
      onError: (e) => error(errText(e, t('error.load_failed'))),
    });
  }

  return (
    <Card disabled={!status.connected}>
      <StepTitle n={2}>
        <Lock size={15} className="text-text-muted" aria-hidden="true" />
        {t('gh.backup_title')}
      </StepTitle>
      <p className="text-sm text-text-muted">{t('gh.backup_intro')}</p>

      <div className="flex flex-wrap items-center gap-3">
        <Button
          onClick={() =>
            backup.mutate(undefined, {
              onSuccess: () => show(t('gh.backup_started')),
              onError: (e) => error(errText(e, t('error.load_failed'))),
            })
          }
          disabled={b.running || backup.isPending}
        >
          <CloudUpload size={16} aria-hidden="true" />
          {b.running ? t('gh.backing_up') : t('gh.backup_now')}
        </Button>
        {b.repo_url && (
          <a
            href={b.repo_url}
            target="_blank"
            rel="noopener noreferrer nofollow"
            className="inline-flex items-center gap-1 text-sm text-secondary hover:underline"
          >
            {t('gh.open_repo')} <ExternalLink size={13} aria-hidden="true" />
          </a>
        )}
      </div>
      {b.at && !b.running && (
        <p
          className={clsx('text-sm', b.status === 'error' ? 'text-risk-attack' : 'text-text-muted')}
        >
          {b.status === 'error'
            ? `${t('gh.backup_failed')}: ${b.error ?? ''}`
            : b.status === 'no_changes'
              ? t('gh.backup_up_to_date')
              : t('gh.backup_done')}{' '}
          · {when(b.at)}
        </p>
      )}

      {settings && (
        <div className="flex flex-wrap items-center gap-3 border-t border-border pt-3">
          <Switch
            checked={settings.enabled}
            onChange={(v) => saveAuto({ enabled: v })}
            label={t('gh.auto_daily')}
          />
          <label className="flex items-center gap-2 text-sm text-text-muted">
            {t('gh.auto_time')}
            <Input
              type="time"
              defaultValue={settings.time}
              key={settings.time}
              onBlur={(e) =>
                e.target.value &&
                e.target.value !== settings.time &&
                saveAuto({ time: e.target.value })
              }
              className="w-28"
            />
          </label>
          <p className="w-full text-xs text-text-muted">{t('gh.auto_hint')}</p>
        </div>
      )}

      <div className="space-y-2 border-t border-border pt-3">
        <h3 className="flex items-center gap-1.5 text-sm font-medium text-text">
          <History size={14} aria-hidden="true" />
          {t('gh.restore_title')}
        </h3>
        <p className="text-xs text-text-muted">{t('gh.restore_intro')}</p>
        {!preview ? (
          <Button
            variant="secondary"
            size="sm"
            disabled={restore.isPending}
            onClick={() =>
              restore.mutate(true, {
                onSuccess: setPreview,
                onError: (e) => error(errText(e, t('error.load_failed'))),
              })
            }
          >
            {restore.isPending ? t('gh.loading_backup') : t('gh.restore_check')}
          </Button>
        ) : (
          <div className="space-y-2 rounded-md border border-border p-3">
            {preview.manifest && (
              <p className="text-xs text-text-muted">
                {t('gh.restore_from')} {when(preview.manifest.created)} · v
                {preview.manifest.app_version}
              </p>
            )}
            <ReportSummary report={preview} />
            <div className="flex gap-2">
              <Button
                size="sm"
                disabled={restore.isPending}
                onClick={() =>
                  restore.mutate(false, {
                    onSuccess: () => {
                      setPreview(null);
                      show(t('settings.import_applied'));
                    },
                    onError: (e) => error(errText(e, t('error.load_failed'))),
                  })
                }
              >
                {t('settings.apply_import')}
              </Button>
              <Button variant="ghost" size="sm" onClick={() => setPreview(null)}>
                {t('gh.cancel')}
              </Button>
            </div>
          </div>
        )}
      </div>
    </Card>
  );
}

/** Step 3 (optional): public tools/workflows only, as a PR from the user's fork. */
function ShareCard({ status }: { status: SyncStatus }) {
  const { t } = useI18n();
  const { show, error } = useToast();
  const share = useTriggerSync();
  const last = status.last;
  return (
    <Card disabled={!status.connected}>
      <StepTitle n={3}>
        <GitPullRequest size={15} className="text-text-muted" aria-hidden="true" />
        {t('gh.share_title')}
      </StepTitle>
      <p className="text-sm text-text-muted">{t('gh.share_intro')}</p>
      <Button
        variant="secondary"
        onClick={() =>
          share.mutate(undefined, {
            onSuccess: () => show(t('gh.share_started')),
            onError: (e) => error(errText(e, t('error.load_failed'))),
          })
        }
        disabled={status.running || share.isPending}
      >
        {status.running ? t('gh.sharing') : t('gh.share_now')}
      </Button>
      {last && !status.running && (
        <p
          className={clsx(
            'text-sm',
            last.status === 'error' ? 'text-risk-attack' : 'text-text-muted',
          )}
        >
          {last.status === 'error'
            ? `${t('gh.share_failed')}: ${last.message ?? ''}`
            : last.status === 'no_changes'
              ? t('gh.share_nothing')
              : t('gh.share_done')}{' '}
          · {when(last.finished)}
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
        </p>
      )}
    </Card>
  );
}

export function GithubSection() {
  const { t } = useI18n();
  const { data: status } = useSyncStatus(true);
  return (
    <div className="space-y-4">
      <p className="text-sm text-text-muted">{t('settings.github_intro')}</p>
      {status && (
        <>
          <ConnectCard status={status} />
          <BackupCard status={status} />
          <ShareCard status={status} />
        </>
      )}
    </div>
  );
}
