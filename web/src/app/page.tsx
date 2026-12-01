// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import Link from 'next/link';
import { useI18n } from '@/lib/i18n';
import { useSections } from '@/hooks/useTools';
import { useFavoriteIds, useFavorites, useHistory } from '@/hooks/useFavorites';
import { SectionCard } from '@/components/SectionCard';
import { CommandRow } from '@/components/CommandRow';
import { Skeleton } from '@/components/ui/Skeleton';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';

export default function HomePage() {
  const { t, lang } = useI18n();
  const { data: sections, isLoading: sectionsLoading, isError: sectionsError, refetch: refetchSections } =
    useSections();
  const { data: favorites, isError: favoritesError, refetch: refetchFavorites } = useFavorites(1);
  const { data: history, isError: historyError, refetch: refetchHistory } = useHistory(1);
  const favoriteIds = useFavoriteIds();

  const toolCount = sections?.reduce((sum, s) => sum + s.tool_count, 0) ?? 0;
  const recentFavorites = favorites?.items.slice(0, 8) ?? [];
  const recentHistory = history?.items.slice(0, 10) ?? [];

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold text-text">{t('app.name')}</h1>
        <p className="mt-1 text-text-muted">{t('app.tagline')}</p>
        <div className="mt-3 flex flex-wrap gap-4 text-sm text-text-muted">
          <span>
            {t('dashboard.stats_tools')}: <span className="font-medium text-text">{toolCount}</span>
          </span>
          <span>
            {t('dashboard.stats_favorites')}: <span className="font-medium text-text">{favorites?.total ?? 0}</span>
          </span>
          <span>
            {t('dashboard.stats_history')}: <span className="font-medium text-text">{history?.total ?? 0}</span>
          </span>
        </div>
      </div>

      <section>
        {sectionsLoading ? (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
            {Array.from({ length: 8 }, (_, i) => (
              <Skeleton key={i} className="h-16 w-full" />
            ))}
          </div>
        ) : sectionsError ? (
          <EmptyState
            title={t('error.load_failed')}
            action={<Button onClick={() => void refetchSections()}>{t('error.retry')}</Button>}
          />
        ) : (
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
            {sections?.map((section) => (
              <SectionCard key={section.slug} section={section} lang={lang} />
            ))}
          </div>
        )}
      </section>

      <section>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="text-lg font-medium text-text">{t('dashboard.favorites')}</h2>
          <Link href="/favorites" className="text-sm text-secondary hover:underline">
            {t('dashboard.see_all')}
          </Link>
        </div>
        {favoritesError ? (
          <EmptyState
            title={t('error.load_failed')}
            action={<Button onClick={() => void refetchFavorites()}>{t('error.retry')}</Button>}
          />
        ) : recentFavorites.length === 0 ? (
          <EmptyState title={t('dashboard.no_favorites')} />
        ) : (
          <div className="space-y-3">
            {recentFavorites.map((item) => (
              <CommandRow
                key={item.id}
                command={item}
                isFavorite={favoriteIds.has(item.id)}
                toolSlug={item.tool_slug}
                toolContext={{ slug: item.tool_slug, name: item.tool_name }}
              />
            ))}
          </div>
        )}
      </section>

      <section>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="text-lg font-medium text-text">{t('dashboard.history')}</h2>
          <Link href="/history" className="text-sm text-secondary hover:underline">
            {t('dashboard.see_all')}
          </Link>
        </div>
        {historyError ? (
          <EmptyState
            title={t('error.load_failed')}
            action={<Button onClick={() => void refetchHistory()}>{t('error.retry')}</Button>}
          />
        ) : recentHistory.length === 0 ? (
          <EmptyState title={t('dashboard.no_history')} />
        ) : (
          <div className="space-y-3">
            {recentHistory.map((item) => (
              <CommandRow
                key={`${item.history_id}-${item.id}`}
                command={item}
                isFavorite={favoriteIds.has(item.id)}
                toolSlug={item.tool_slug}
                toolContext={{ slug: item.tool_slug, name: item.tool_name }}
              />
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
