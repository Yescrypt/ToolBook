// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useQuery } from '@tanstack/react-query';
import { apiGet } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { qualityChecks } from '@/lib/catalogueQuality';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { useSections } from '@/hooks/useTools';
import type { ToolListItem } from '@/lib/types';
import {
  External,
  Field,
  Hint,
  Panel,
  PickTool,
  Platforms,
  StatusLabel,
  ToolLink,
  fieldRow,
  tableClass,
  tableHeader,
} from './shared';
import { githubRepo, minimumFor, safeWebUrl, tasks } from './model';
import type { Inventory, Preferences, Project, SavePreferences, ToolIndex } from './model';

export function ChoosePanel({
  tools,
  inventory,
  projects,
  projectID,
  onProject,
  save,
  saving,
}: {
  tools: ToolIndex;
  inventory?: Inventory;
  projects: Project[];
  projectID: string;
  onProject: (id: string) => void;
  save: SavePreferences;
  saving: boolean;
}) {
  const { t, lang } = useI18n();
  const project = projects.find((item) => item.id === projectID);
  const [task, setTask] = useState<Project['task']>(project?.task ?? 'dependencies');
  const [os, setOS] = useState(project?.os ?? '');
  const [availability, setAvailability] = useState(project?.availability ?? '');
  const slugs = task ? tasks[task] : (project?.slugs ?? []);
  const known = new Set<string>(Object.values(tasks).flat());
  const matches = slugs.flatMap((slug) => {
    const tool = tools.get(slug);
    if (
      !tool ||
      (project && !project.slugs.includes(slug)) ||
      (os && !tool.os.some((platform) => platform === os))
    )
      return [];
    const status = inventory?.tools[slug]?.status;
    const installed = status === 'found' || status === 'package';
    if (
      (availability === 'installed' && !installed) ||
      (availability === 'missing' && status !== 'missing') ||
      (availability === 'unknown' && status !== undefined && status !== 'unavailable')
    )
      return [];
    return [tool];
  });
  const purpose = (tool: ToolListItem) =>
    known.has(tool.slug)
      ? t(`toolbox.use_${tool.slug}`)
      : tool.description[lang] || tool.description.en || '—';
  const output = (tool: ToolListItem) =>
    known.has(tool.slug) ? t(`toolbox.output_${tool.slug}`) : '—';
  return (
    <Panel title={t('toolbox.choose')} text={t('toolbox.choose_hint')}>
      <div className={fieldRow}>
        <Field label={t('toolbox.task')}>
          <Select value={task} onChange={(event) => setTask(event.target.value as Project['task'])}>
            {project && <option value="">{t('projects.all_tasks')}</option>}
            {Object.keys(tasks).map((key) => (
              <option key={key} value={key}>
                {t(`toolbox.task_${key}`)}
              </option>
            ))}
          </Select>
        </Field>
        <Field label={t('toolbox.platform')}>
          <Select value={os} onChange={(event) => setOS(event.target.value)}>
            <option value="">{t('toolbox.all_platforms')}</option>
            <option value="linux">Linux</option>
            <option value="macos">macOS</option>
            <option value="windows">Windows</option>
          </Select>
        </Field>
        <Field label={t('projects.availability')}>
          <Select value={availability} onChange={(event) => setAvailability(event.target.value)}>
            <option value="">{t('projects.all_availability')}</option>
            <option value="installed">{t('projects.installed')}</option>
            <option value="missing">{t('toolbox.status_missing')}</option>
            <option value="unknown">{t('toolbox.status_unknown')}</option>
          </Select>
        </Field>
        {projects.length > 0 && (
          <Field label={t('projects.select')}>
            <Select value={project?.id ?? ''} onChange={(event) => onProject(event.target.value)}>
              <option value="">{t('projects.all_projects')}</option>
              {projects.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </Select>
          </Field>
        )}
      </div>
      {project && (
        <Button
          size="sm"
          variant="secondary"
          disabled={
            saving ||
            (project.task === task && project.os === os && project.availability === availability)
          }
          onClick={() =>
            void save({
              projects: projects.map((item) =>
                item.id === project.id ? { ...item, task, os, availability } : item,
              ),
            })
          }
        >
          {t('projects.save_filters')}
        </Button>
      )}
      {!matches.length ? (
        <Hint>{t('toolbox.no_matches')}</Hint>
      ) : (
        <>
          <ul className="space-y-2 sm:hidden">
            {matches.map((tool) => (
              <li key={tool.slug} className="space-y-2 rounded-lg border border-border p-3 text-sm">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <ToolLink slug={tool.slug} name={tool.name} icon />
                  <StatusLabel detection={inventory?.tools[tool.slug]} />
                </div>
                <p className="text-text">{purpose(tool)}</p>
                <dl className="grid grid-cols-[auto_1fr] gap-x-2 gap-y-1 text-xs">
                  <dt className="text-text-muted">{t('toolbox.output')}</dt>
                  <dd>{output(tool)}</dd>
                  <dt className="text-text-muted">{t('toolbox.platform')}</dt>
                  <dd>
                    <Platforms os={tool.os} />
                  </dd>
                </dl>
              </li>
            ))}
          </ul>
          <div className="hidden overflow-x-auto sm:block">
            <table className={tableClass}>
              <thead className={tableHeader}>
                <tr>
                  <th>{t('toolbox.tool')}</th>
                  <th>{t('toolbox.role')}</th>
                  <th>{t('toolbox.output')}</th>
                  <th>{t('toolbox.platform')}</th>
                  <th>{t('toolbox.inventory')}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {matches.map((tool) => (
                  <tr key={tool.slug}>
                    <td>
                      <ToolLink slug={tool.slug} name={tool.name} icon />
                    </td>
                    <td>{purpose(tool)}</td>
                    <td>{output(tool)}</td>
                    <td>
                      <Platforms os={tool.os} />
                    </td>
                    <td>
                      <StatusLabel detection={inventory?.tools[tool.slug]} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
      {!inventory && (
        <Link
          href="/toolbox/?view=inventory"
          className="text-sm font-medium text-primary hover:underline"
        >
          {t('toolbox.scan')}
        </Link>
      )}
    </Panel>
  );
}

export function SearchPanel({
  searches,
  save,
  saving,
  tools,
}: {
  searches: Preferences['searches'];
  save: SavePreferences;
  saving: boolean;
  tools: readonly ToolListItem[];
}) {
  const { t, lang } = useI18n();
  const { data: sections } = useSections();
  const [name, setName] = useState('');
  const [query, setQuery] = useState('');
  const [section, setSection] = useState('');
  const [active, setActive] = useState('');
  const [limit, setLimit] = useState(25);
  const selected = searches.find((search) => search.id === active);
  const result = selected
    ? tools.filter((tool) => {
        const term = selected.query.toLowerCase();
        return (
          (!selected.section ||
            tool.section === selected.section ||
            tool.extra_sections?.includes(selected.section)) &&
          (!term ||
            [tool.name, tool.slug, tool.description.uz, tool.description.en].some((text) =>
              text?.toLowerCase().includes(term),
            ))
        );
      })
    : [];
  return (
    <Panel title={t('toolbox.searches')} text={t('toolbox.searches_hint')}>
      <form
        className={fieldRow}
        onSubmit={async (event) => {
          event.preventDefault();
          if (!name.trim() || (!query.trim() && !section)) return;
          const item = { id: crypto.randomUUID(), name: name.trim(), query: query.trim(), section };
          if (await save({ searches: [...searches, item] })) {
            setName('');
            setActive(item.id);
            setLimit(25);
          }
        }}
      >
        <Field label={t('toolbox.name')}>
          <Input
            required
            maxLength={50}
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
        </Field>
        <Field label={t('toolbox.query')}>
          <Input maxLength={100} value={query} onChange={(event) => setQuery(event.target.value)} />
        </Field>
        <Field label={t('toolbox.section')}>
          <Select value={section} onChange={(event) => setSection(event.target.value)}>
            <option value="">{t('toolbox.all_sections')}</option>
            {(sections ?? []).map((item) => (
              <option key={item.slug} value={item.slug}>
                {item[lang] ?? item.slug}
              </option>
            ))}
          </Select>
        </Field>
        <Button
          type="submit"
          className="min-h-11"
          disabled={saving || !name.trim() || (!query.trim() && !section)}
        >
          {t('toolbox.save')}
        </Button>
      </form>
      {searches.length === 0 ? (
        <Hint>{t('toolbox.no_searches')}</Hint>
      ) : (
        <ul className="divide-y divide-border">
          {searches.map((search) => (
            <li key={search.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
              <Button
                size="sm"
                variant={selected?.id === search.id ? 'secondary' : 'ghost'}
                aria-pressed={selected?.id === search.id}
                onClick={() => {
                  setActive(search.id);
                  setLimit(25);
                }}
              >
                {search.name}
              </Button>
              <span className="text-sm text-text-muted">
                {[
                  search.query,
                  sections?.find((item) => item.slug === search.section)?.[lang] ?? search.section,
                ]
                  .filter(Boolean)
                  .join(' · ')}
              </span>
              <Button
                size="sm"
                variant="ghost"
                disabled={saving}
                aria-label={`${t('toolbox.remove')} ${search.name}`}
                onClick={() =>
                  void save({ searches: searches.filter((item) => item.id !== search.id) })
                }
              >
                {t('toolbox.remove')}
              </Button>
            </li>
          ))}
        </ul>
      )}
      {selected && (
        <div className="space-y-3 border-t border-border pt-4">
          <h3 className="font-semibold text-text">
            {selected.name}{' '}
            <span className="ml-2 text-sm font-normal text-text-muted">({result.length})</span>
          </h3>
          <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
            {result.slice(0, limit).map((tool) => (
              <li key={tool.slug}>
                <ToolLink slug={tool.slug} name={tool.name} icon />
                <Link
                  className="ml-2 text-xs text-primary hover:underline"
                  href={`/edit/?tool=${encodeURIComponent(tool.slug)}`}
                >
                  {t('review.edit_tool')}
                </Link>
              </li>
            ))}
          </ul>
          {!result.length && <Hint>{t('toolbox.no_matches')}</Hint>}
          {result.length > limit && (
            <Button size="sm" variant="secondary" onClick={() => setLimit(limit + 25)}>
              {t('toolbox.more')}
            </Button>
          )}
        </div>
      )}
    </Panel>
  );
}

type NewsEntry = {
  slug: string;
  name: string;
  kind: 'added' | 'edited' | 'removed';
  commands_added: number;
  commands_edited: number;
  commands_removed: number;
  install_changed: boolean;
};
type News = { previous: string; version: string; tools: NewsEntry[] };

export function NewsPanel({ tools }: { tools: ToolIndex }) {
  const { t } = useI18n();
  const { data, isPending, isError } = useQuery({
    queryKey: ['toolbox', 'news'],
    queryFn: () => apiGet<News | null>('/toolbox/news'),
  });
  return (
    <Panel title={t('toolbox.news')} text={t('toolbox.news_hint')}>
      {isPending && <Hint>{t('toolbox.loading')}</Hint>}
      {isError && <Hint>{t('toolbox.load_error')}</Hint>}
      {data && (
        <p className="font-mono text-sm text-primary">
          {data.previous} → {data.version}
        </p>
      )}
      {!isPending && !isError && !data?.tools.length && <Hint>{t('toolbox.no_news')}</Hint>}
      {!!data?.tools.length && (
        <div className="overflow-x-auto">
          <table className={tableClass}>
            <thead className={tableHeader}>
              <tr>
                <th>{t('toolbox.tool')}</th>
                <th>{t('toolbox.change')}</th>
                <th>{t('toolbox.commands_added')}</th>
                <th>{t('toolbox.commands_edited')}</th>
                <th>{t('toolbox.commands_removed')}</th>
                <th>{t('toolbox.installation')}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {data.tools.map((item) => (
                <tr key={item.slug}>
                  <td>
                    {tools.has(item.slug) ? (
                      <ToolLink slug={item.slug} name={item.name} />
                    ) : (
                      item.name
                    )}
                  </td>
                  <td>{t(`toolbox.change_${item.kind}`)}</td>
                  <td>{item.commands_added}</td>
                  <td>{item.commands_edited}</td>
                  <td>{item.commands_removed}</td>
                  <td>{item.install_changed ? t('toolbox.change_edited') : '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Panel>
  );
}

type Changes = {
  edits: { slug: string; source: string; commands: number; uploaded_icon: boolean }[];
  files: string[] | null;
  remove: string[] | null;
};

export function ChangesPanel({ tools }: { tools: ToolIndex }) {
  const { t } = useI18n();
  const { data, isPending, isError } = useQuery({
    queryKey: ['toolbox', 'changes'],
    queryFn: () => apiGet<Changes>('/toolbox/changes'),
    staleTime: 0,
  });
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Panel title={t('toolbox.changes')} text={t('toolbox.changes_hint')}>
        {isPending && <Hint>{t('toolbox.loading')}</Hint>}
        {isError && <Hint>{t('toolbox.load_error')}</Hint>}
        {data && !data.edits.length && <Hint>{t('toolbox.no_changes')}</Hint>}
        {!!data?.edits.length && (
          <ul className="divide-y divide-border">
            {data.edits.map((edit) => {
              const tool = tools.get(edit.slug);
              const missing = tool
                ? (Object.keys(qualityChecks) as (keyof typeof qualityChecks)[])
                    .filter((key) => qualityChecks[key](tool))
                    .map((key) => t(`toolbox.quality_${key}`))
                : [];
              return (
                <li key={edit.slug} className="space-y-1 py-3 text-sm">
                  <div className="flex flex-wrap justify-between gap-x-3 gap-y-1">
                    <ToolLink slug={edit.slug} name={tool?.name} />
                    <span className="text-text-muted">
                      {[
                        edit.source === 'local' && t('toolbox.local_tool'),
                        edit.source === 'override' && t('toolbox.edited_tool'),
                        edit.commands > 0 && `${edit.commands} ${t('toolbox.commands')}`,
                        edit.uploaded_icon && t('toolbox.uploaded_icon'),
                      ]
                        .filter(Boolean)
                        .join(' · ')}
                    </span>
                  </div>
                  {tool && (
                    <p className="text-xs text-text-muted">
                      {t('toolbox.platform')} · <Platforms os={tool.os} />
                    </p>
                  )}
                  {missing.length > 0 && (
                    <p className="text-xs text-risk-noisy">
                      {t('toolbox.quality_check')} · {missing.join(', ')}
                    </p>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </Panel>
      <Panel title={t('toolbox.pr_preview')} text={t('toolbox.pr_hint')}>
        {data && !data.files?.length && !data.remove?.length && (
          <Hint>{t('toolbox.no_files')}</Hint>
        )}
        <ul className="space-y-1 font-mono text-xs break-all">
          {data?.files?.map((file) => (
            <li key={file} className="text-secondary">
              + {file}
            </li>
          ))}
          {data?.remove?.map((file) => (
            <li key={file} className="text-text-muted">
              − {file}
            </li>
          ))}
        </ul>
        <Link
          href="/settings/?tab=github"
          className="text-sm font-medium text-primary hover:underline"
        >
          {t('toolbox.github_settings')}
        </Link>
      </Panel>
    </div>
  );
}

export function SourcesPanel({
  tools,
  index,
}: {
  tools: readonly ToolListItem[];
  index: ToolIndex;
}) {
  const { t } = useI18n();
  const [slug, setSlug] = useState('');
  const tool = index.get(slug);
  const minimum = minimumFor(slug);
  const home = safeWebUrl(tool?.homepage);
  const source = safeWebUrl(tool?.repo);
  const github = githubRepo(tool?.repo) ?? githubRepo(tool?.homepage);
  return (
    <div className="grid gap-4 xl:grid-cols-2">
      <Panel title={t('toolbox.sources')} text={t('toolbox.sources_hint')}>
        <PickTool tools={tools} value={slug} onChange={setSlug} />
        {tool && (
          <div className="space-y-4 rounded-lg border border-border p-4">
            <ToolLink slug={tool.slug} name={tool.name} icon />
            <ul className="space-y-2">
              {home && (
                <li>
                  <External href={home}>{t('toolbox.homepage')}</External>
                </li>
              )}
              {source && source !== home && (
                <li>
                  <External href={source}>{t('toolbox.repository')}</External>
                </li>
              )}
              {github && (
                <li>
                  <External href={`${github}/releases`}>{t('toolbox.upstream_releases')}</External>
                </li>
              )}
              {minimum && (
                <li>
                  <External href={minimum.source}>
                    {t('toolbox.minimum_source')} · {minimum.feature}
                  </External>
                </li>
              )}
            </ul>
            {!home && !source && <Hint>{t('toolbox.no_sources')}</Hint>}
          </div>
        )}
      </Panel>
      <CatalogueQuality tools={tools} />
    </div>
  );
}

function CatalogueQuality({ tools }: { tools: readonly ToolListItem[] }) {
  const { t } = useI18n();
  const [check, setCheck] = useState<keyof typeof qualityChecks>('install');
  const [limit, setLimit] = useState(12);
  const results = tools.filter(qualityChecks[check]);
  return (
    <Panel title={t('toolbox.quality')} text={t('toolbox.quality_hint')}>
      <Field label={t('toolbox.quality_check')}>
        <Select
          value={check}
          onChange={(event) => {
            setCheck(event.target.value as keyof typeof qualityChecks);
            setLimit(12);
          }}
        >
          {(Object.keys(qualityChecks) as (keyof typeof qualityChecks)[]).map((key) => (
            <option key={key} value={key}>
              {t(`toolbox.quality_${key}`)} ({tools.filter(qualityChecks[key]).length})
            </option>
          ))}
        </Select>
      </Field>
      {results.length ? (
        <ul className="grid gap-2 sm:grid-cols-2">
          {results.slice(0, limit).map((tool) => (
            <li key={tool.slug}>
              <ToolLink slug={tool.slug} name={tool.name} icon />
            </li>
          ))}
        </ul>
      ) : (
        <Hint>{t('toolbox.no_matches')}</Hint>
      )}
      {results.length > limit && (
        <Button size="sm" variant="secondary" onClick={() => setLimit(limit + 12)}>
          {t('toolbox.more')}
        </Button>
      )}
    </Panel>
  );
}
