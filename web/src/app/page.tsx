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
  const {
    data: sections,
    isLoading: sectionsLoading,
    isError: sectionsError,
    refetch: refetchSections,
  } = useSections();
  const { data: favorites, isError: favoritesError, refetch: refetchFavorites } = useFavorites(1);
  const { data: history, isError: historyError, refetch: refetchHistory } = useHistory(1);
  const favoriteIds = useFavoriteIds();

  const toolCount = sections?.reduce((sum, s) => sum + s.tool_count, 0) ?? 0;
  const recentFavorites = favorites?.items.slice(0, 8) ?? [];
  const recentHistory = history?.items.slice(0, 10) ?? [];

  return (
    <div className="space-y-10">
      <header className="tb-rise relative">
        <p className="tb-eyebrow">{t('dashboard.eyebrow')}</p>
        <h1 className="tb-cursor font-display mt-2 text-3xl font-semibold text-text sm:text-4xl">
          {t('app.name')}
        </h1>
        <p className="mt-2 max-w-2xl text-text-muted">{t('app.tagline')}</p>
        <div className="mt-6 grid max-w-xl grid-cols-3 gap-3">
          {[
            { label: t('dashboard.stats_tools'), value: toolCount, href: '/section?s=recon' },
            {
              label: t('dashboard.stats_favorites'),
              value: favorites?.total ?? 0,
              href: '/favorites',
            },
            { label: t('dashboard.stats_history'), value: history?.total ?? 0, href: '/history' },
          ].map((stat) => (
            <Link
              key={stat.label}
              href={stat.href}
              className="group rounded-lg border border-border bg-surface/70 px-4 py-3 transition-colors duration-150 hover:border-primary/50"
            >
              <span className="block text-xs text-text-muted">{stat.label}</span>
              <span className="font-display block text-2xl font-semibold text-text group-hover:text-primary">
                {stat.value}
              </span>
            </Link>
          ))}
        </div>
      </header>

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
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
            {sections?.map((section, i) => (
              <SectionCard
                key={section.slug}
                section={section}
                lang={lang}
                index={i}
                countLabel={t('section.tools_label')}
              />
            ))}
          </div>
        )}
      </section>

      <section>
        <div className="mb-3 flex items-center justify-between">
          <h2 className="tb-eyebrow">{t('dashboard.favorites')}</h2>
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
          <h2 className="tb-eyebrow">{t('dashboard.history')}</h2>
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
