// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useMemo, useRef } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  BellRing,
  BookOpen,
  Compass,
  FolderOpen,
  GitPullRequest,
  History,
  Laptop,
  ListFilter,
  ScanLine,
  ShieldCheck,
} from 'lucide-react';
import clsx from 'clsx';
import { ApiError, apiGet, apiPost, apiPut } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { useToolDirectory } from '@/hooks/useTools';
import { Button } from '@/components/ui/Button';
import { PageHeader } from '@/components/ui/PageHeader';
import { Select } from '@/components/ui/Select';
import { Skeleton } from '@/components/ui/Skeleton';
import { useToast } from '@/components/ui/Toast';
import {
  ChangesPanel,
  ChoosePanel,
  NewsPanel,
  SearchPanel,
  SourcesPanel,
} from './catalogue-panels';
import { CollectionsPanel, DevicesPanel, InventoryPanel } from './inventory-panels';
import { VersionsPanel, WatchesPanel } from './versions-panels';
import { Hint } from './shared';
import { ProjectsPanel } from './projects-panel';
import { emptyPreferences } from './model';
import type { AppPreferences, Inventory, Preferences } from './model';

const navigation = [
  { id: 'choose', icon: Compass },
  { id: 'inventory', icon: ScanLine },
  { id: 'collections', icon: FolderOpen },
  { id: 'projects', icon: FolderOpen },
  { id: 'devices', icon: Laptop },
  { id: 'versions', icon: ShieldCheck },
  { id: 'watches', icon: BellRing },
  { id: 'news', icon: History },
  { id: 'searches', icon: ListFilter },
  { id: 'changes', icon: GitPullRequest },
  { id: 'sources', icon: BookOpen },
] as const;

function viewHref(id: string) {
  return id === 'choose' ? '/toolbox/' : `/toolbox/?view=${id}`;
}

const preferencesKey = ['toolbox', 'preferences'];
const scanKey = ['toolbox', 'current-scan'];

