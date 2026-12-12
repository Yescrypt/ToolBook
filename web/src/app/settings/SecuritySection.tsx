// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import clsx from 'clsx';
import { ExternalLink, ShieldAlert, ShieldCheck, ShieldQuestion } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSecurityCheck, useSecurityReport, useSetSecurityCheck } from '@/hooks/useSecurity';
import type { SecurityComponent, SecurityReport } from '@/hooks/useSecurity';
import { useUpdateInfo } from '@/hooks/useUpdate';
import { Button } from '@/components/ui/Button';
import { Switch } from '@/components/ui/Switch';
import { useToast } from '@/components/ui/Toast';

const KINDS: { kind: SecurityComponent['kind']; key: string }[] = [
  { kind: 'toolchain', key: 'sec.kind_toolchain' },
  { kind: 'server', key: 'sec.kind_server' },
  { kind: 'web', key: 'sec.kind_web' },
];

function Summary({ report }: { report: SecurityReport }) {
  const { t } = useI18n();
  const outdated = report.components.filter((c) => c.outdated).length;
  if (!report.checked_at) {
    return (
      <p className="flex items-center gap-2 text-sm text-text-muted">
        <ShieldQuestion size={20} aria-hidden="true" />
        {report.checking ? t('sec.checking') : t('sec.never_checked')}
      </p>
    );
  }
  if (report.error) {
    return (
      <p className="flex items-center gap-2 text-sm text-risk-noisy">
        <ShieldQuestion size={20} aria-hidden="true" />
        {t('sec.check_failed')}: {report.error}
      </p>
    );
  }
  const bad = report.vulns.length > 0;
  return (
    <div className="space-y-1">
      <p
        className={clsx(
          'flex items-center gap-2 font-medium',
          bad ? 'text-risk-attack' : 'text-risk-passive',
        )}
      >
        {bad ? (
          <ShieldAlert size={20} aria-hidden="true" />
        ) : (
          <ShieldCheck size={20} aria-hidden="true" />
        )}
        {bad ? `${report.vulns.length} ${t('sec.vulns_found')}` : t('sec.no_vulns')}
      </p>
      {outdated > 0 && (
        <p className="text-sm font-medium text-risk-attack">
          {outdated} {t('sec.outdated_count')}
        </p>
      )}
    </div>
  );
}

/** A row needs attention: a newer version exists or a known vulnerability. */
const isBad = (c: SecurityComponent) => c.outdated || Boolean(c.vulns?.length);

function StatusBadge({ c, checked }: { c: SecurityComponent; checked: boolean }) {
  const { t } = useI18n();
  if (!checked) return <span className="text-xs text-text-muted">{t('sec.status_pending')}</span>;
  const [label, cls] = c.vulns?.length
    ? [
        t('sec.status_vulnerable'),
        'border-risk-attack bg-risk-attack/20 text-risk-attack font-semibold',
      ]
    : c.outdated
      ? [t('sec.status_outdated'), 'border-risk-attack/60 bg-risk-attack/10 text-risk-attack']
      : c.pinned_by
        ? [t('sec.status_pinned'), 'border-border text-text-muted']
        : c.latest
          ? [t('sec.status_ok'), 'border-risk-passive/40 bg-risk-passive/10 text-risk-passive']
          : [t('sec.status_unknown'), 'border-border text-text-muted'];
  return (
    <span
      className={clsx('rounded-sm border px-2 py-0.5 text-xs whitespace-nowrap', cls)}
      title={c.pinned_by && !c.vulns?.length ? `${t('sec.pinned_hint')} ${c.pinned_by}` : undefined}
    >
      {label}
    </span>
  );
}

