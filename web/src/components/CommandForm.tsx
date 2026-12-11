// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import type { Lang } from '@/lib/i18n';
import { useRouter } from 'next/navigation';
import { Plus, Trash2 } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { osKey, riskKey, tagKey, targetKey } from '@/lib/labels';
import { ApiError } from '@/lib/api';
import { useTool, useCreateCategory } from '@/hooks/useTools';
import {
  useCreateCommand,
  usePatchCommand,
  useDeleteCommand,
  useCheckDuplicate,
} from '@/hooks/useCommands';
import type { CommandInput } from '@/hooks/useCommands';
import { Input } from '@/components/ui/Input';
import { Textarea } from '@/components/ui/Textarea';
import { Select } from '@/components/ui/Select';
import { CheckboxChip } from '@/components/ui/CheckboxChip';
import { RiskPicker } from '@/components/ui/RiskPicker';
import { Disclosure } from '@/components/ui/Disclosure';
import { Button } from '@/components/ui/Button';
import { CatalogueReview } from '@/components/CatalogueReview';
import { qualityChecks } from '@/lib/catalogueQuality';
import { IconButton } from '@/components/ui/IconButton';
import { Tabs } from '@/components/ui/Tabs';
import type { Command, ExplanationBody, Flag, OS, Risk, Tag, TargetKind } from '@/lib/types';

const ALL_OS: OS[] = ['linux', 'macos', 'windows'];
const ALL_TAGS: Tag[] = ['real', 'beginner', 'noisy', 'stealth'];
const ALL_TARGETS: TargetKind[] = ['ip', 'cidr', 'domain', 'subdomain', 'url', 'file'];
const ALL_RISKS: Risk[] = ['passive', 'noisy', 'attack'];

function emptyBody(): ExplanationBody {
  return { summary: '', flags: [], example: '', notes: '' };
}

function fieldErrors(err: unknown): Record<string, string> {
  if (!(err instanceof ApiError)) return { _: String(err) };
  if (!err.problem.errors) return { _: err.problem.detail ?? err.message };
  const out: Record<string, string> = {};
  for (const e of err.problem.errors) out[e.field] = e.message;
  return out;
}

