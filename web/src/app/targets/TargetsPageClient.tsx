// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useRef, useState } from 'react';
import { FileText, Globe, Network, Trash2, Upload } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { targetKey } from '@/lib/labels';
import { defaultSettings, validateSetting } from '@/lib/placeholders';
import { useTargetEntry } from '@/hooks/useTargetEntry';
import type { KindChoice } from '@/hooks/useTargetEntry';
import {
  useActivateTarget,
  useDeleteTarget,
  useTargets,
  useUploadDomainsFile,
} from '@/hooks/useTargets';
import { useSettings, useUpdateSettings } from '@/hooks/useSettings';
import { useToast } from '@/components/ui/Toast';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { IconButton } from '@/components/ui/IconButton';
import { PageHeader } from '@/components/ui/PageHeader';
import { EmptyState } from '@/components/ui/EmptyState';
import { Skeleton } from '@/components/ui/Skeleton';
import type { PlaceholderDefaults, Target, TargetKind } from '@/lib/types';

const KIND_ICON: Record<TargetKind, typeof Globe> = {
  ip: Network,
  cidr: Network,
  domain: Globe,
  subdomain: Globe,
  url: Globe,
  file: FileText,
};

const ADDABLE_KINDS: TargetKind[] = ['ip', 'cidr', 'domain', 'subdomain', 'url'];

const DEFAULT_FIELDS: { key: keyof PlaceholderDefaults; labelKey: string }[] = [
  { key: 'port', labelKey: 'target.port_label' },
  { key: 'ports', labelKey: 'target.ports_label' },
  { key: 'wordlist', labelKey: 'target.wordlist_label' },
  { key: 'output', labelKey: 'target.output_label' },
  { key: 'lhost', labelKey: 'target.lhost_label' },
  { key: 'lport', labelKey: 'target.lport_label' },
  { key: 'user', labelKey: 'target.user_label' },
  { key: 'userlist', labelKey: 'target.userlist_label' },
  { key: 'passlist', labelKey: 'target.passlist_label' },
  { key: 'threads', labelKey: 'target.threads_label' },
];

function KindSelect({ value, onChange }: { value: KindChoice; onChange: (v: KindChoice) => void }) {
  const { t } = useI18n();
  return (
    <div className="w-40 flex-none">
      <Select
        value={value}
        onChange={(e) => onChange(e.target.value as KindChoice)}
        aria-label={t('target.kind_label')}
      >
        <option value="auto">{t('target.kind_auto')}</option>
        {ADDABLE_KINDS.map((k) => (
          <option key={k} value={k}>
            {t(targetKey(k))}
          </option>
        ))}
      </Select>
    </div>
  );
}

