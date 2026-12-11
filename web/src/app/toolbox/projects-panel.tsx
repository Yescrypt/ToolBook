// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useMutation } from '@tanstack/react-query';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { apiPost } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import type { ToolListItem } from '@/lib/types';
import { External, Field, Hint, Panel, PickTool, ToolLink, fieldRow } from './shared';
import { requirementStatuses } from './model';
import type { Project, Requirement, SavePreferences } from './model';

export function ProjectsPanel({
  projects,
  tools,
  activeID,
  save,
  busy,
}: {
  projects: Project[];
  tools: readonly ToolListItem[];
  activeID: string;
  save: SavePreferences;
  busy: boolean;
}) {
  const { t } = useI18n();
  const [selected, setSelected] = useState(activeID);
  const [name, setName] = useState('');
  const project = projects.find((item) => item.id === selected) ?? projects[0];

  return (
    <div className="space-y-4">
      <Panel title={t('projects.title')}>
        <form
          className={fieldRow}
          onSubmit={async (event) => {
            event.preventDefault();
            if (!name.trim()) return;
            const id = crypto.randomUUID();
            if (
              await save({
                projects: [
                  ...projects,
                  {
                    id,
                    name: name.trim(),
                    slugs: [],
                    task: '',
                    os: '',
                    availability: '',
                    requirements: [],
                  },
                ],
              })
            ) {
              setName('');
              setSelected(id);
            }
          }}
        >
          <Field label={t('projects.name')}>
            <Input
              required
              maxLength={50}
              value={name}
              onChange={(event) => setName(event.target.value)}
            />
          </Field>
          <Button disabled={busy || !name.trim()}>{t('projects.create')}</Button>
        </form>
        {project && (
          <div className={fieldRow}>
            <Field label={t('projects.select')}>
              <Select value={project.id} onChange={(event) => setSelected(event.target.value)}>
                {projects.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name}
                  </option>
                ))}
              </Select>
            </Field>
            <Link
              className="inline-flex min-h-10 items-center text-sm font-medium text-primary hover:underline"
              href={`/toolbox/?project=${project.id}`}
            >
              {t('projects.open_filters')}
            </Link>
            <Button
              variant="ghost"
              disabled={busy}
              onClick={() => {
                if (window.confirm(t('projects.delete_confirm')))
                  void save({ projects: projects.filter((item) => item.id !== project.id) });
              }}
            >
              {t('projects.delete')}
            </Button>
          </div>
        )}
      </Panel>
      {project && (
        <ProjectDetails
          key={project.id}
          project={project}
          tools={tools}
          busy={busy}
          update={(next) =>
            save({
              projects: projects.map((item) =>
                item.id === project.id ? { ...item, ...next } : item,
              ),
            })
          }
        />
      )}
    </div>
  );
}

function ProjectDetails({
  project,
  tools,
  busy,
  update,
}: {
  project: Project;
  tools: readonly ToolListItem[];
  busy: boolean;
  update: (patch: Partial<Project>) => Promise<boolean>;
}) {
  const { t } = useI18n();
  const [slug, setSlug] = useState('');
  const names = new Map(tools.map((tool) => [tool.slug, tool.name]));
  return (
    <div className="grid gap-4 xl:grid-cols-[minmax(0,0.8fr)_minmax(0,1.4fr)]">
      <Panel title={t('projects.assigned')}>
        <div className={fieldRow}>
          <PickTool
            tools={tools.filter((tool) => !project.slugs.includes(tool.slug))}
            value={slug}
            onChange={setSlug}
          />
          <Button
            disabled={!slug || busy}
            onClick={async () => {
              if (await update({ slugs: [...project.slugs, slug] })) setSlug('');
            }}
          >
            {t('projects.add_tool')}
          </Button>
        </div>
        {project.slugs.length ? (
          <ul className="divide-y divide-border">
            {project.slugs.map((item) => (
              <li key={item} className="flex flex-wrap items-center justify-between gap-2 py-2">
                {names.has(item) ? (
                  <ToolLink slug={item} name={names.get(item)} icon />
                ) : (
                  <span className="text-sm">{item}</span>
                )}
                <Button
                  size="sm"
                  variant="ghost"
                  disabled={busy}
                  onClick={() =>
                    void update({ slugs: project.slugs.filter((value) => value !== item) })
                  }
                >
                  {t('projects.remove')}
                </Button>
              </li>
            ))}
          </ul>
        ) : (
          <Hint>{t('projects.no_tools')}</Hint>
        )}
      </Panel>
      <ASVSChecklist
        requirements={project.requirements}
        busy={busy}
        update={(requirements) => update({ requirements })}
      />
    </div>
  );
}

