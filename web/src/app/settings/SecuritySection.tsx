// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import clsx from 'clsx';
import { ExternalLink, ShieldAlert, ShieldCheck, ShieldQuestion } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSecurityCheck, useSecurityReport } from '@/hooks/useSecurity';
import type { SecurityComponent, SecurityReport } from '@/hooks/useSecurity';
import { useUpdateInfo } from '@/hooks/useUpdate';
import { Button } from '@/components/ui/Button';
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
        {t('sec.never_checked')}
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
        <p className="text-sm text-text-muted">
          {outdated} {t('sec.outdated_count')}
        </p>
      )}
    </div>
  );
}

function StatusBadge({ c, checked }: { c: SecurityComponent; checked: boolean }) {
  const { t } = useI18n();
  if (!checked) return <span className="text-text-muted">—</span>;
  const [label, cls] = c.vulns?.length
    ? [t('sec.status_vulnerable'), 'border-risk-attack/40 bg-risk-attack/10 text-risk-attack']
    : c.outdated
      ? [t('sec.status_outdated'), 'border-risk-noisy/40 bg-risk-noisy/10 text-risk-noisy']
      : [t('sec.status_ok'), 'border-risk-passive/40 bg-risk-passive/10 text-risk-passive'];
  return <span className={clsx('rounded-sm border px-2 py-0.5 text-xs', cls)}>{label}</span>;
}

export function SecuritySection({ onOpenUpdates }: { onOpenUpdates: () => void }) {
  const { t } = useI18n();
  const { error } = useToast();
  const { data: report } = useSecurityReport();
  const check = useSecurityCheck();
  const { data: update } = useUpdateInfo();
  if (!report) return null;
  const checked = Boolean(report.checked_at);

  return (
    <div className="space-y-5">
      <p className="text-sm text-text-muted">{t('sec.intro')}</p>

      <section className="space-y-3 rounded-lg border border-border bg-surface p-4">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <Summary report={report} />
          <Button
            onClick={() =>
              check.mutate(undefined, { onError: () => error(t('error.load_failed')) })
            }
            disabled={check.isPending}
          >
            {check.isPending ? t('sec.checking') : t('sec.check_now')}
          </Button>
        </div>
        {checked && (
          <p className="text-xs text-text-muted">
            {t('sec.checked_at')} {new Date(report.checked_at!).toLocaleString()}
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
        return (
          <section
            key={kind}
            className="overflow-x-auto rounded-lg border border-border bg-surface"
          >
            <table className="w-full text-sm">
              <caption className="px-4 pt-3 pb-1 text-left font-medium text-text">{t(key)}</caption>
              <thead>
                <tr className="text-left text-xs text-text-muted">
                  <th className="px-4 py-2 font-normal">{t('sec.col_name')}</th>
                  <th className="px-4 py-2 font-normal">{t('sec.col_version')}</th>
                  <th className="px-4 py-2 font-normal">{t('sec.col_latest')}</th>
                  <th className="px-4 py-2 font-normal">{t('sec.col_status')}</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((c) => (
                  <tr key={c.name} className="border-t border-border">
                    <td className="px-4 py-1.5 font-mono text-xs break-all text-text">{c.name}</td>
                    <td className="px-4 py-1.5 font-mono text-xs text-text">{c.version}</td>
                    <td className="px-4 py-1.5 font-mono text-xs text-text-muted">
                      {c.latest ?? '—'}
                    </td>
                    <td className="px-4 py-1.5">
                      <StatusBadge c={c} checked={checked} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </section>
        );
      })}
    </div>
  );
}
