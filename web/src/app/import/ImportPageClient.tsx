// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useMemo, useRef, useState } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import clsx from 'clsx';
import {
  AlertTriangle,
  Check,
  CheckCircle2,
  Copy,
  Download,
  FileJson,
  Sparkles,
  Wand2,
  XCircle,
} from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { riskKey } from '@/lib/labels';
import { ApiError } from '@/lib/api';
import { useAiPrompt, useImportCommit, useImportFormat, useImportParse } from '@/hooks/useImport';
import type { ImportCommitResult, ImportItem, ImportParsed, ImportStatus } from '@/hooks/useImport';
import { useSections, useTool, useToolDirectory } from '@/hooks/useTools';
import { groupSections, isVisibleSection } from '@/components/sectionIcons';
import { JsonEditor } from '@/components/JsonEditor';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Checkbox } from '@/components/ui/Checkbox';
import { RiskBadge } from '@/components/ui/RiskBadge';
import { useToast } from '@/components/ui/Toast';
import type { Risk } from '@/lib/types';

const EXAMPLE = `{
  "toolbook_import": 1,
  "tool": "mytool",
  "tool_info": {
    "name": "My Tool",
    "section": "basic",
    "description": { "uz": "Qisqa tavsif", "en": "Short description" }
  },
  "categories": [
    { "slug": "basics", "name": { "uz": "Asoslar", "en": "Basics" } }
  ],
  "commands": [
    {
      "category": "basics",
      "title": { "uz": "Versiyani ko'rish", "en": "Show version" },
      "command": "mytool --version",
      "explanation": {
        "uz": { "summary": "O'rnatilgan versiyani chiqaradi." },
        "en": { "summary": "Prints the installed version." }
      },
      "risk": "passive"
    },
    {
      "category": "basics",
      "title": { "uz": "Hostni tekshirish", "en": "Probe a host" },
      "command": "mytool probe {{IP}}",
      "explanation": {
        "uz": { "summary": "Hostga so'rov yuboradi." },
        "en": { "summary": "Sends a request to the host." }
      },
      "risk": "noisy"
    }
  ]
}
`;

const STATUS_ICON: Record<ImportStatus, typeof Check> = {
  valid: CheckCircle2,
  fixed: Wand2,
  duplicate: Copy,
  warning: AlertTriangle,
  error: XCircle,
};

const STATUS_STYLE: Record<ImportStatus, string> = {
  valid: 'text-risk-passive',
  fixed: 'text-secondary',
  duplicate: 'text-risk-noisy',
  warning: 'text-risk-noisy',
  error: 'text-risk-attack',
};

const STATUSES: ImportStatus[] = ['valid', 'fixed', 'warning', 'duplicate', 'error'];
const DEFAULT_SELECTED: ImportStatus[] = ['valid', 'fixed', 'warning'];

function StepBar({ step }: { step: 1 | 2 | 3 }) {
  const { t } = useI18n();
  const steps = [t('import.step_input'), t('import.step_check'), t('import.step_save')];
  return (
    <ol className="flex items-center gap-2 text-sm" aria-label={t('import.title')}>
      {steps.map((label, i) => {
        const n = i + 1;
        const done = n < step;
        const current = n === step;
        return (
          <li
            key={label}
            className="flex items-center gap-2"
            aria-current={current ? 'step' : undefined}
          >
            <span
              className={clsx(
                'inline-flex h-6 w-6 items-center justify-center rounded-full border text-xs',
                current && 'border-primary bg-primary text-primary-fg',
                done && 'border-primary text-primary',
                !current && !done && 'border-border text-text-muted',
              )}
            >
              {done ? <Check size={13} aria-hidden="true" /> : n}
            </span>
            <span className={current ? 'text-text' : 'text-text-muted'}>{label}</span>
            {n < 3 && <span className="mx-1 h-px w-6 bg-border" aria-hidden="true" />}
          </li>
        );
      })}
    </ol>
  );
}

