// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useI18n } from '@/lib/i18n';
import { langText } from '@/lib/labels';
import { Tabs } from '@/components/ui/Tabs';
import type { CategoryDetail } from '@/lib/types';

export function CategoryTabs({
  categories,
  activeCategory,
  onChange,
}: {
  categories: CategoryDetail[];
  activeCategory: string;
  onChange: (category: string) => void;
}) {
  const { t, lang } = useI18n();
  const total = categories.reduce((sum, c) => sum + c.command_count, 0);
  const items = [
    { id: '', label: `${t('category.all')} (${total})` },
    ...categories
      .filter((c) => c.command_count > 0) // empty categories would show as dead "(0)" tabs
      .map((c) => ({
        id: c.slug,
        label: `${langText(c.name, lang)} (${c.command_count})`,
      })),
  ];
  return <Tabs items={items} activeId={activeCategory} onChange={onChange} />;
}