export function CommandForm({ toolSlug, command }: { toolSlug: string; command?: Command }) {
  const { t, lang: uiLang } = useI18n();
  const router = useRouter();
  const isEdit = !!command;
  const { data: tool } = useTool(toolSlug);

  const [category, setCategory] = useState(command?.category ?? '');
  const [newCategoryName, setNewCategoryName] = useState('');
  const [titleUz, setTitleUz] = useState(command?.title.uz ?? '');
  const [titleEn, setTitleEn] = useState(command?.title.en ?? '');
  const [commandText, setCommandText] = useState(command?.command ?? '');
  const [lang, setLang] = useState<Lang>('uz');
  const [bodyUz, setBodyUz] = useState<ExplanationBody>(command?.explanation.uz ?? emptyBody());
  const [bodyEn, setBodyEn] = useState<ExplanationBody>(command?.explanation.en ?? emptyBody());
  const [targets, setTargets] = useState<TargetKind[]>(command?.targets ?? []);
  const [tags, setTags] = useState<Tag[]>(command?.tags ?? []);
  const [risk, setRisk] = useState<Risk | ''>(command?.risk ?? '');
  const [os, setOs] = useState<OS[]>(command?.os ?? []);
  const [author, setAuthor] = useState(command?.author ?? '');
  const [errors, setErrors] = useState<Record<string, string>>({});

  const createCategory = useCreateCategory(toolSlug);
  const create = useCreateCommand(toolSlug);
  const patch = usePatchCommand(toolSlug, command?.id ?? '');
  const remove = useDeleteCommand(toolSlug);
  const checkDuplicate = useCheckDuplicate();
  const checked = checkDuplicate.isSuccess && checkDuplicate.variables.command === commandText;
  const duplicate =
    checked && !!checkDuplicate.data.duplicate && checkDuplicate.data.duplicate !== command?.id;
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  function handleCommandTextChange(next: string) {
    setCommandText(next);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      if (next.trim() === '') return;
      checkDuplicate.mutate({ tool: toolSlug, command: next });
    }, 400);
  }

  function toggle<T>(list: T[], value: T, setList: (next: T[]) => void) {
    setList(list.includes(value) ? list.filter((x) => x !== value) : [...list, value]);
  }

  function updateBody(l: Lang, patchBody: Partial<ExplanationBody>) {
    if (l === 'uz') setBodyUz((b) => ({ ...b, ...patchBody }));
    else setBodyEn((b) => ({ ...b, ...patchBody }));
  }

  function addFlag(l: Lang) {
    const body = l === 'uz' ? bodyUz : bodyEn;
    updateBody(l, { flags: [...(body.flags ?? []), { flag: '', desc: '' }] });
  }

  function updateFlag(l: Lang, i: number, patchFlag: Partial<Flag>) {
    const body = l === 'uz' ? bodyUz : bodyEn;
    const flags = (body.flags ?? []).map((f, idx) => (idx === i ? { ...f, ...patchFlag } : f));
    updateBody(l, { flags });
  }

  function removeFlag(l: Lang, i: number) {
    const body = l === 'uz' ? bodyUz : bodyEn;
    updateBody(l, { flags: (body.flags ?? []).filter((_, idx) => idx !== i) });
  }

  // Creates the typed category (if any) and returns the slug to use.
  async function handleCreateCategory(): Promise<string> {
    const name = newCategoryName.trim();
    if (!name) return category;
    const base = name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '');
    // Non-latin names (e.g. Cyrillic) slugify to "" — fall back to a unique one.
    const slug = base || `cat-${(tool?.categories.length ?? 0) + 1}`;
    const taken = tool?.categories.find((c) => c.slug === slug);
    if (taken) {
      setCategory(taken.slug);
      setNewCategoryName('');
      return taken.slug;
    }
    const created = await createCategory.mutateAsync({
      slug,
      order: (tool?.categories.length ?? 0) * 10 + 10,
      name: { uz: name, en: name },
    });
    setCategory(created.slug);
    setNewCategoryName('');
    return created.slug;
  }

  function bodyOrUndefined(b: ExplanationBody): ExplanationBody | undefined {
    if (!b.summary.trim()) return undefined;
    return {
      summary: b.summary,
      flags: (b.flags ?? []).filter((f) => f.flag.trim() || f.desc.trim()),
      example: b.example || undefined,
      notes: b.notes || undefined,
    };
  }

  async function handleSubmit() {
    setErrors({});
    let chosen = category;
    try {
      // Typing a new category and pressing Save must just work.
      chosen = await handleCreateCategory();
    } catch (err) {
      setErrors(fieldErrors(err));
      return;
    }
    const body: CommandInput = {
      category: chosen,
      title: { uz: titleUz || undefined, en: titleEn || undefined },
      command: commandText,
      explanation: { uz: bodyOrUndefined(bodyUz), en: bodyOrUndefined(bodyEn) },
      targets,
      tags,
      risk: risk || 'passive',
      os,
      author: author || undefined,
    };
    if (isEdit && command) {
      patch.mutate(body, {
        onSuccess: () => router.push(`/tool?slug=${encodeURIComponent(toolSlug)}`),
        onError: (err) => setErrors(fieldErrors(err)),
      });
      return;
    }
    create.mutate(body, {
      onSuccess: () => router.push(`/tool?slug=${encodeURIComponent(toolSlug)}`),
      onError: (err) => setErrors(fieldErrors(err)),
    });
  }

  function handleDelete() {
    if (!command) return;
    remove.mutate(command.id, {
      onSuccess: () => router.push(`/tool?slug=${encodeURIComponent(toolSlug)}`),
    });
  }

  const pending = create.isPending || patch.isPending;
  const activeBody = lang === 'uz' ? bodyUz : bodyEn;

  return (
    <div className="max-w-4xl space-y-6">
      <h1 className="text-xl font-semibold text-text">
        {t(isEdit ? 'command.edit' : 'command.new')}
      </h1>

      <section className="space-y-5 rounded-lg border border-border bg-surface p-5">
        <h2 className="text-sm font-semibold text-text">{t('command.section_basics')}</h2>
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-sm text-text-muted" htmlFor="cmd-category">
              {t('form.category')} *
            </label>
            <div className="space-y-2 rounded-lg border border-border bg-surface-2/40 p-2.5">
              <Select
                id="cmd-category"
                value={category}
                onChange={(e) => setCategory(e.target.value)}
              >
                <option value="">{t('form.select_placeholder')}</option>
                {tool?.categories.map((c) => (
                  <option key={c.slug} value={c.slug}>
                    {(uiLang === 'en' ? c.name.en : c.name.uz) || c.name.uz || c.name.en || c.slug}
                  </option>
                ))}
              </Select>
              <div className="flex items-center gap-2 px-0.5 text-[11px] text-text-muted">
                <span className="h-px flex-1 bg-border" aria-hidden="true" />
                {t('form.or_new_category')}
                <span className="h-px flex-1 bg-border" aria-hidden="true" />
              </div>
              <div className="flex gap-2">
                <Input
                  value={newCategoryName}
                  onChange={(e) => setNewCategoryName(e.target.value)}
                  placeholder={t('form.new_category_placeholder')}
                  className="h-9 text-sm"
                />
                <Button
                  type="button"
                  size="sm"
                  variant="secondary"
                  onClick={() =>
                    void handleCreateCategory().catch((err) => setErrors(fieldErrors(err)))
                  }
                >
                  {t('form.add')}
                </Button>
              </div>
            </div>
            {errors.category && <p className="mt-1 text-xs text-risk-attack">{errors.category}</p>}
          </div>
          <div>
            <p className="mb-1 text-sm text-text-muted">{t('form.risk')}</p>
            <RiskPicker
              value={risk}
              onChange={setRisk}
              options={ALL_RISKS.map((r) => ({ value: r, label: t(riskKey(r)) }))}
            />
            {errors.risk && <p className="mt-1 text-xs text-risk-attack">{errors.risk}</p>}
          </div>
        </div>

        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-sm text-text-muted" htmlFor="cmd-title-uz">
              {t('form.title')} (UZ)
            </label>
            <Input id="cmd-title-uz" value={titleUz} onChange={(e) => setTitleUz(e.target.value)} />
          </div>
          <div>
            <label className="mb-1 block text-sm text-text-muted" htmlFor="cmd-title-en">
              {t('form.title')} (EN)
            </label>
            <Input id="cmd-title-en" value={titleEn} onChange={(e) => setTitleEn(e.target.value)} />
          </div>
        </div>
      </section>

      <section className="space-y-2 rounded-lg border border-primary/25 bg-surface p-5">
        <label className="block text-sm font-semibold text-text" htmlFor="cmd-command">
          {t('form.command')} *
        </label>
        <Textarea
          id="cmd-command"
          rows={3}
          value={commandText}
          onChange={(e) => handleCommandTextChange(e.target.value)}
          className="font-mono"
        />
        <p className="text-xs text-text-muted">{t('form.placeholder_hint')}</p>
        {duplicate && <p className="text-xs text-risk-noisy">{t('form.duplicate_warning')}</p>}
        {errors.command && <p className="text-xs text-risk-attack">{errors.command}</p>}
      </section>

      <section className="space-y-4 rounded-lg border border-border bg-surface p-5">
        <h2 className="text-sm font-semibold text-text">{t('command.section_explanation')}</h2>
        <Tabs
          items={[
            { id: 'uz', label: 'UZ' },
            { id: 'en', label: 'EN' },
          ]}
          activeId={lang}
          onChange={(id) => setLang(id as Lang)}
        />
        <div className="space-y-3">
          <Textarea
            rows={2}
            value={activeBody.summary}
            onChange={(e) => updateBody(lang, { summary: e.target.value })}
            placeholder={t('form.summary_placeholder')}
          />
          <Disclosure
            summary={t('command.more_detail')}
            defaultOpen={
              isEdit || !!(activeBody.flags?.length || activeBody.example || activeBody.notes)
            }
          >
            <div className="space-y-1.5">
              <p className="text-sm text-text-muted">{t('command.flags')}</p>
              {(activeBody.flags ?? []).map((f, i) => (
                <div key={i} className="flex gap-2">
                  <Input
                    value={f.flag}
                    onChange={(e) => updateFlag(lang, i, { flag: e.target.value })}
                    placeholder="-sV"
                    className="h-8 w-28 font-mono text-sm"
                  />
                  <Input
                    value={f.desc}
                    onChange={(e) => updateFlag(lang, i, { desc: e.target.value })}
                    className="h-8 flex-1 text-sm"
                  />
                  <IconButton
                    aria-label={t('form.remove_row')}
                    size="sm"
                    onClick={() => removeFlag(lang, i)}
                  >
                    <Trash2 size={16} />
                  </IconButton>
                </div>
              ))}
              <Button type="button" size="sm" variant="secondary" onClick={() => addFlag(lang)}>
                <Plus size={14} aria-hidden="true" />
                {t('form.add_row')}
              </Button>
            </div>
            <Input
              value={activeBody.example ?? ''}
              onChange={(e) => updateBody(lang, { example: e.target.value })}
              placeholder={t('command.example')}
              className="font-mono"
            />
            <Textarea
              rows={2}
              value={activeBody.notes ?? ''}
              onChange={(e) => updateBody(lang, { notes: e.target.value })}
              placeholder={t('command.notes')}
            />
          </Disclosure>
        </div>
      </section>

      <section className="space-y-5 rounded-lg border border-border bg-surface p-5">
        <h2 className="text-sm font-semibold text-text">{t('command.more_options')}</h2>
        <div className="space-y-4">
          <div>
            <p className="mb-1 text-sm text-text-muted">{t('command.targets')}</p>
            <div className="flex flex-wrap gap-1.5">
              {ALL_TARGETS.map((tk) => (
                <CheckboxChip
                  key={tk}
                  label={t(targetKey(tk))}
                  checked={targets.includes(tk)}
                  onChange={() => toggle(targets, tk, setTargets)}
                />
              ))}
            </div>
          </div>
          <div>
            <p className="mb-1 text-sm text-text-muted">{t('filter.tags')}</p>
            <div className="flex flex-wrap gap-1.5">
              {ALL_TAGS.map((tag) => (
                <CheckboxChip
                  key={tag}
                  label={t(tagKey(tag))}
                  checked={tags.includes(tag)}
                  onChange={() => toggle(tags, tag, setTags)}
                />
              ))}
            </div>
          </div>
          <div>
            <p className="mb-1 text-sm text-text-muted">{t('command.os')}</p>
            <div className="flex flex-wrap gap-1.5">
              {ALL_OS.map((o) => (
                <CheckboxChip
                  key={o}
                  label={t(osKey(o))}
                  checked={os.includes(o)}
                  onChange={() => toggle(os, o, setOs)}
                />
              ))}
            </div>
          </div>
          <div>
            <label className="mb-1 block text-sm text-text-muted" htmlFor="cmd-author">
              {t('command.author')}
            </label>
            <Input
              id="cmd-author"
              value={author}
              onChange={(e) => setAuthor(e.target.value)}
              className="max-w-xs"
            />
          </div>
        </div>
      </section>

      <CatalogueReview
        checks={[
          {
            label: 'toolbox.quality_translation',
            state:
              titleUz.trim() && titleEn.trim() && bodyUz.summary.trim() && bodyEn.summary.trim()
                ? 'ok'
                : 'missing',
          },
          {
            label: 'review.tool_source',
            state: !tool ? 'pending' : qualityChecks.sources(tool) ? 'missing' : 'ok',
          },
          {
            label: 'toolbox.quality_install',
            state: !tool ? 'pending' : qualityChecks.install(tool) ? 'missing' : 'ok',
          },
          {
            label: 'review.unique_command',
            state: !checked ? 'pending' : duplicate ? 'missing' : 'ok',
          },
        ]}
      />
      {errors._ && (
        <p role="alert" className="text-sm text-risk-attack">
          {errors._}
        </p>
      )}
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