function ASVSChecklist({
  requirements,
  busy,
  update,
}: {
  requirements: Requirement[];
  busy: boolean;
  update: (items: Requirement[]) => Promise<boolean>;
}) {
  const { t } = useI18n();
  const [picked, setPicked] = useState<string[]>([]);
  const [query, setQuery] = useState('');
  const [limit, setLimit] = useState(12);
  const [listLimit, setListLimit] = useState(12);
  const preview = useMutation({
    mutationFn: async (file: File) => {
      if (file.size > 250_000) throw new Error('CSV limit');
      return apiPost<Requirement[]>('/toolbox/asvs/preview', { csv: await file.text() });
    },
  });
  const existing = new Set(requirements.map((item) => item.id));
  const term = query.trim().toLowerCase();
  const candidates = (preview.data ?? []).filter(
    (item) =>
      !existing.has(item.id) && `${item.id} ${item.description}`.toLowerCase().includes(term),
  );
  const done = requirements.filter((item) => item.status !== 'pending').length;

  return (
    <Panel
      title={t('projects.asvs')}
      action={
        <External href="https://asvs.owasp.org/downloads/">{t('projects.asvs_source')}</External>
      }
    >
      <label className="block space-y-2 rounded-lg border border-dashed border-border p-3 text-sm">
        <span className="block">{t('projects.upload_asvs')}</span>
        <input
          type="file"
          accept=".csv,text/csv"
          className="max-w-full text-xs file:mr-3 file:rounded file:border file:border-border file:bg-surface-2 file:px-2 file:py-1 file:text-text"
          disabled={preview.isPending}
          onChange={(event) => {
            const file = event.target.files?.[0];
            event.target.value = '';
            if (!file) return;
            setPicked([]);
            setLimit(12);
            setQuery('');
            preview.mutate(file);
          }}
        />
      </label>
      {preview.isPending && <Hint>{t('toolbox.loading')}</Hint>}
      {preview.isError && (
        <p role="alert" className="text-sm text-risk-attack">
          {t('projects.asvs_error')}
        </p>
      )}
      {preview.data && (
        <div className="space-y-3 rounded-lg border border-border p-3">
          <Input
            aria-label={t('projects.search_asvs')}
            placeholder={t('projects.search_asvs')}
            value={query}
            onChange={(event) => {
              setQuery(event.target.value);
              setLimit(12);
            }}
          />
          <ul aria-label={t('projects.preview')} className="max-h-80 space-y-2 overflow-auto">
            {candidates.slice(0, limit).map((item) => (
              <li key={item.id}>
                <label className="flex items-start gap-2 text-sm">
                  <input
                    type="checkbox"
                    checked={picked.includes(item.id)}
                    className="mt-1 accent-primary"
                    onChange={(event) =>
                      setPicked((current) =>
                        event.target.checked
                          ? [...current, item.id]
                          : current.filter((id) => id !== item.id),
                      )
                    }
                  />
                  <span>
                    <strong className="mr-2 font-mono text-primary">{item.id}</strong>
                    {item.description}
                  </span>
                </label>
              </li>
            ))}
          </ul>
          {!candidates.length && <Hint>{t('projects.no_requirements_match')}</Hint>}
          <div className="flex flex-wrap gap-2">
            {candidates.length > limit && (
              <Button size="sm" variant="secondary" onClick={() => setLimit(limit + 12)}>
                {t('toolbox.more')}
              </Button>
            )}
            <Button
              size="sm"
              disabled={busy || !picked.length}
              onClick={async () => {
                const next = (preview.data ?? []).filter(
                  (item) => !existing.has(item.id) && picked.includes(item.id),
                );
                if (await update([...requirements, ...next])) {
                  setPicked([]);
                  if (preview.data?.every((item) => existing.has(item.id) || picked.includes(item.id))) {
                    preview.reset();
                  }
                }
              }}
            >
              {t('projects.add_requirements')} ({picked.length})
            </Button>
          </div>
        </div>
      )}
      <p className="text-sm text-text-muted">
        {t('projects.completed')} {done}/{requirements.length}
      </p>
      <ul className="space-y-2">
        {requirements.slice(0, listLimit).map((item) => (
          <li key={item.id}>
            <RequirementRow
              item={item}
              busy={busy}
              save={(next) => update(requirements.map((row) => (row.id === next.id ? next : row)))}
              remove={() => void update(requirements.filter((row) => row.id !== item.id))}
            />
          </li>
        ))}
      </ul>
      {requirements.length > listLimit && (
        <Button size="sm" variant="secondary" onClick={() => setListLimit(listLimit + 12)}>
          {t('toolbox.more')}
        </Button>
      )}
    </Panel>
  );
}

function RequirementRow({
  item,
  busy,
  save,
  remove,
}: {
  item: Requirement;
  busy: boolean;
  save: (next: Requirement) => Promise<boolean>;
  remove: () => void;
}) {
  const { t } = useI18n();
  const [draft, setDraft] = useState(item);
  return (
    <details className="rounded-lg border border-border px-3 py-2">
      <summary className="cursor-pointer text-sm">
        <strong className="font-mono text-primary">v5.0.0-{item.id.slice(1)}</strong>
        <span className="ml-2 text-text-muted">{t(`projects.state_${item.status}`)}</span>
      </summary>
      <p className="my-3 text-sm text-text">{item.description}</p>
      <div className="space-y-3">
        <div className={fieldRow}>
          <Field label={t('projects.status')}>
            <Select
              value={draft.status}
              onChange={(event) =>
                setDraft({ ...draft, status: event.target.value as Requirement['status'] })
              }
            >
              {requirementStatuses.map((status) => (
                <option key={status} value={status}>
                  {t(`projects.state_${status}`)}
                </option>
              ))}
            </Select>
          </Field>
          <Field label={t('projects.evidence')}>
            <Input
              value={draft.evidence}
              maxLength={500}
              onChange={(event) => setDraft({ ...draft, evidence: event.target.value })}
            />
          </Field>
        </div>
        <div className="flex justify-between gap-2">
          <Button
            size="sm"
            disabled={busy || (item.status === draft.status && item.evidence === draft.evidence)}
            onClick={() => void save(draft)}
          >
            {t('books.save')}
          </Button>
          <Button size="sm" variant="ghost" disabled={busy} onClick={remove}>
            {t('projects.remove')}
          </Button>
        </div>
      </div>
    </details>
  );
}
