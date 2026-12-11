// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { RefreshCw } from 'lucide-react';
import { apiGet, apiPost } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import type { ToolListItem } from '@/lib/types';
import { External, Field, Hint, Panel, PickTool, ToolLink, fieldRow } from './shared';
import { compareVersion, githubRepo, minimumFor, safeWebUrl } from './model';
import type { Inventory, Preferences, SavePreferences, ToolIndex } from './model';

function CompatibilityForm({
  slug,
  inventory,
  versions,
  save,
  saving,
}: {
  slug: string;
  inventory?: Inventory;
  versions: Preferences['versions'];
  save: SavePreferences;
  saving: boolean;
}) {
  const { t } = useI18n();
  const [localVersion, setLocalVersion] = useState(versions[slug] ?? '');
  const requirement = minimumFor(slug);
  const packageVersion = inventory?.tools[slug]?.version;
  const result =
    requirement && localVersion.trim()
      ? compareVersion(localVersion.trim(), requirement.version)
      : undefined;
  return (
    <div className="space-y-3">
      {requirement ? (
        <p className="text-sm text-text">
          <code className="rounded bg-surface-2 px-1.5 py-0.5">{requirement.feature}</code>
          {' · '}
          {t('toolbox.minimum')} <span className="font-mono">{requirement.version}</span>
          {' · '}
          <External href={requirement.source}>{t('toolbox.minimum_source')}</External>
        </p>
      ) : (
        <Hint>{t('toolbox.no_minimum')}</Hint>
      )}
      {packageVersion && (
        <p className="text-sm text-text-muted">
          {t('toolbox.package_version')} <code>{packageVersion}</code>
        </p>
      )}
      <form
        className={fieldRow}
        onSubmit={(event) => {
          event.preventDefault();
          const next = { ...versions };
          if (localVersion.trim()) Object.assign(next, { [slug]: localVersion.trim() });
          else delete next[slug];
          void save({ versions: next });
        }}
      >
        <Field label={t('toolbox.manual_version')}>
          <Input
            value={localVersion}
            maxLength={25}
            placeholder="1.38.1"
            onChange={(event) => setLocalVersion(event.target.value)}
          />
        </Field>
        <Button
          type="submit"
          variant="secondary"
          className="min-h-11"
          disabled={saving || localVersion.trim() === (versions[slug] ?? '')}
        >
          {t('toolbox.save')}
        </Button>
      </form>
      {requirement && localVersion.trim() && (
        <p
          aria-live="polite"
          className={`text-sm font-medium ${result === undefined ? 'text-text-muted' : result >= 0 ? 'text-secondary' : 'text-risk-noisy'}`}
        >
          {t(
            result === undefined
              ? 'toolbox.unknown_version'
              : result >= 0
                ? 'toolbox.compatible'
                : 'toolbox.below_minimum',
          )}
        </p>
      )}
    </div>
  );
}

export function VersionsPanel({
  tools,
  inventory,
  versions,
  save,
  saving,
}: {
  tools: readonly ToolListItem[];
  inventory?: Inventory;
  versions: Preferences['versions'];
  save: SavePreferences;
  saving: boolean;
}) {
  const { t } = useI18n();
  const firstDocumented = tools.find((tool) => Object.hasOwn(minimumFor, tool.slug))?.slug ?? '';
  const [selected, setSelected] = useState<string>();
  const slug = selected ?? firstDocumented;
  return (
    <Panel title={t('toolbox.versions')} text={t('toolbox.versions_hint')}>
      <PickTool tools={tools} value={slug} onChange={setSelected} />
      {slug && (
        <CompatibilityForm
          key={slug}
          slug={slug}
          inventory={inventory}
          versions={versions}
          save={save}
          saving={saving}
        />
      )}
    </Panel>
  );
}

type Release = {
  tag_name?: string;
  previous_tag?: string;
  published_at?: string;
  name?: string;
  archived: boolean;
  url: string;
  checked_at: string;
};

