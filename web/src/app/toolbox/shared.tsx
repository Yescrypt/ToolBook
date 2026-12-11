// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import Link from 'next/link';
import type { ReactNode } from 'react';
import { ExternalLink } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { ToolIcon } from '@/components/ToolIcon';
import { Select } from '@/components/ui/Select';
import type { ToolListItem } from '@/lib/types';
import { platform, toolHref } from './model';
import type { Detection } from './model';

export const fieldRow = 'flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end';
export const tableClass =
  'w-full text-left text-sm [&_td]:px-3 [&_td]:py-2.5 [&_th]:px-3 [&_th]:py-2.5';
export const tableHeader = 'border-b border-border text-xs text-text-muted';

export function Panel({
  title,
  text,
  action,
  children,
}: {
  title?: string;
  text?: string;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="min-w-0 space-y-4 rounded-xl border border-border bg-surface p-4 sm:p-5">
      {(title || text || action) && (
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="space-y-1">
            {title && <h2 className="text-lg font-semibold text-text">{title}</h2>}
            {text && <p className="max-w-2xl text-sm text-text-muted">{text}</p>}
          </div>
          {action}
        </div>
      )}
      {children}
    </section>
  );
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="min-w-0 flex-1 space-y-1.5 text-sm text-text-muted sm:min-w-44">
      <span className="block">{label}</span>
      {children}
    </label>
  );
}

export function Hint({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-lg border border-border bg-surface-2/55 px-3 py-2.5 text-sm text-text-muted">
      {children}
    </p>
  );
}

export function PickTool({
  tools,
  value,
  onChange,
}: {
  tools: readonly ToolListItem[];
  value: string;
  onChange: (value: string) => void;
}) {
  const { t } = useI18n();
  return (
    <Field label={t('toolbox.tool')}>
      <Select value={value} onChange={(event) => onChange(event.target.value)}>
        <option value="">{t('toolbox.select_tool')}</option>
        {tools.map((tool) => (
          <option key={tool.slug} value={tool.slug}>
            {tool.name}
          </option>
        ))}
      </Select>
    </Field>
  );
}

export function ToolLink({
  slug,
  name,
  icon = false,
  install = false,
}: {
  slug: string;
  name?: string;
  icon?: boolean;
  install?: boolean;
}) {
  return (
    <Link
      href={toolHref(slug) + (install ? '#installation' : '')}
      className="inline-flex items-center gap-2 font-medium text-text hover:text-primary"
    >
      {icon && <ToolIcon slug={slug} name={name ?? slug} size={25} lazy />}
      {name ?? slug}
    </Link>
  );
}

export function External({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noopener noreferrer"
      className="inline-flex items-center gap-1.5 text-sm font-medium text-primary hover:underline"
    >
      {children}
      <ExternalLink size={13} aria-hidden="true" />
    </a>
  );
}

export function StatusLabel({ detection }: { detection?: Detection }) {
  const { t } = useI18n();
  const found = detection?.status === 'found' || detection?.status === 'package';
  return (
    <span
      className={`inline-flex items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 py-1 text-xs font-medium ${found ? 'bg-secondary/12 text-secondary' : 'bg-surface-2 text-text-muted'}`}
    >
      <span aria-hidden="true" className="size-1.5 rounded-full bg-current" />
      {t(`toolbox.status_${detection?.status ?? 'unknown'}`)}
    </span>
  );
}

export function Platforms({ os }: { os: readonly string[] }) {
  const { t } = useI18n();
  return <>{os.length ? os.map(platform).join(' · ') : t('toolbox.undocumented')}</>;
}
