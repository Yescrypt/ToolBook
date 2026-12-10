// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { useQueryClient } from '@tanstack/react-query';
import { Search as SearchIcon } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSearch, searchQueryOptions } from '@/hooks/useCommands';
import { useSections, useTools } from '@/hooks/useTools';
import { ToolCard } from '@/components/ToolCard';
import { useFavoriteIds } from '@/hooks/useFavorites';
import { useActiveTarget } from '@/hooks/useTargets';
import { usePageShortcuts } from '@/components/CommandList';
import { CommandRow } from '@/components/CommandRow';
import { Input } from '@/components/ui/Input';
import { Skeleton } from '@/components/ui/Skeleton';
import { PageHeader } from '@/components/ui/PageHeader';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { Pagination } from '@/components/ui/Pagination';

export function SearchPageClient() {
  const { t, lang } = useI18n();
  const router = useRouter();
  const searchParams = useSearchParams();
  const q = searchParams.get('q') ?? '';
  const page = Number(searchParams.get('page') ?? '1') || 1;
  const [inputValue, setInputValue] = useState(q);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const queryClient = useQueryClient();

  const activeTarget = useActiveTarget();
  const searchFilters = { target: activeTarget?.kind };
  const { data, isLoading, isError, refetch } = useSearch(q, searchFilters, page);
  const favoriteIds = useFavoriteIds();
  const sections = useSections();
  const tools = useTools('', q.trim(), 1, q.trim() !== '');
  const toolMatches = q.trim() ? (tools.data?.items.slice(0, 6) ?? []) : [];
  const noMatches = q.trim() && data?.items.length === 0 && tools.data?.items.length === 0;

  // Keep the input in sync when `q` changes from outside this component
  // (e.g. a new Topbar search while already on /search).
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setInputValue(q);
  }, [q]);

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  function updateParams(next: Record<string, string>) {
    const params = new URLSearchParams(searchParams.toString());
    for (const [key, value] of Object.entries(next)) {
      if (value) params.set(key, value);
      else params.delete(key);
    }
    router.push(`/search?${params.toString()}`);
  }

  function handleQChange(newQ: string) {
    setInputValue(newQ);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => updateParams({ q: newQ, page: '1' }), 300);
  }

  function handlePageChange(newPage: number) {
    if (newPage === page) return;
    updateParams({ q, page: String(newPage) });
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  usePageShortcuts(
    () => handlePageChange(Math.max(1, page - 1)),
    () => handlePageChange(Math.min(data?.pages ?? page, page + 1)),
  );

  useEffect(() => {
    if (!data || page >= data.pages) return;
    void queryClient.prefetchQuery(searchQueryOptions(q, searchFilters, page + 1));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [q, page, data?.pages, activeTarget?.kind]);

  return (
    <div className="space-y-6">
      <PageHeader title={t('search.title')} description={t('search.sub')} />
      <div className="relative">
        <SearchIcon
          size={20}
          className="pointer-events-none absolute top-1/2 left-4 -translate-y-1/2 text-primary"
          aria-hidden="true"
        />
        <Input
          autoFocus
          value={inputValue}
          onChange={(e) => handleQChange(e.target.value)}
          placeholder={t('topbar.search_placeholder')}
          aria-label={t('topbar.search_placeholder')}
          className="h-14 rounded-xl pl-12 text-lg shadow-[0_0_0_1px_transparent] focus:shadow-[0_0_24px_var(--color-glow)]"
        />
      </div>

      {q.trim() === '' && (
        <EmptyState
          icon={<SearchIcon size={32} />}
          title={t('search.prompt')}
          description={t('search.prompt_hint')}
        />
      )}

      {q.trim() !== '' && isLoading && (
        <div className="space-y-3">
          {Array.from({ length: 5 }, (_, i) => (
            <Skeleton key={i} className="h-28 w-full" />
          ))}
        </div>
      )}

      {isError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {toolMatches.length > 0 && (
        <section aria-labelledby="search-tool-heading" className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 id="search-tool-heading" className="text-lg font-semibold text-text">
              {t('search.tools')}
            </h2>
            {tools.data && tools.data.total > toolMatches.length && (
              <Link
                href={`/section/?s=all&q=${encodeURIComponent(q.trim())}`}
                className="text-sm text-secondary hover:underline"
              >
                {t('search.all_tools')}
              </Link>
            )}
          </div>
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {toolMatches.map((tool) => (
              <ToolCard
                key={tool.slug}
                tool={tool}
                sectionLabel={
                  sections.data?.find((section) => section.slug === tool.section)?.[lang]
                }
              />
            ))}
          </div>
        </section>
      )}

      {q.trim() && tools.isError && (
        <EmptyState
          title={t('search.tools_failed')}
          action={<Button onClick={() => void tools.refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {noMatches && (
        <EmptyState
          icon={<SearchIcon size={32} />}
          title={t('search.empty')}
          description={t('search.empty_hint')}
        />
      )}

      {data && data.items.length > 0 && (
        <section aria-labelledby="search-command-heading" className="space-y-4">
          <h2 id="search-command-heading" className="text-lg font-semibold text-text">
            {t('search.commands')}
          </h2>
          <p className="text-sm text-text-muted">
            {t('search.count').replace('{n}', String(data.total))}
            {data.truncated && ` · ${t('search.truncated')}`}
          </p>
          <div className="space-y-3">
            {data.items.map((result) => (
              <CommandRow
                key={result.id}
                command={result}
                isFavorite={favoriteIds.has(result.id)}
                toolSlug={result.tool_slug}
                toolContext={{ slug: result.tool_slug, name: result.tool_name }}
              />
            ))}
          </div>
          <Pagination page={data.page} totalPages={data.pages} onPageChange={handlePageChange} />
        </section>
      )}
    </div>
  );
}