function AddTargetForm() {
  const { t } = useI18n();
  const entry = useTargetEntry();
  const activate = useActivateTarget();
  const { data: targets } = useTargets();
  const hasActive = targets?.some((x) => x.active) ?? false;

  function handleSubmit() {
    // The first target you add becomes active, so placeholders fill straight away.
    entry.submit((target) => {
      if (!hasActive) activate.mutate(target.id);
    });
  }

  return (
    <div className="flex flex-wrap items-start gap-2">
      <KindSelect value={entry.choice} onChange={entry.setChoice} />
      <div className="min-w-[12rem] flex-1">
        <Input
          value={entry.value}
          onChange={(e) => entry.setValue(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleSubmit()}
          placeholder={t('target.value_placeholder')}
          aria-label={t('target.value_placeholder')}
          aria-invalid={entry.error ? true : undefined}
          spellCheck={false}
          autoCapitalize="off"
          autoComplete="off"
          className="font-mono"
        />
        {entry.error ? (
          <p className="mt-1 text-xs text-risk-attack" role="alert">
            {entry.error}
          </p>
        ) : (
          entry.choice === 'auto' &&
          entry.detected && (
            <p className="mt-1 text-xs text-text-muted">
              {t('target.detected')}:{' '}
              <span className="font-mono text-secondary">{t(targetKey(entry.detected))}</span>
            </p>
          )
        )}
      </div>
      <Button onClick={handleSubmit} disabled={entry.pending}>
        {t('target.add_cta')}
      </Button>
    </div>
  );
}

function TargetRow({ target }: { target: Target }) {
  const { t } = useI18n();
  const activate = useActivateTarget();
  const remove = useDeleteTarget();
  const Icon = KIND_ICON[target.kind];

  return (
    <li className="flex items-center gap-3 rounded-lg border border-border bg-surface px-4 py-3">
      <Icon size={18} className="text-text-muted" aria-hidden="true" />
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm text-text">{target.value}</p>
        <p className="text-xs text-text-muted">{t(targetKey(target.kind))}</p>
      </div>
      {target.active ? (
        <span className="text-xs font-medium text-primary">{t('target.active_label')}</span>
      ) : (
        <Button size="sm" variant="secondary" onClick={() => activate.mutate(target.id)}>
          {t('target.activate')}
        </Button>
      )}
      <IconButton
        aria-label={t('target.delete')}
        size="sm"
        onClick={() => remove.mutate(target.id)}
      >
        <Trash2 size={16} />
      </IconButton>
    </li>
  );
}

function UploadDomainsFile() {
  const { t } = useI18n();
  const { show, error } = useToast();
  const inputRef = useRef<HTMLInputElement>(null);
  const upload = useUploadDomainsFile();

  function handleFile(file: File | undefined) {
    if (!file) return;
    upload.mutate(file, {
      onSuccess: (result) => {
        show(
          `${t('target.accepted_count')}: ${result.accepted} · ${t('target.rejected_count')}: ${result.rejected}`,
        );
      },
      onError: () => error(t('error.load_failed')),
    });
    if (inputRef.current) inputRef.current.value = '';
  }

  return (
    <div className="flex items-center gap-3">
      <Button variant="secondary" onClick={() => inputRef.current?.click()}>
        <Upload size={16} aria-hidden="true" />
        {t('target.upload_file')}
      </Button>
      <span className="text-xs text-text-muted">{t('target.upload_hint')}</span>
      <input
        ref={inputRef}
        type="file"
        accept=".txt"
        className="hidden"
        onChange={(e) => handleFile(e.target.files?.[0])}
      />
    </div>
  );
}

function PlaceholderDefaultsForm() {
  const { t } = useI18n();
  const { show, error } = useToast();
  const settings = useSettings();
  const update = useUpdateSettings();
  const [edits, setEdits] = useState<Partial<PlaceholderDefaults>>({});
  const values = { ...defaultSettings(), ...settings.data, ...edits };
  const [errors, setErrors] = useState<Partial<Record<keyof PlaceholderDefaults, string>>>({});

  function handleSave() {
    if (!settings.data || update.isPending) return;
    const nextErrors: Partial<Record<keyof PlaceholderDefaults, string>> = {};
    for (const { key } of DEFAULT_FIELDS) {
      const v = edits[key] ?? '';
      const err = v ? validateSetting(v) : null;
      if (err) nextErrors[key] = err;
    }
    setErrors(nextErrors);
    if (Object.keys(nextErrors).length > 0) return;
    update.mutate(edits, {
      onSuccess: () => {
        setEdits({});
        show(t('targets.saved'));
      },
      onError: () => error(t('error.load_failed')),
    });
  }

  return (
    <div className="space-y-4 rounded-xl border border-border bg-surface p-5">
      <div>
        <h2 className="font-medium text-text">{t('targets.defaults_title')}</h2>
        <p className="text-sm text-text-muted">{t('targets.defaults_hint')}</p>
      </div>
      {settings.isPending && <Skeleton className="h-24 w-full" />}
      {settings.isError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void settings.refetch()}>{t('error.retry')}</Button>}
        />
      )}
      {settings.data && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {DEFAULT_FIELDS.map(({ key, labelKey }) => (
            <div key={key}>
              <label
                className="mb-1.5 block font-mono text-xs text-text-muted"
                htmlFor={`default-${key}`}
              >
                {t(labelKey)}
              </label>
              <Input
                id={`default-${key}`}
                value={values[key] ?? ''}
                disabled={update.isPending}
                onChange={(e) => setEdits((v) => ({ ...v, [key]: e.target.value }))}
              />
              {errors[key] && <p className="mt-1 text-xs text-risk-attack">{errors[key]}</p>}
            </div>
          ))}
        </div>
      )}
      <Button
        onClick={handleSave}
        disabled={!settings.data || update.isPending || Object.keys(edits).length === 0}
      >
        {t('targets.save')}
      </Button>
    </div>
  );
}

export function TargetsPageClient() {
  const { t } = useI18n();
  const { data: targets, isLoading } = useTargets();

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow={t('sidebar.library')}
        title={t('targets.title')}
        description={t('targets.sub')}
      />

      <div className="space-y-3 rounded-xl border border-border bg-surface p-5">
        <AddTargetForm />
        <UploadDomainsFile />
      </div>

      {isLoading && <Skeleton className="h-32 w-full" />}
      {!isLoading && (!targets || targets.length === 0) && (
        <EmptyState title={t('targets.empty')} description={t('targets.empty_hint')} />
      )}
      {targets && targets.length > 0 && (
        <ul className="space-y-2">
          {targets.map((target) => (
            <TargetRow key={target.id} target={target} />
          ))}
        </ul>
      )}

      <PlaceholderDefaultsForm />
    </div>
  );
}
