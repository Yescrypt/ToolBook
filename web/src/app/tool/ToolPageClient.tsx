// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { useI18n } from '@/lib/i18n';
import { useTool } from '@/hooks/useTools';
import { ApiError } from '@/lib/api';
import { Button } from '@/components/ui/Button';
import { useActiveTarget } from '@/hooks/useTargets';
import { ToolHeader } from '@/components/ToolHeader';
import { CategoryTabs } from '@/components/CategoryTabs';
import { FilterBar } from '@/components/FilterBar';
import { CommandList } from '@/components/CommandList';
import { Skeleton } from '@/components/ui/Skeleton';
import { NotFoundState } from '@/components/NotFoundState';
import { EmptyState } from '@/components/ui/EmptyState';
import type { Risk, Tag } from '@/lib/types';

export function ToolPageClient() {
  const { t } = useI18n();
  const router = useRouter();
  const searchParams = useSearchParams();
  const slug = searchParams.get('slug') ?? '';
  const cat = searchParams.get('cat') ?? '';
  const page = Number(searchParams.get('page') ?? '1') || 1;
  const [qInput, setQInput] = useState('');
  const [q, setQ] = useState('');
  const [tags, setTags] = useState<Tag[]>([]);
  const [risk, setRisk] = useState<Risk | undefined>(undefined);
  const [matchOnly, setMatchOnly] = useState(false);
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const activeTarget = useActiveTarget();

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  const { data: tool, isLoading, error, refetch } = useTool(slug);

  function updateParams(next: Record<string, string>) {
    const params = new URLSearchParams(searchParams.toString());
    for (const [key, value] of Object.entries(next)) {
      if (value) params.set(key, value);
      else params.delete(key);
    }
    router.push(`/tool?${params.toString()}`);
  }

  function handleCategoryChange(newCategory: string) {
    updateParams({ slug, cat: newCategory, page: '1' });
  }

  function handlePageChange(newPage: number) {
    if (newPage === page) return;
    updateParams({ slug, cat, page: String(newPage) });
  }

  // Filters are kept client-side (not URL state, SPEC §9.3 only puts `cat=`
  // and `page=` in the URL) — changing them must still reset to page 1 so
  // the visible page always matches the new, smaller result set.
  function handleFilterChange<T>(setter: (v: T) => void) {
    return (v: T) => {
      setter(v);
      if (page !== 1) handlePageChange(1);
    };
  }

  function handleQChange(next: string) {
    setQInput(next);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => handleFilterChange(setQ)(next), 300);
  }

  if (!slug) {
    return <NotFoundState title={t('tool.not_found')} />;
  }

  if (isLoading) {
    return (
      <div className="space-y-4">
        <Skeleton className="h-32 w-full" />
        <Skeleton className="h-10 w-full" />
        <Skeleton className="h-28 w-full" />
      </div>
    );
  }

  if (error && !(error instanceof ApiError && error.status === 404)) {
    return (
      <EmptyState
        title={t('error.load_failed')}
        action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
      />
    );
  }

  if (!tool) {
    return <NotFoundState title={t('tool.not_found')} />;
  }

  return (
    <div className="space-y-4">
      <ToolHeader tool={tool} installMethod={searchParams.get('install') ?? undefined} />
      <CategoryTabs
        categories={tool.categories}
        activeCategory={cat}
        onChange={handleCategoryChange}
      />
      <FilterBar
        q={qInput}
        onQChange={handleQChange}
        tags={tags}
        onTagsChange={handleFilterChange(setTags)}
        risk={risk}
        onRiskChange={handleFilterChange(setRisk)}
        matchOnly={matchOnly}
        onMatchOnlyChange={handleFilterChange(setMatchOnly)}
      />
      <CommandList
        toolSlug={slug}
        filters={{ category: cat, q, tags, risk, target: activeTarget?.kind, matchOnly }}
        page={page}
        onPageChange={handlePageChange}
      />
    </div>
  );
}