export function ToolboxPage() {
  const { t, lang } = useI18n();
  const toast = useToast();
  const client = useQueryClient();
  const router = useRouter();
  const params = useSearchParams();
  const requested = params.get('view');
  const projectID = params.get('project') ?? '';
  const view = navigation.find(({ id }) => id === requested)?.id ?? 'choose';
  const directory = useToolDirectory();
  const preferences = useQuery({
    queryKey: preferencesKey,
    queryFn: () => apiGet<AppPreferences>('/toolbox/preferences'),
  });
  const currentScan = useQuery({
    queryKey: scanKey,
    queryFn: () => apiGet<Inventory | null>('/toolbox/scan'),
    staleTime: 30_000,
  });
  const inventory = currentScan.data ?? undefined;
  const scan = useMutation({
    mutationFn: () => apiPost<Inventory>('/toolbox/scan'),
    onSuccess: (data) => client.setQueryData(scanKey, data),
  });
  const mutation = useMutation({
    mutationFn: (state: AppPreferences) => apiPut<AppPreferences>('/toolbox/preferences', state),
    onSuccess: (data) => client.setQueryData(preferencesKey, data),
  });
  const savingLock = useRef(false);
  const tools = useMemo(
    () => [...(directory.data ?? [])].sort((a, b) => a.name.localeCompare(b.name, lang)),
    [directory.data, lang],
  );
  const index = useMemo(() => new Map(tools.map((tool) => [tool.slug, tool])), [tools]);
  const data: Preferences = {
    projects: preferences.data?.data.projects ?? emptyPreferences.projects,
    collections: preferences.data?.data.collections ?? emptyPreferences.collections,
    searches: preferences.data?.data.searches ?? emptyPreferences.searches,
    watch: preferences.data?.data.watch ?? emptyPreferences.watch,
    versions: preferences.data?.data.versions ?? emptyPreferences.versions,
    devices: preferences.data?.data.devices ?? emptyPreferences.devices,
  };

  async function save(next: Partial<Preferences>) {
    if (savingLock.current || !preferences.data) return false;
    savingLock.current = true;
    try {
      await mutation.mutateAsync({
        revision: preferences.data.revision,
        data: { ...data, ...next },
      });
      return true;
    } catch (error) {
      const conflict = error instanceof ApiError && error.status === 409;
      if (conflict) await client.invalidateQueries({ queryKey: preferencesKey });
      toast.error(t(conflict ? 'toolbox.conflict' : 'toolbox.save_error'));
      return false;
    } finally {
      savingLock.current = false;
    }
  }

  const usesPreferences = [
    'choose',
    'projects',
    'collections',
    'devices',
    'versions',
    'watches',
    'searches',
  ].some((item) => item === view);
  const loading = directory.isPending || (usesPreferences && preferences.isPending);
  const error = directory.isError || (usesPreferences && preferences.isError);
  const saving = mutation.isPending;

  return (
    <div className="mx-auto max-w-6xl space-y-5 pb-10">
      <div className="rounded-2xl border border-border bg-linear-to-br from-primary/10 via-surface to-surface p-5 sm:p-7">
        <PageHeader title={t('toolbox.title')} description={t('toolbox.description')} />
      </div>
      <nav
        aria-label={t('toolbox.title')}
        className="rounded-xl border border-border bg-surface p-2"
      >
        <Select
          aria-label={t('toolbox.title')}
          className="sm:hidden"
          value={view}
          onChange={(event) => router.push(viewHref(event.target.value), { scroll: false })}
        >
          {navigation.map(({ id }) => (
            <option value={id} key={id}>
              {t(`toolbox.${id}`)}
            </option>
          ))}
        </Select>
        <div className="hidden flex-wrap gap-1.5 sm:flex">
          {navigation.map(({ id, icon: Icon }) => (
            <Link
              key={id}
              href={viewHref(id)}
              scroll={false}
              aria-current={id === view ? 'page' : undefined}
              className={clsx(
                'inline-flex min-h-10 items-center gap-2 rounded-lg px-3 text-sm font-medium transition-colors',
                id === view
                  ? 'bg-primary/15 text-primary ring-1 ring-inset ring-primary/35'
                  : 'text-text-muted hover:bg-surface-2 hover:text-text',
              )}
            >
              <Icon size={16} aria-hidden="true" />
              {t(`toolbox.${id}`)}
            </Link>
          ))}
        </div>
      </nav>
      {error ? (
        <div className="space-y-3">
          <Hint>{t('toolbox.load_error')}</Hint>
          <Button
            variant="secondary"
            onClick={() => {
              void directory.refetch();
              if (usesPreferences) void preferences.refetch();
            }}
          >
            {t('toolbox.retry')}
          </Button>
        </div>
      ) : loading ? (
        <Skeleton className="h-56 w-full" />
      ) : (
        <>
          {view === 'choose' && (
            <ChoosePanel
              key={projectID}
              tools={index}
              inventory={inventory}
              projects={data.projects}
              projectID={projectID}
              onProject={(id) =>
                router.push(id ? `/toolbox/?project=${id}` : '/toolbox/', { scroll: false })
              }
              saving={saving}
              save={save}
            />
          )}
          {view === 'projects' && (
            <ProjectsPanel
              projects={data.projects}
              tools={tools}
              activeID={projectID}
              busy={saving}
              save={save}
            />
          )}
          {view === 'inventory' && (
            <InventoryPanel
              tools={tools}
              inventory={inventory}
              scan={() => scan.mutate()}
              scanning={scan.isPending}
              failed={scan.isError || currentScan.isError}
              loading={currentScan.isPending}
            />
          )}
          {view === 'collections' && (
            <CollectionsPanel
              tools={tools}
              index={index}
              inventory={inventory}
              collections={data.collections}
              save={save}
              saving={saving}
            />
          )}
          {view === 'devices' && (
            <DevicesPanel
              devices={data.devices}
              inventory={inventory}
              index={index}
              save={save}
              saving={saving}
            />
          )}
          {view === 'versions' && (
            <VersionsPanel
              tools={tools}
              inventory={inventory}
              versions={data.versions}
              save={save}
              saving={saving}
            />
          )}
          {view === 'watches' && (
            <WatchesPanel
              tools={tools}
              index={index}
              watch={data.watch}
              save={save}
              saving={saving}
            />
          )}
          {view === 'news' && <NewsPanel tools={index} />}
          {view === 'searches' && (
            <SearchPanel tools={tools} searches={data.searches} save={save} saving={saving} />
          )}
          {view === 'changes' && <ChangesPanel tools={index} />}
          {view === 'sources' && <SourcesPanel tools={tools} index={index} />}
        </>
      )}
    </div>
  );
}
