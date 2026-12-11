// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import type { ClipboardEvent, FocusEvent } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowDown, ArrowUp, CheckCircle2, Plus, Trash2 } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { osKey } from '@/lib/labels';
import { ApiError, apiGet } from '@/lib/api';
import { useMutation } from '@tanstack/react-query';
import { CatalogueReview } from '@/components/CatalogueReview';
import { qualityChecks } from '@/lib/catalogueQuality';
import {
  useCreateTool,
  useDeleteTool,
  usePatchTool,
  useSections,
  useSetToolIcon,
  useSetToolIconFromUrl,
} from '@/hooks/useTools';
import type { CreateToolInput } from '@/hooks/useTools';
import { groupSections, isVisibleSection } from '@/components/sectionIcons';
import { Input } from '@/components/ui/Input';
import { Textarea } from '@/components/ui/Textarea';
import { Select } from '@/components/ui/Select';
import { CheckboxChip } from '@/components/ui/CheckboxChip';
import { Button } from '@/components/ui/Button';
import { IconButton } from '@/components/ui/IconButton';
import { IconPicker } from '@/components/IconPicker';
import { useToast } from '@/components/ui/Toast';
import type { Icon, OS, ToolDetail } from '@/lib/types';

const ALL_OS: OS[] = ['linux', 'macos', 'windows'];
const INSTALL_METHODS: readonly string[] = [
  'apt',
  'brew',
  'go',
  'pip',
  'pipx',
  'cargo',
  'npm',
  'docker',
  'choco',
  'scoop',
  'winget',
  'binary',
  'source',
  'url',
];

function slugify(name: string): string {
  return name
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 63);
}

function fieldErrors(err: unknown): Record<string, string> {
  if (!(err instanceof ApiError)) return { _: String(err) };
  if (!err.problem.errors) return { _: err.problem.detail ?? err.message };
  const out: Record<string, string> = {};
  for (const e of err.problem.errors) out[e.field] = e.message;
  return out;
}