function AiPromptPanel({ tool }: { tool: string }) {
  const { t, lang } = useI18n();
  const { show, error } = useToast();
  const [open, setOpen] = useState(false);
  const [pLang, setPLang] = useState<'uz' | 'en'>(lang === 'en' ? 'en' : 'uz');
  // fetched right away so the one-click copy button below always works
  const { data } = useAiPrompt(tool, pLang, true);

  async function copy() {
    if (!data) return;
    try {
      await navigator.clipboard.writeText(data.prompt);
      show(t('import.ai_copied'));
    } catch {
      error(t('code.copy_fallback'));
    }
  }

  return (
    <section className="tb-card tb-rise rounded-lg border border-primary/40 bg-gradient-to-r from-primary/10 to-transparent p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="max-w-2xl">
          <h2 className="flex items-center gap-2 font-medium text-text">
            <Sparkles size={16} className="text-primary" aria-hidden="true" />
            {t('import.ai_title')}
          </h2>
          <p className="mt-1 text-sm text-text-muted">{t('import.ai_sub')}</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button size="sm" onClick={() => void copy()} disabled={!data}>
            <Copy size={14} aria-hidden="true" />
            {t('import.ai_copy')}
          </Button>
          <Button
            variant="secondary"
            size="sm"
            onClick={() => setOpen((v) => !v)}
            aria-expanded={open}
          >
            {open ? t('import.ai_hide') : t('import.ai_show')}
          </Button>
        </div>
      </div>
      {open && (
        <div className="mt-4 space-y-3">
          <div className="flex flex-wrap items-center gap-3">
            <label className="flex items-center gap-2 text-sm text-text-muted">
              {t('import.ai_lang')}
              <Select
                value={pLang}
                onChange={(e) => setPLang(e.target.value as 'uz' | 'en')}
                className="h-9 w-28"
              >
                <option value="uz">UZ</option>
                <option value="en">EN</option>
              </Select>
            </label>
          </div>
          <pre className="max-h-72 overflow-auto rounded-md border border-border bg-surface-2 p-3 font-mono text-xs whitespace-pre-wrap text-text">
            {data?.prompt ?? '…'}
          </pre>
        </div>
      )}
    </section>
  );
}

