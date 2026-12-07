// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { Search } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useSections, useTools } from '@/hooks/useTools';
import { ToolCard } from '@/components/ToolCard';
import { Input } from '@/components/ui/Input';
import { Skeleton } from '@/components/ui/Skeleton';
import { NotFoundState } from '@/components/NotFoundState';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { Pagination } from '@/components/ui/Pagination';

// SPEC §9.1 also lists OS/tag filters for this page; GET /tools (SPEC
// §8.4) only takes section+q, so those are deliberately not implemented
// here yet — a fast-follow once the API supports them.
export function SectionPageClient() {
  const { t, lang } = useI18n();
  const router = useRouter();
  const searchParams = useSearchParams();
  const slug = searchParams.get('s') ?? '';
  const page = Number(searchParams.get('page') ?? '1') || 1;
  const [inputValue, setInputValue] = useState('');
  const [q, setQ] = useState('');
  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, []);

  const { data: sections } = useSections();
  const isAll = slug === 'all';
  const { data, isLoading, isError, refetch } = useTools(isAll ? '' : slug, q, page, slug !== '');
  const section = sections?.find((s) => s.slug === slug);

  function handlePageChange(newPage: number) {
    if (newPage === page) return;
    const params = new URLSearchParams(searchParams.toString());
    params.set('page', String(newPage));
    router.push(`/section?${params.toString()}`);
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  function handleQChange(next: string) {
    setInputValue(next);
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => {
      setQ(next);
      if (page !== 1) handlePageChange(1);
    }, 300);
  }

  if (!slug || (!isAll && sections && !section))
    return <NotFoundState title={t('section.not_found')} />;

  return (
    <div className="space-y-4">
      <header className="tb-rise">
        <p className="tb-eyebrow">{t('sidebar.sections')}</p>
        <h1 className="mt-1 text-3xl font-semibold text-text">
          {isAll ? t('sidebar.all') : section ? (lang === 'en' ? section.en : section.uz) : slug}
        </h1>
      </header>
      <div className="relative max-w-xs">
        <Search
          size={16}
          className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-text-muted"
          aria-hidden="true"
        />
        <Input
          value={inputValue}
          onChange={(e) => handleQChange(e.target.value)}
          placeholder={t('filter.search_placeholder')}
          aria-label={t('filter.search_placeholder')}
          className="h-9 pl-9"
        />
      </div>

      {isLoading && (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-24 w-full" />
          ))}
        </div>
      )}

      {isError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {data && data.items.length === 0 && (
        <EmptyState
          title={t('tools.empty')}
          description={t('tools.empty_hint')}
          action={
            <Link
              href="/new?type=tool"
              className="mt-2 inline-flex h-9 items-center rounded-md bg-primary px-3 text-sm font-medium text-primary-fg"
            >
              {t('tool.new')}
            </Link>
          }
        />
      )}

      {data && data.items.length > 0 && (
        <>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {data.items.map((tool) => (
              <ToolCard key={tool.slug} tool={tool} />
            ))}
          </div>
          <Pagination page={data.page} totalPages={data.pages} onPageChange={handlePageChange} />
        </>
      )}
    </div>
  );
}