export function SecuritySection({ onOpenUpdates }: { onOpenUpdates: () => void }) {
  const { t } = useI18n();
  const { error } = useToast();
  const { data: report } = useSecurityReport();
  const check = useSecurityCheck();
  const setAuto = useSetSecurityCheck();
  const { data: update } = useUpdateInfo();
  if (!report) return null;
  const checked = Boolean(report.checked_at && !report.error);

  return (
    <div className="space-y-5">
      <p className="text-sm text-text-muted">{t('sec.intro')}</p>

      <section className="space-y-3 rounded-lg border border-border bg-surface p-4">
        <div className="flex items-center justify-between gap-3 text-sm text-text">
          <span>{t('sec.auto_check')}</span>
          <Switch
            checked={report.auto_enabled}
            label={t('sec.auto_check')}
            onChange={(value) => setAuto.mutate(value, { onError: () => error(t('error.load_failed')) })}
          />
        </div>
        <div className="flex flex-wrap items-start justify-between gap-3">
          <Summary report={report} />
          <Button
            onClick={() =>
              check.mutate(undefined, { onError: () => error(t('error.load_failed')) })
            }
            disabled={check.isPending || report.checking}
          >
            {check.isPending || report.checking ? t('sec.checking') : t('sec.check_now')}
          </Button>
        </div>
        {checked && (
          <p className="text-xs text-text-muted">
            {t('sec.checked_at')} {new Date(report.checked_at!).toLocaleString()}
            {report.auto_enabled ? ` · ${t('sec.auto_daily')}` : null}
          </p>
        )}
        {update && (
          <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-3 text-sm">
            <span className="text-text">
              ToolBook v{update.current}
              {update.available && update.latest ? (
                <span className="text-risk-noisy">
                  {' '}
                  → v{update.latest} {t('sec.app_update_available')}
                </span>
              ) : update.latest ? (
                <span className="text-text-muted"> · {t('update.up_to_date')}</span>
              ) : null}
            </span>
            {update.available && (
              <Button size="sm" onClick={onOpenUpdates}>
                {t('sec.go_update')}
              </Button>
            )}
          </div>
        )}
        <p className="text-xs text-text-muted">{t('sec.how_fixed')}</p>
      </section>

      {report.vulns.length > 0 && (
        <section className="space-y-2 rounded-lg border border-risk-attack/40 bg-surface p-4">
          <h2 className="font-medium text-text">{t('sec.vulns_title')}</h2>
          <ul className="space-y-2">
            {report.vulns.map((v) => (
              <li key={`${v.component}-${v.id}`} className="text-sm">
                <a
                  href={v.url}
                  target="_blank"
                  rel="noopener noreferrer nofollow"
                  className="inline-flex items-center gap-1 font-mono text-secondary hover:underline"
                >
                  {v.aliases?.find((a) => a.startsWith('CVE-')) ?? v.id}
                  <ExternalLink size={12} aria-hidden="true" />
                </a>{' '}
                <span className="font-mono text-xs text-text-muted">{v.component}</span>
                {v.summary && <p className="text-text">{v.summary}</p>}
                {v.fixed && (
                  <p className="text-xs text-text-muted">
                    {t('sec.fixed_in')} {v.fixed}
                  </p>
                )}
              </li>
            ))}
          </ul>
        </section>
      )}

      {KINDS.map(({ kind, key }) => {
        const rows = report.components.filter((c) => c.kind === kind);
        if (rows.length === 0) return null;
        const bad = rows.filter(isBad).length;
        return (
          <section
            key={kind}
            className={clsx(
              'overflow-x-auto rounded-lg border bg-surface',
              bad > 0 ? 'border-risk-attack/60' : 'border-border',
            )}
          >
            <table className="w-full border-separate border-spacing-y-0 text-sm">
              <caption className="px-4 pt-3 pb-1 text-left font-medium text-text">
                {t(key)}{' '}
                <span className="text-xs font-normal text-text-muted">({rows.length})</span>
                {bad > 0 && (
                  <span className="ml-2 rounded-sm border border-risk-attack/60 bg-risk-attack/10 px-1.5 py-0.5 text-xs font-normal text-risk-attack">
                    {bad} {t('sec.status_outdated').toLowerCase()}
                  </span>
                )}
              </caption>
              <thead>
                <tr className="text-left text-xs text-text-muted">
                  <th className="px-4 py-2 font-normal">{t('sec.col_name')}</th>
                  <th className="px-4 py-2 font-normal">{t('sec.col_version')}</th>
                  <th className="px-4 py-2 font-normal">{t('sec.col_latest')}</th>
                  <th className="px-4 py-2 font-normal">{t('sec.col_status')}</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((c) => {
                  const red = checked && isBad(c);
                  // the red frame is drawn on the cells: a <tr> can't carry a border here
                  const cell = clsx(
                    'px-4 py-1.5 border-t',
                    red ? 'border-y-2 border-risk-attack bg-risk-attack/5' : 'border-border',
                  );
                  return (
                    <tr key={c.name}>
                      <td
                        className={clsx(
                          cell,
                          'font-mono text-xs [overflow-wrap:anywhere] text-text',
                          red && 'border-l-2 rounded-l-md',
                        )}
                      >
                        {/* wrap long module paths after a "/", not mid-word */}
                        {c.name.split('/').map((part, i) => (
                          <span key={i}>
                            {i > 0 && (
                              <>
                                /<wbr />
                              </>
                            )}
                            {part}
                          </span>
                        ))}
                      </td>
                      <td className={clsx(cell, 'font-mono text-xs text-text')}>{c.version}</td>
                      <td
                        className={clsx(
                          cell,
                          'font-mono text-xs',
                          red ? 'font-semibold text-risk-attack' : 'text-text-muted',
                        )}
                      >
                        {c.latest ?? (checked ? '?' : '…')}
                      </td>
                      <td className={clsx(cell, red && 'border-r-2 rounded-r-md')}>
                        <StatusBadge c={c} checked={checked} />
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </section>
        );
      })}
    </div>
  );
}
