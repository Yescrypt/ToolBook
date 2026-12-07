// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { Star } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useFavorites } from '@/hooks/useFavorites';
import { CommandRow } from '@/components/CommandRow';
import { Skeleton } from '@/components/ui/Skeleton';
import { PageHeader } from '@/components/ui/PageHeader';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { Pagination } from '@/components/ui/Pagination';

export function FavoritesPageClient() {
  const { t } = useI18n();
  const router = useRouter();
  const searchParams = useSearchParams();
  const page = Number(searchParams.get('page') ?? '1') || 1;
  const { data, isLoading, isError, refetch } = useFavorites(page);

  function handlePageChange(next: number) {
    if (next === page) return;
    router.push(`/favorites?page=${next}`);
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow={t('sidebar.library')}
        title={t('nav.favorites')}
        description={t('favorites.sub')}
      />

      {isLoading && (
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

      {data && data.items.length === 0 && (
        <EmptyState
          icon={<Star size={32} />}
          title={t('dashboard.no_favorites')}
          description={t('favorites.empty_hint')}
          action={
            <Link
              href="/section?id=all"
              className="mt-2 text-sm font-medium text-primary hover:underline"
            >
              {t('empty.browse_tools')} →
            </Link>
          }
        />
      )}

      {data && data.items.length > 0 && (
        <div className="space-y-4">
          <div className="space-y-3">
            {data.items.map((item) => (
              <CommandRow
                key={item.id}
                command={item}
                isFavorite
                toolSlug={item.tool_slug}
                toolContext={{ slug: item.tool_slug, name: item.tool_name }}
              />
            ))}
          </div>
          <Pagination page={data.page} totalPages={data.pages} onPageChange={handlePageChange} />
        </div>
      )}
    </div>
  );
}