function WatchRow({
  tool,
  slug,
  onRemove,
  saving,
}: {
  tool?: ToolListItem;
  slug: string;
  onRemove: () => void;
  saving: boolean;
}) {
  const { t, lang } = useI18n();
  const client = useQueryClient();
  const path = `/toolbox/releases/${encodeURIComponent(slug)}`;
  const queryKey = ['toolbox', 'release', slug];
  const { data } = useQuery({
    queryKey,
    queryFn: () => apiGet<Release | null>(path),
    enabled: !!tool,
    staleTime: 30_000,
    retry: false,
  });
  const refresh = useMutation({
    mutationFn: () => apiPost<Release>(path),
    onSuccess: (result) => client.setQueryData(queryKey, result),
  });
  const url = safeWebUrl(data?.url);
  return (
    <li className="space-y-2 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        {tool ? <ToolLink slug={slug} name={tool.name} icon /> : <span>{slug}</span>}
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            variant="secondary"
            disabled={!tool || refresh.isPending}
            onClick={() => refresh.mutate()}
          >
            <RefreshCw
              size={14}
              aria-hidden="true"
              className={refresh.isPending ? 'motion-safe:animate-spin' : ''}
            />
            {t('toolbox.check_release')}
          </Button>
          <Button
            size="sm"
            variant="ghost"
            disabled={saving}
            aria-label={`${t('toolbox.remove')} ${tool?.name ?? slug}`}
            onClick={onRemove}
          >
            {t('toolbox.remove')}
          </Button>
        </div>
      </div>
      {refresh.isError && (
        <p role="alert" className="text-sm text-risk-attack">
          {t('toolbox.release_error')}
        </p>
      )}
      {data && (
        <p className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-text-muted">
          {data.previous_tag && <span className="font-mono">{data.previous_tag} →</span>}
          {url ? (
            <External href={url}>{data.tag_name ?? t('toolbox.no_release')}</External>
          ) : (
            (data.tag_name ?? t('toolbox.no_release'))
          )}
          {data.archived && (
            <span className="rounded-full bg-surface-2 px-2 py-1 text-xs text-text">
              {t('toolbox.archived')}
            </span>
          )}
          {data.published_at && (
            <time dateTime={data.published_at}>
              {new Date(data.published_at).toLocaleDateString(lang)}
            </time>
          )}
          <small>
            {t('toolbox.checked_at')} {new Date(data.checked_at).toLocaleString(lang)}
          </small>
        </p>
      )}
    </li>
  );
}

export function WatchesPanel({
  tools,
  index,
  watch,
  save,
  saving,
}: {
  tools: readonly ToolListItem[];
  index: ToolIndex;
  watch: string[];
  save: SavePreferences;
  saving: boolean;
}) {
  const { t } = useI18n();
  const [slug, setSlug] = useState('');
  const selectable = tools.filter(
    (tool) => !watch.includes(tool.slug) && (githubRepo(tool.repo) || githubRepo(tool.homepage)),
  );
  return (
    <Panel title={t('toolbox.watches')} text={t('toolbox.watches_hint')}>
      <form
        className={fieldRow}
        onSubmit={async (event) => {
          event.preventDefault();
          if (!slug || watch.includes(slug)) return;
          if (await save({ watch: [...watch, slug] })) setSlug('');
        }}
      >
        <PickTool tools={selectable} value={slug} onChange={setSlug} />
        <Button type="submit" className="min-h-11" disabled={!slug || saving}>
          {t('toolbox.watch')}
        </Button>
      </form>
      {!watch.length ? (
        <Hint>{t('toolbox.no_watch')}</Hint>
      ) : (
        <ul className="divide-y divide-border">
          {watch.map((item) => (
            <WatchRow
              key={item}
              slug={item}
              tool={index.get(item)}
              saving={saving}
              onRemove={() => void save({ watch: watch.filter((entry) => entry !== item) })}
            />
          ))}
        </ul>
      )}
    </Panel>
  );
}
