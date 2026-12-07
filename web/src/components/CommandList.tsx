// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect } from 'react';
import { Inbox } from 'lucide-react';
import { useQueryClient } from '@tanstack/react-query';
import { useI18n } from '@/lib/i18n';
import { useCommands, commandsQueryOptions } from '@/hooks/useCommands';
import type { CommandFilters } from '@/hooks/useCommands';
import { useFavoriteIds } from '@/hooks/useFavorites';
import { Skeleton } from '@/components/ui/Skeleton';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { Pagination } from '@/components/ui/Pagination';
import { CommandRow } from './CommandRow';

export function usePageShortcuts(onPrev: () => void, onNext: () => void) {
  useEffect(() => {
    function handler(e: KeyboardEvent) {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const tag = (e.target as HTMLElement | null)?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
      if (e.key === '[') onPrev();
      else if (e.key === ']') onNext();
    }
    document.addEventListener('keydown', handler);
    return () => document.removeEventListener('keydown', handler);
  }, [onPrev, onNext]);
}

export function CommandList({
  toolSlug,
  filters,
  page,
  onPageChange,
}: {
  toolSlug: string;
  filters: CommandFilters;
  page: number;
  onPageChange: (page: number) => void;
}) {
  const { t } = useI18n();
  const { data, isLoading, isError, refetch } = useCommands(toolSlug, filters, page);
  const favoriteIds = useFavoriteIds();
  const queryClient = useQueryClient();

  function changePage(next: number) {
    if (next === page) return;
    onPageChange(next);
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  usePageShortcuts(
    () => changePage(Math.max(1, page - 1)),
    () => changePage(Math.min(data?.pages ?? page, page + 1)),
  );

  // Prefetch the next page (SPEC §9.6) so clicking "Next" is instant.
  useEffect(() => {
    if (!data || page >= data.pages) return;
    void queryClient.prefetchQuery(commandsQueryOptions(toolSlug, filters, page + 1));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [toolSlug, JSON.stringify(filters), page, data?.pages]);

  if (isLoading) {
    return (
      <div className="space-y-3">
        {Array.from({ length: 5 }, (_, i) => (
          <Skeleton key={i} className="h-28 w-full" />
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <EmptyState
        title={t('error.load_failed')}
        action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
      />
    );
  }

  if (!data || data.items.length === 0) {
    return <EmptyState icon={<Inbox size={32} />} title={t('commands.empty')} />;
  }

  return (
    <div className="space-y-4">
      <div className="space-y-3">
        {data.items.map((command) => (
          <CommandRow
            key={command.id}
            command={command}
            isFavorite={favoriteIds.has(command.id)}
            toolSlug={toolSlug}
          />
        ))}
      </div>
      <Pagination page={data.page} totalPages={data.pages} onPageChange={changePage} />
    </div>
  );
}