export function ToolForm({ tool }: { tool?: ToolDetail }) {
  const { t, lang } = useI18n();
  const router = useRouter();
  const { data: sections } = useSections();
  const [createdSlug, setCreatedSlug] = useState<string | null>(null);
  const isEdit = !!tool;

  const [slug, setSlug] = useState(tool?.slug ?? '');
  const [slugTouched, setSlugTouched] = useState(isEdit);
  const [name, setName] = useState(tool?.name ?? '');
  const [section, setSection] = useState(tool?.section ?? '');
  const [extraSections, setExtraSections] = useState<string[]>(tool?.extra_sections ?? []);
  const [descUz, setDescUz] = useState(tool?.description.uz ?? '');
  const [descEn, setDescEn] = useState(tool?.description.en ?? '');
  const [homepage, setHomepage] = useState(tool?.homepage ?? '');
  const [repo, setRepo] = useState(tool?.repo ?? '');
  const [os, setOs] = useState<OS[]>(tool?.os ?? []);
  const [install, setInstall] = useState(tool?.install ?? []);
  const [icon, setIcon] = useState<Icon>(tool?.icon ?? { type: 'letter' });
  const [errors, setErrors] = useState<Record<string, string>>({});

  const create = useCreateTool();
  const patch = usePatchTool(slug);
  const remove = useDeleteTool();
  const setToolIcon = useSetToolIcon(slug);
  const iconFromUrl = useSetToolIconFromUrl(slug);
  const { success, error } = useToast();
  const [iconUrl, setIconUrl] = useState('');

  function handleNameChange(next: string) {
    setName(next);
    if (!slugTouched) setSlug(slugify(next));
  }

  function toggleOs(o: OS) {
    setOs((prev) => (prev.includes(o) ? prev.filter((x) => x !== o) : [...prev, o]));
  }

  function toggleExtraSection(s: string) {
    setExtraSections((prev) => (prev.includes(s) ? prev.filter((x) => x !== s) : [...prev, s]));
  }

  function addInstallRow() {
    setInstall((prev) => [...prev, { method: INSTALL_METHODS[0]!, command: '' }]);
  }

  function updateInstallRow(i: number, patchRow: Partial<{ method: string; command: string }>) {
    setInstall((prev) => prev.map((row, idx) => (idx === i ? { ...row, ...patchRow } : row)));
  }

  function moveInstallRow(i: number, d: -1 | 1) {
    setInstall((prev) => {
      const j = i + d;
      if (j < 0 || j >= prev.length) return prev;
      const next = [...prev];
      [next[i], next[j]] = [next[j]!, next[i]!];
      return next;
    });
  }

  function removeInstallRow(i: number) {
    setInstall((prev) => prev.filter((_, idx) => idx !== i));
  }

  // The install command field grows as you type (Enter adds a line) so a multi-step
  // sequence (clone, cd, venv, pip install …) can be typed one line at a time. The field
  // always displays one step per line (even once stored as a single `&&`-chained command,
  // which is what the tool page and the API store/copy) so it never collapses back to a
  // single word-wrapped line after blur.
  function autoGrowInstall(el: HTMLTextAreaElement | null) {
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${el.scrollHeight}px`;
  }

  function installDisplayValue(command: string): string {
    return command.split(' && ').join('\n');
  }

  function joinInstallLines(text: string): string {
    return text
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean)
      .join(' && ');
  }

  function handleInstallPaste(i: number, e: ClipboardEvent<HTMLTextAreaElement>) {
    const text = e.clipboardData.getData('text');
    if (!text.includes('\n')) return;
    e.preventDefault();
    const joined = joinInstallLines(text);
    const el = e.currentTarget;
    const before = el.value.slice(0, el.selectionStart ?? el.value.length);
    const after = el.value.slice(el.selectionEnd ?? el.value.length);
    updateInstallRow(i, { command: before + joined + after });
    requestAnimationFrame(() => autoGrowInstall(el));
  }

  function handleInstallBlur(i: number, e: FocusEvent<HTMLTextAreaElement>) {
    const el = e.currentTarget;
    if (!el.value.includes('\n')) return;
    updateInstallRow(i, { command: joinInstallLines(el.value) });
    requestAnimationFrame(() => autoGrowInstall(el));
  }

  function handleSubmit() {
    setErrors({});
    const body: CreateToolInput = {
      slug,
      name,
      section,
      extra_sections: extraSections,
      description: { uz: descUz || undefined, en: descEn || undefined },
      homepage: homepage || undefined,
      repo: repo || undefined,
      os,
      install: install.filter((r) => r.method.trim() !== '' && r.command.trim() !== ''), // empty rows fail validation
    };
    if (isEdit) {
      const { slug: _slug, section: _section, ...editable } = body; // the server rejects both on PATCH
      patch.mutate(editable, {
        onSuccess: () => {
          success(t('form.saved'));
          router.push(`/tool?slug=${encodeURIComponent(slug)}`);
        },
        onError: (err) => setErrors(fieldErrors(err)),
      });
      return;
    }
    create.mutate(body, {
      onSuccess: (created) => {
        if (iconUrl.trim() !== '') {
          iconFromUrl.mutate(iconUrl.trim(), {
            onError: () => error(t('icon.url_failed_after_create')),
          });
        } else if (icon.type !== 'letter') setToolIcon.mutate(icon);
        setCreatedSlug(created.slug);
        success(name.trim() || created.slug, {
          title: t('toast.added_tool'),
          action: {
            label: t('toast.open_tool'),
            href: `/tool?slug=${encodeURIComponent(created.slug)}`,
          },
        });
      },
      onError: (err) => setErrors(fieldErrors(err)),
    });
  }

  function handleDelete() {
    if (!tool) return;
    remove.mutate(tool.slug, { onSuccess: () => router.push('/') });
  }

  const duplicate = useMutation({
    mutationFn: async (value: string) => {
      try {
        await apiGet(`/tools/${encodeURIComponent(value)}`);
        return true;
      } catch (cause) {
        if (cause instanceof ApiError && cause.status === 404) return false;
        throw cause;
      }
    },
  });
  const reviewTool = {
    slug,
    name,
    section,
    description: { uz: descUz, en: descEn },
    homepage,
    repo,
    os,
    install,
    icon,
  };
  const duplicateState = isEdit
    ? 'ok'
    : duplicate.isSuccess && duplicate.variables === slug.trim()
      ? duplicate.data
        ? 'missing'
        : 'ok'
      : 'pending';

  const pending = create.isPending || patch.isPending;

  if (createdSlug) {
    const q = encodeURIComponent(createdSlug);
    return (
      <div className="tb-card tb-rise max-w-xl space-y-4 rounded-lg border border-border bg-surface p-6">
        <h1 className="flex items-center gap-2 text-xl text-text">
          <CheckCircle2 size={20} className="text-risk-passive" aria-hidden="true" />
          {t('tool.created_title')}
        </h1>
        <p className="text-sm text-text-muted">{t('tool.created_body')}</p>
        <div className="flex flex-wrap gap-3">
          <Link
            href={`/new?type=command&tool=${q}`}
            className="inline-flex h-10 items-center rounded-md bg-primary px-4 text-sm font-medium text-primary-fg"
          >
            {t('tool.created_add_one')}
          </Link>
          <Link
            href={`/import?tool=${q}`}
            className="inline-flex h-10 items-center rounded-md border border-border bg-surface-2 px-4 text-sm text-text hover:border-primary"
          >
            {t('tool.created_add_json')}
          </Link>
          <Link
            href={`/tool?slug=${q}`}
            className="inline-flex h-10 items-center px-2 text-sm text-text-muted hover:text-text"
          >
            {t('tool.created_open')}
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="max-w-4xl space-y-6">
      <h1 className="text-xl font-semibold text-text">{t(isEdit ? 'tool.edit' : 'tool.new')}</h1>
      {!isEdit && <p className="text-sm text-text-muted">{t('tool.new_sub')}</p>}

      <div className="grid gap-4 sm:grid-cols-2">
        <div>
          <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-name">
            {t('form.name')} *
          </label>
          <Input id="tool-name" value={name} onChange={(e) => handleNameChange(e.target.value)} />
          {errors.name && <p className="mt-1 text-xs text-risk-attack">{errors.name}</p>}
        </div>
        <div>
          <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-section">
            {t('form.section')} *
          </label>
          <Select
            id="tool-section"
            value={section}
            disabled={isEdit}
            onChange={(e) => setSection(e.target.value)}
          >
            <option value="">{t('form.select_placeholder')}</option>
            {groupSections(
              (sections ?? []).filter((s) => isVisibleSection(s.slug) || s.slug === tool?.section),
            ).map(({ group, items }) => (
              <optgroup key={group.key} label={lang === 'en' ? group.en : group.uz}>
                {items.map((s) => (
                  <option key={s.slug} value={s.slug}>
                    {lang === 'en' ? s.en : s.uz}
                  </option>
                ))}
              </optgroup>
            ))}
          </Select>
          {errors.section && <p className="mt-1 text-xs text-risk-attack">{errors.section}</p>}
        </div>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div>
          <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-desc-uz">
            {t('form.description')} (UZ)
          </label>
          <Textarea
            id="tool-desc-uz"
            rows={3}
            value={descUz}
            onChange={(e) => setDescUz(e.target.value)}
          />
        </div>
        <div>
          <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-desc-en">
            {t('form.description')} (EN)
          </label>
          <Textarea
            id="tool-desc-en"
            rows={3}
            value={descEn}
            onChange={(e) => setDescEn(e.target.value)}
          />
        </div>
      </div>
      <p className="-mt-3 text-xs text-text-muted">{t('tool.desc_hint')}</p>
      {errors.description && <p className="text-xs text-risk-attack">{errors.description}</p>}

      <section className="space-y-5 rounded-lg border border-border bg-surface p-5">
        <h2 className="text-sm font-semibold text-text">{t('tool.more_options')}</h2>
        <div className="space-y-6">
          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-slug">
                {t('form.slug')}
              </label>
              <Input
                id="tool-slug"
                value={slug}
                disabled={isEdit}
                onChange={(e) => {
                  setSlugTouched(true);
                  setSlug(slugify(e.target.value));
                }}
              />
              {errors.slug && <p className="mt-1 text-xs text-risk-attack">{errors.slug}</p>}
            </div>
          </div>
          <div>
            <p className="mb-1 text-sm text-text-muted">{t('form.extra_sections')}</p>
            <div className="flex flex-wrap gap-1.5">
              {sections
                ?.filter((s) => s.slug !== section && isVisibleSection(s.slug))
                .map((s) => (
                  <CheckboxChip
                    key={s.slug}
                    label={lang === 'en' ? s.en : s.uz}
                    checked={extraSections.includes(s.slug)}
                    onChange={() => toggleExtraSection(s.slug)}
                  />
                ))}
            </div>
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <div>
              <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-homepage">
                {t('form.homepage')}
              </label>
              <Input
                id="tool-homepage"
                value={homepage}
                onChange={(e) => setHomepage(e.target.value)}
              />
            </div>
            <div>
              <label className="mb-1 block text-sm text-text-muted" htmlFor="tool-repo">
                {t('form.repo')}
              </label>
              <Input id="tool-repo" value={repo} onChange={(e) => setRepo(e.target.value)} />
            </div>
          </div>

          <div>
            <p className="mb-1 text-sm text-text-muted">{t('form.os')}</p>
            <div className="flex flex-wrap gap-1.5">
              {ALL_OS.map((o) => (
                <CheckboxChip
                  key={o}
                  label={t(osKey(o))}
                  checked={os.includes(o)}
                  onChange={() => toggleOs(o)}
                />
              ))}
            </div>
          </div>
        </div>
      </section>

      <section className="space-y-5 rounded-lg border border-border bg-surface p-5">
        <h2 className="text-sm font-semibold text-text">{t('form.install')}</h2>
        <p className="-mt-3 text-xs text-text-muted">{t('form.install_hint')}</p>
        <div>
          <div className="space-y-2">
            {install.map((row, i) => (
              <div key={i} className="grid grid-cols-[9rem_minmax(0,1fr)_auto] items-start gap-2">
                <Select
                  value={row.method}
                  onChange={(e) => updateInstallRow(i, { method: e.target.value })}
                  aria-label={t('form.install_method')}
                >
                  {(INSTALL_METHODS.includes(row.method)
                    ? INSTALL_METHODS
                    : [row.method, ...INSTALL_METHODS]
                  ).map((m) => (
                    <option key={m} value={m}>
                      {m}
                    </option>
                  ))}
                </Select>
                <Textarea
                  ref={autoGrowInstall}
                  value={installDisplayValue(row.command)}
                  onChange={(e) => {
                    updateInstallRow(i, { command: e.target.value });
                    autoGrowInstall(e.target);
                  }}
                  onPaste={(e) => handleInstallPaste(i, e)}
                  onBlur={(e) => handleInstallBlur(i, e)}
                  aria-label={t('form.install_command')}
                  placeholder="go install github.com/…@latest"
                  rows={1}
                  className="resize-none overflow-hidden font-mono"
                />
                <div className="flex gap-1">
                  <IconButton
                    aria-label={t('form.move_up')}
                    size="sm"
                    disabled={i === 0}
                    onClick={() => moveInstallRow(i, -1)}
                  >
                    <ArrowUp size={16} />
                  </IconButton>
                  <IconButton
                    aria-label={t('form.move_down')}
                    size="sm"
                    disabled={i === install.length - 1}
                    onClick={() => moveInstallRow(i, 1)}
                  >
                    <ArrowDown size={16} />
                  </IconButton>
                  <IconButton
                    aria-label={t('form.remove_row')}
                    size="sm"
                    onClick={() => removeInstallRow(i)}
                  >
                    <Trash2 size={16} />
                  </IconButton>
                </div>
              </div>
            ))}
            <Button type="button" size="sm" variant="secondary" onClick={addInstallRow}>
              <Plus size={14} aria-hidden="true" />
              {t('form.add_row')}
            </Button>
          </div>
        </div>
      </section>

      <section className="space-y-5 rounded-lg border border-border bg-surface p-5">
        <h2 className="text-sm font-semibold text-text">{t('form.icon')}</h2>
        <div>
          <IconPicker
            slug={slug}
            name={name}
            value={icon}
            onChange={setIcon}
            canUpload={isEdit}
            stagedUrl={iconUrl}
            onStageUrl={setIconUrl}
          />
        </div>
      </section>

      <CatalogueReview
        checks={[
          {
            label: 'toolbox.quality_translation',
            state: qualityChecks.translation(reviewTool) ? 'missing' : 'ok',
          },
          {
            label: 'toolbox.quality_sources',
            state: qualityChecks.sources(reviewTool) ? 'missing' : 'ok',
          },
          {
            label: 'toolbox.quality_install',
            state: qualityChecks.install(reviewTool) ? 'missing' : 'ok',
          },
          { label: 'review.unique_tool', state: duplicateState },
        ]}
        action={
          isEdit ? undefined : (
            <Button
              type="button"
              size="sm"
              variant="secondary"
              disabled={!slug.trim() || duplicate.isPending}
              onClick={() => duplicate.mutate(slug.trim())}
            >
              {t('review.check_duplicate')}
            </Button>
          )
        }
      />
      {duplicate.isError && (
        <p role="alert" className="text-sm text-risk-attack">
          {t('toolbox.load_error')}
        </p>
      )}
      {Object.entries(errors)
        .filter(([k]) => k === '_' || k.startsWith('install') || k === 'icon')
        .map(([k, m]) => (
          <p key={k} role="alert" className="text-sm text-risk-attack">
            {m}
          </p>
        ))}
      <div className="flex items-center justify-between border-t border-border pt-4">
        <Button onClick={handleSubmit} disabled={pending}>
          {t('form.save')}
        </Button>
        {isEdit && (
          <Button type="button" variant="danger" onClick={handleDelete}>
            {t('form.delete')}
          </Button>
        )}
      </div>
    </div>
  );
}
