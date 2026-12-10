// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Search as SearchIcon, SquareTerminal } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { langText } from '@/lib/labels';
import { groupByTopic } from '@/lib/linuxTopics';
import { toolListQueryOptions } from '@/hooks/useTools';
import { ToolCard } from '@/components/ToolCard';
import { PageHeader } from '@/components/ui/PageHeader';
import { Input } from '@/components/ui/Input';
import { Skeleton } from '@/components/ui/Skeleton';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';

export function LinuxPageClient() {
  const { t, lang } = useI18n();
  const [q, setQ] = useState('');
  const queryClient = useQueryClient();
  const { data, isLoading, isError, refetch } = useQuery({
    queryKey: ['tools', 'linux-topics'],
    queryFn: async ({ signal }) => {
      const load = (page: number) =>
        queryClient.fetchQuery({
          ...toolListQueryOptions('linux', '', page),
          staleTime: 0,
        });
      const first = await load(1);
      const tools = [...first.items];
      for (let page = 2; page <= first.pages; page++) {
        signal.throwIfAborted();
        tools.push(...(await load(page)).items);
      }
      return tools;
    },
    staleTime: 30_000,
  });
  const tools = useMemo(() => data ?? [], [data]);
  const examples = tools.reduce((n, tool) => n + tool.command_count, 0);

  const groups = useMemo(() => {
    const needle = q.trim().toLowerCase();
    const hit = needle
      ? tools.filter(
          (tool) =>
            tool.name.toLowerCase().includes(needle) ||
            langText(tool.description, lang).toLowerCase().includes(needle),
        )
      : tools;
    return groupByTopic(hit);
  }, [tools, q, lang]);

  return (
    <div className="space-y-8">
      <PageHeader
        eyebrow={t('linux.eyebrow')}
        title={t('linux.title')}
        description={t('linux.sub')}
      />

      <div className="flex flex-wrap items-center gap-4">
        <div className="relative min-w-0 flex-1 basis-56">
          <SearchIcon
            size={18}
            aria-hidden="true"
            className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-primary"
          />
          <Input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={t('linux.search')}
            aria-label={t('linux.search')}
            spellCheck={false}
            className="h-12 rounded-xl pl-11 font-mono"
          />
        </div>
        {data && (
          <p className="text-sm text-text-muted">
            <b className="font-numeral text-text">{tools.length}</b> {t('linux.stat_commands')} ·{' '}
            <b className="font-numeral text-text">{examples}</b> {t('linux.stat_examples')}
          </p>
        )}
      </div>

      {groups.length > 1 && !q && (
        <nav aria-label={t('linux.topics')} className="flex flex-wrap gap-2">
          {groups.map(({ topic }) => {
            const Icon = topic?.icon ?? SquareTerminal;
            const key = topic?.key ?? 'other';
            return (
              <a
                key={key}
                href={`#topic-${key}`}
                className="inline-flex items-center gap-1.5 rounded-full border border-border bg-surface/70 px-3 py-1.5 text-sm text-text-muted transition-colors hover:border-primary/60 hover:text-text"
              >
                <Icon size={14} aria-hidden="true" />
                {topic ? (lang === 'en' ? topic.en : topic.uz) : t('linux.other')}
              </a>
            );
          })}
        </nav>
      )}

      {isLoading && (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {Array.from({ length: 8 }, (_, i) => (
            <Skeleton key={i} className="h-32 w-full" />
          ))}
        </div>
      )}

      {isError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {data && groups.length === 0 && (
        <EmptyState
          icon={<SquareTerminal size={32} />}
          title={q ? t('search.empty') : t('linux.empty')}
        />
      )}

      {groups.map(({ topic, items }) => {
        const Icon = topic?.icon ?? SquareTerminal;
        const key = topic?.key ?? 'other';
        return (
          <section key={key} id={`topic-${key}`} className="scroll-mt-20 space-y-3">
            <h2 className="flex items-center gap-2 text-lg font-medium text-text">
              <span className="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-primary/12 text-primary">
                <Icon size={16} aria-hidden="true" />
              </span>
              {topic ? (lang === 'en' ? topic.en : topic.uz) : t('linux.other')}
              <span className="font-numeral text-sm font-normal text-text-muted">
                {items.length}
              </span>
            </h2>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
              {items.map((tool) => (
                <ToolCard key={tool.slug} tool={tool} terminal />
              ))}
            </div>
          </section>
        );
      })}
    </div>
  );
}