export function ImportPageClient() {
  const { t, lang } = useI18n();
  const { show, error } = useToast();
  const searchParams = useSearchParams();
  const fileRef = useRef<HTMLInputElement>(null);
  const previewRequest = useRef(0);

  const [text, setText] = useState('');
  const [toolChoice, setToolChoice] = useState(searchParams.get('tool') ?? '');
  const [category, setCategory] = useState('');
  const [risk, setRisk] = useState<Risk | ''>('');
  const [parsed, setParsed] = useState<ImportParsed | null>(null);
  const [parseError, setParseError] = useState<{
    msg: string;
    context: string;
    line: number | null;
  } | null>(null);
  const [selected, setSelected] = useState<Set<number>>(new Set());
  const [filter, setFilter] = useState<ImportStatus | 'all'>('all');
  const [onDuplicate, setOnDuplicate] = useState<'skip' | 'overwrite'>('skip');
  const [toolName, setToolName] = useState('');
  const [toolSection, setToolSection] = useState('');
  const [result, setResult] = useState<ImportCommitResult | null>(null);

  const { data: allTools } = useToolDirectory();
  const { data: sections } = useSections();
  const { data: toolDetail } = useTool(toolChoice);
  const parse = useImportParse();
  const format = useImportFormat();
  const commit = useImportCommit();

  const step: 1 | 2 | 3 = result ? 3 : parsed ? 2 : 1;
  const lineCount = text === '' ? 0 : text.split('\n').length;

  function resetPreview() {
    previewRequest.current++;
    setParsed(null);
    setParseError(null);
    setResult(null);
  }

  function changeText(next: string) {
    setText(next);
    resetPreview();
  }

  async function loadFile(file: File | undefined) {
    if (!file) return;
    if (file.size > 5 * 1024 * 1024) {
      error(t('import.file_too_big'));
      return;
    }
    resetPreview();
    const request = previewRequest.current;
    try {
      const next = await file.text();
      if (request === previewRequest.current) changeText(next);
    } catch (err) {
      if (request === previewRequest.current) handleProblem(err);
    }
  }

  function handleProblem(err: unknown): void {
    if (!(err instanceof ApiError)) {
      error(t('error.load_failed'));
      return;
    }
    // The server's context block marks the failing line with a "^" row; the
    // row right above it carries that line's number.
    const ctx = err.problem.errors?.[0]?.message ?? '';
    const rows = ctx.split('\n');
    const caret = rows.findIndex((r) => /^\s*\|\s*\^/.test(r));
    const num = caret > 0 ? /^\s*(\d+) \|/.exec(rows[caret - 1] ?? '') : null;
    setParseError({ msg: err.message, context: ctx, line: num ? Number(num[1]) : null });
  }

  function handleFormat() {
    const request = ++previewRequest.current;
    format.mutate(text, {
      onSuccess: (res) => {
        if (request !== previewRequest.current) return;
        setParseError(null);
        if (res.formatted_text.trim() !== text.trim()) {
          setText(res.formatted_text);
          show(
            res.fixes.length > 0
              ? `${t('import.formatted')} · ${res.fixes.length} ${t('import.fixes_count')}`
              : t('import.formatted'),
          );
        } else {
          show(t('import.nothing_to_fix'));
        }
        resetPreview();
      },
      onError: (err) => {
        if (request === previewRequest.current) handleProblem(err);
      },
    });
  }

  function handleCheck() {
    resetPreview();
    const request = previewRequest.current;
    parse.mutate(
      {
        text,
        tool: toolChoice || undefined,
        default_category: category || undefined,
        default_risk: risk || undefined,
      },
      {
        onSuccess: (res) => {
          if (request !== previewRequest.current) return;
          setParsed(res);
          setToolName(res.tool_info?.name ?? '');
          const section = res.tool_info?.section ?? '';
          setToolSection(isVisibleSection(section) ? section : '');
          setSelected(
            new Set(
              res.items.filter((i) => DEFAULT_SELECTED.includes(i.status)).map((i) => i.index),
            ),
          );
          setFilter('all');
        },
        onError: (err) => {
          if (request === previewRequest.current) handleProblem(err);
        },
      },
    );
  }

  function handleDownload() {
    const blob = new Blob([parsed?.repaired_text ?? text], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `toolbook-import-${parsed?.tool || 'commands'}.json`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function handleSave() {
    if (!parsed || parse.isPending || format.isPending || commit.isPending) return;
    const tool = parsed.tool || toolChoice;
    const request = previewRequest.current;
    commit.mutate(
      {
        tool,
        tool_info: parsed.tool_exists
          ? undefined
          : {
              ...(parsed.tool_info ?? { slug: tool, os: [], description: {} }),
              slug: tool,
              name: toolName,
              section: toolSection,
              os: parsed.tool_info?.os ?? [],
              description: parsed.tool_info?.description ?? {},
            },
        categories: parsed.new_categories,
        items: parsed.items.filter((i) => selected.has(i.index)).map((i) => i.command),
        on_duplicate: onDuplicate,
      },
      {
        onSuccess: (res) => {
          if (request === previewRequest.current) setResult(res);
          show(
            `${res.added} ${t('import.result_added')}${res.skipped ? ` · ${res.skipped} ${t('import.result_skipped')}` : ''}`,
            {
              title: t('toast.import_done'),
              variant: res.errors.length ? 'info' : 'success',
              action: {
                label: t('toast.open_tool'),
                href: `/tool?slug=${encodeURIComponent(res.tool)}`,
              },
            },
          );
        },
        onError: (err) => {
          if (err instanceof ApiError) error(err.message);
          else error(t('error.load_failed'));
        },
      },
    );
  }

  function toggle(index: number) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  }

  const visible = useMemo(
    () => (parsed ? parsed.items.filter((i) => filter === 'all' || i.status === filter) : []),
    [parsed, filter],
  );
  const selectableVisible = visible.filter((i) => i.status !== 'error');
  const allVisibleSelected =
    selectableVisible.length > 0 && selectableVisible.every((i) => selected.has(i.index));
  const effectiveTool = parsed?.tool || toolChoice;
  const needsToolInfo = !!parsed && !parsed.tool_exists;
  const canSave =
    !!parsed &&
    selected.size > 0 &&
    !!effectiveTool &&
    (!needsToolInfo || (toolName.trim() !== '' && toolSection !== ''));

  return (
    <div className="space-y-6">
      <header className="tb-rise space-y-3">
        <p className="tb-eyebrow">{t('add.menu_title')}</p>
        <h1 className="text-3xl text-text">{t('import.title')}</h1>
        <p className="max-w-2xl text-sm text-text-muted">{t('import.sub')}</p>
        <StepBar step={step} />
      </header>

      {result ? (
        <section className="tb-card tb-rise rounded-lg border border-border bg-surface p-6">
          <h2 className="flex items-center gap-2 text-lg text-text">
            <CheckCircle2 size={20} className="text-risk-passive" aria-hidden="true" />
            {t('import.result_title')}
          </h2>
          <p className="mt-3 flex flex-wrap gap-x-6 gap-y-1 text-sm">
            <span>
              <b className="font-numeral text-2xl text-text">{result.added}</b>{' '}
              {t('import.result_added')}
            </span>
            {result.overwritten > 0 && (
              <span>
                <b className="font-numeral text-2xl text-text">{result.overwritten}</b>{' '}
                {t('import.result_overwritten')}
              </span>
            )}
            <span>
              <b className="font-numeral text-2xl text-text">{result.skipped}</b>{' '}
              {t('import.result_skipped')}
            </span>
            <span className={result.errors.length ? 'text-risk-attack' : ''}>
              <b className="font-numeral text-2xl">{result.errors.length}</b>{' '}
              {t('import.result_errors')}
            </span>
          </p>
          {result.errors.length > 0 && (
            <ul className="mt-3 space-y-1 text-xs text-risk-attack">
              {result.errors.slice(0, 10).map((e) => (
                <li key={e.index}>
                  #{e.index + 1}: {e.message}
                </li>
              ))}
            </ul>
          )}
          <div className="mt-5 flex gap-3">
            <Link
              href={`/tool?slug=${encodeURIComponent(result.tool)}`}
              className="inline-flex h-10 items-center rounded-md bg-primary px-4 text-sm font-medium text-primary-fg"
            >
              {t('import.open_tool')}
            </Link>
            <Button
              variant="secondary"
              onClick={() => {
                setText('');
                resetPreview();
              }}
            >
              {t('import.import_more')}
            </Button>
          </div>
        </section>
      ) : (
        <>
          {!parsed && <AiPromptPanel tool={effectiveTool} />}
          <section
            className="tb-card tb-rise rounded-lg border border-border bg-surface p-5"
            style={{ animationDelay: '80ms' }}
          >
            <h2 className="tb-eyebrow">{t('import.where')}</h2>
            <p className="mt-2 text-sm text-text-muted">{t('import.auto_note')}</p>
            <details className="mt-3" open={!!toolChoice || undefined}>
              <summary className="cursor-pointer text-sm text-primary">
                {t('import.advanced')}
              </summary>
              <div className="mt-4 grid gap-4 md:grid-cols-3">
                <label className="block text-sm text-text-muted">
                  {t('import.tool')}
                  <Select
                    value={toolChoice}
                    onChange={(e) => {
                      setToolChoice(e.target.value);
                      setCategory('');
                      resetPreview();
                    }}
                    className="mt-1"
                  >
                    <option value="">{t('import.tool_from_json')}</option>
                    {allTools?.map((tool) => (
                      <option key={tool.slug} value={tool.slug}>
                        {tool.name}
                      </option>
                    ))}
                  </Select>
                </label>
                <label className="block text-sm text-text-muted">
                  {t('import.category')}
                  <Select
                    value={category}
                    onChange={(e) => {
                      setCategory(e.target.value);
                      resetPreview();
                    }}
                    disabled={!toolChoice}
                    className="mt-1"
                  >
                    <option value="">—</option>
                    {toolDetail?.categories.map((c) => (
                      <option key={c.slug} value={c.slug}>
                        {(lang === 'en' ? c.name.en : c.name.uz) || c.slug}
                      </option>
                    ))}
                  </Select>
                  <span className="mt-1 block text-xs">{t('import.category_hint')}</span>
                </label>
                <label className="block text-sm text-text-muted">
                  {t('import.risk')}
                  <Select
                    value={risk}
                    onChange={(e) => {
                      setRisk(e.target.value as Risk | '');
                      resetPreview();
                    }}
                    className="mt-1"
                  >
                    <option value="">{t('import.risk_none')}</option>
                    {(['passive', 'noisy', 'attack'] as Risk[]).map((r) => (
                      <option key={r} value={r}>
                        {t(riskKey(r))}
                      </option>
                    ))}
                  </Select>
                  <span className="mt-1 block text-xs">{t('import.risk_hint')}</span>
                </label>
              </div>
            </details>
          </section>

          <section
            className="tb-card tb-rise rounded-lg border border-border bg-surface p-5"
            style={{ animationDelay: '160ms' }}
          >
            <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
              <h2 className="tb-eyebrow flex items-center gap-2">
                <FileJson size={14} aria-hidden="true" />
                {t('import.editor')}
                <span className="font-mono normal-case tracking-normal">
                  {lineCount} {t('import.lines')} · {text.length.toLocaleString()}{' '}
                  {t('import.chars')}
                </span>
              </h2>
              <div className="flex flex-wrap gap-2">
                <Button variant="secondary" size="sm" onClick={() => fileRef.current?.click()}>
                  {t('import.choose_file')}
                </Button>
                <input
                  ref={fileRef}
                  type="file"
                  accept=".json,application/json,.txt"
                  className="hidden"
                  onChange={(event) => {
                    const file = event.target.files?.[0];
                    event.target.value = '';
                    void loadFile(file);
                  }}
                />
                <Button variant="ghost" size="sm" onClick={() => changeText(EXAMPLE)}>
                  {t('import.example')}
                </Button>
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={handleFormat}
                  disabled={!text.trim() || format.isPending || parse.isPending || commit.isPending}
                >
                  <Wand2 size={14} aria-hidden="true" />
                  {t('import.format')}
                </Button>
                <Button variant="ghost" size="sm" onClick={handleDownload} disabled={!text.trim()}>
                  <Download size={14} aria-hidden="true" />
                  {t('import.download')}
                </Button>
                <Button variant="ghost" size="sm" onClick={() => changeText('')} disabled={!text}>
                  {t('import.clear')}
                </Button>
              </div>
            </div>
            <JsonEditor
              value={text}
              onChange={changeText}
              errorLine={parseError?.line}
              onFile={(file) => void loadFile(file)}
            />
            {parseError && (
              <div
                role="alert"
                className="mt-3 rounded-md border border-risk-attack/50 bg-risk-attack/10 p-3 text-sm"
              >
                <p className="font-medium text-risk-attack">{t('import.error_title')}</p>
                <p className="mt-1 text-text">{parseError.msg}</p>
                {parseError.context && (
                  <pre className="mt-2 overflow-x-auto font-mono text-xs text-text-muted">
                    {parseError.context}
                  </pre>
                )}
              </div>
            )}
            <div className="mt-4 flex items-center gap-3">
              <Button
                onClick={handleCheck}
                disabled={!text.trim() || parse.isPending || format.isPending || commit.isPending}
              >
                {parse.isPending ? t('import.checking') : t('import.check')}
              </Button>
            </div>
          </section>
        </>
      )}

      {parsed && !result && (
        <section className="tb-card tb-rise space-y-4 rounded-lg border border-border bg-surface p-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h2 className="tb-eyebrow">{t('import.summary')}</h2>
            <p className="font-mono text-xs text-text-muted">
              {parsed.summary.total} ·{' '}
              {STATUSES.map((s) => `${parsed.summary[s]} ${t(`import.status.${s}`)}`).join(' · ')}
            </p>
          </div>

          {parsed.tool_exists && (
            <p className="rounded-md border border-border bg-surface-2 p-3 text-sm text-text-muted">
              <b className="text-text">{effectiveTool}</b> — {t('import.existing_tool')}
            </p>
          )}

          {parsed.items.length === 0 && (
            <p className="text-sm text-text-muted">{t('import.no_commands')}</p>
          )}

          {parsed.fixes.length > 0 && (
            <details className="rounded-md border border-border bg-surface-2 p-3 text-sm">
              <summary className="cursor-pointer text-text">
                <Wand2 size={14} className="mr-1.5 inline text-secondary" aria-hidden="true" />
                {t('import.fixes_title')} — {parsed.fixes.length} {t('import.fixes_count')}
              </summary>
              <ul className="mt-2 max-h-40 space-y-1 overflow-auto font-mono text-xs text-text-muted">
                {parsed.fixes.map((f, i) => (
                  <li key={i}>
                    <span className="text-text">
                      {f.line}:{f.col}
                    </span>{' '}
                    {f.msg}
                  </li>
                ))}
              </ul>
            </details>
          )}

          {(parsed.new_categories.length > 0 || needsToolInfo) && (
            <div className="space-y-3 rounded-md border border-border bg-surface-2 p-3 text-sm">
              {needsToolInfo && (
                <div>
                  <p className="font-medium text-text">
                    {t('import.new_tool')}:{' '}
                    <span className="font-mono text-primary">{effectiveTool || '—'}</span>
                  </p>
                  <div className="mt-2 grid gap-3 sm:grid-cols-2">
                    <label className="block text-text-muted">
                      {t('import.tool_name')}
                      <Input
                        value={toolName}
                        onChange={(e) => setToolName(e.target.value)}
                        className="mt-1"
                      />
                    </label>
                    <label className="block text-text-muted">
                      {t('import.tool_section')}
                      <Select
                        value={toolSection}
                        onChange={(e) => setToolSection(e.target.value)}
                        className="mt-1"
                      >
                        <option value="">—</option>
                        {groupSections(
                          (sections ?? []).filter((s) => isVisibleSection(s.slug)),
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
                    </label>
                  </div>
                </div>
              )}
              {parsed.new_categories.length > 0 && (
                <p className="text-text-muted">
                  {t('import.new_categories')}:{' '}
                  {parsed.new_categories.map((c) => (
                    <span
                      key={c.slug}
                      className="mr-1.5 rounded-sm bg-surface px-1.5 py-0.5 font-mono text-xs text-text"
                    >
                      {c.slug}
                    </span>
                  ))}
                </p>
              )}
            </div>
          )}

          {parsed.items.length > 0 && (
            <>
              <div
                className="flex flex-wrap items-center gap-2"
                role="group"
                aria-label={t('import.col_status')}
              >
                {(['all', ...STATUSES] as const).map((s) => {
                  const count = s === 'all' ? parsed.summary.total : parsed.summary[s];
                  if (s !== 'all' && count === 0) return null;
                  return (
                    <button
                      key={s}
                      type="button"
                      aria-pressed={filter === s}
                      onClick={() => setFilter(s)}
                      className={clsx(
                        'rounded-full px-3 py-1 text-xs transition-colors',
                        filter === s
                          ? 'bg-primary text-primary-fg'
                          : 'bg-surface-2 text-text-muted hover:text-text',
                      )}
                    >
                      {s === 'all' ? t('import.filter_all') : t(`import.status.${s}`)} · {count}
                    </button>
                  );
                })}
              </div>

              <div className="overflow-x-auto rounded-md border border-border">
                <table className="w-full min-w-[40rem] text-left text-sm">
                  <thead className="bg-surface-2 text-xs text-text-muted">
                    <tr>
                      <th className="w-10 px-3 py-2">
                        <input
                          type="checkbox"
                          aria-label={t('import.select_all')}
                          checked={allVisibleSelected}
                          onChange={() =>
                            setSelected((prev) => {
                              const next = new Set(prev);
                              for (const i of selectableVisible) {
                                if (allVisibleSelected) next.delete(i.index);
                                else next.add(i.index);
                              }
                              return next;
                            })
                          }
                          className="h-4 w-4 accent-primary"
                        />
                      </th>
                      <th className="px-2 py-2">#</th>
                      <th className="px-2 py-2">{t('import.col_status')}</th>
                      <th className="px-2 py-2">{t('import.col_category')}</th>
                      <th className="px-2 py-2">{t('import.col_title')}</th>
                      <th className="px-2 py-2">{t('import.col_command')}</th>
                      <th className="px-2 py-2">{t('import.col_risk')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {visible.map((it) => (
                      <ItemRow
                        key={it.index}
                        item={it}
                        checked={selected.has(it.index)}
                        onToggle={() => toggle(it.index)}
                      />
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex flex-wrap items-center gap-4 text-sm">
                  <span className="text-text-muted">
                    <b className="text-text">{selected.size}</b> {t('import.selected')}
                  </span>
                  <label className="flex items-center gap-2 text-text-muted">
                    {t('import.on_duplicate')}
                    <Select
                      value={onDuplicate}
                      onChange={(e) => setOnDuplicate(e.target.value as 'skip' | 'overwrite')}
                      className="h-9 w-40"
                    >
                      <option value="skip">{t('import.dup_skip')}</option>
                      <option value="overwrite">{t('import.dup_overwrite')}</option>
                    </Select>
                  </label>
                </div>
                <Button
                  onClick={handleSave}
                  disabled={!canSave || commit.isPending || parse.isPending || format.isPending}
                >
                  {commit.isPending ? t('import.saving') : `${t('import.save')} (${selected.size})`}
                </Button>
              </div>
            </>
          )}
        </section>
      )}
    </div>
  );
}

function ItemRow({
  item,
  checked,
  onToggle,
}: {
  item: ImportItem;
  checked: boolean;
  onToggle: () => void;
}) {
  const { t, lang } = useI18n();
  // rejected rows explain themselves right away; no click needed
  const [open, setOpen] = useState(item.status === 'error');
  const Icon = STATUS_ICON[item.status];
  const title =
    (lang === 'en' ? item.command.title.en : item.command.title.uz) ||
    item.command.title.en ||
    item.command.title.uz;
  const reasons = item.reasons ?? [];
  const disabled = item.status === 'error';
  return (
    <>
      <tr className={clsx('border-t border-border align-top', disabled && 'opacity-80')}>
        <td className="px-3 py-2">
          <Checkbox
            label=""
            checked={checked && !disabled}
            disabled={disabled}
            onChange={onToggle}
            aria-label={`#${item.index + 1}`}
          />
        </td>
        <td className="px-2 py-2 font-mono text-xs text-text-muted">{item.index + 1}</td>
        <td className="px-2 py-2">
          <button
            type="button"
            onClick={() => setOpen((v) => !v)}
            aria-expanded={open}
            disabled={reasons.length === 0}
            className={clsx('inline-flex items-center gap-1.5 text-xs', STATUS_STYLE[item.status])}
          >
            <Icon size={14} aria-hidden="true" />
            {t(`import.status.${item.status}`)}
            {reasons.length > 0 && <span className="text-text-muted">({reasons.length})</span>}
          </button>
        </td>
        <td className="px-2 py-2 font-mono text-xs text-text-muted">
          {item.command.category || '—'}
        </td>
        <td className="max-w-48 truncate px-2 py-2 text-text" title={title}>
          {title || '—'}
        </td>
        <td
          className="max-w-72 truncate px-2 py-2 font-mono text-xs text-text"
          title={item.command.command}
        >
          {item.command.command || '—'}
        </td>
        <td className="px-2 py-2">
          {item.command.risk ? (
            <RiskBadge risk={item.command.risk} label={t(riskKey(item.command.risk))} />
          ) : (
            '—'
          )}
        </td>
      </tr>
      {open && reasons.length > 0 && (
        <tr className="bg-surface-2">
          <td />
          <td colSpan={6} className="px-2 py-2">
            <p className="tb-eyebrow mb-1">{t('import.reasons')}</p>
            <ul className="list-disc space-y-0.5 pl-4 text-xs text-text-muted">
              {reasons.map((r, i) => (
                <li key={i}>{r}</li>
              ))}
            </ul>
          </td>
        </tr>
      )}
    </>
  );
}
