// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { useI18n } from '@/lib/i18n';

export default function HomePage() {
  const { t } = useI18n();
  return (
    <div>
      <h1 className="text-2xl font-semibold text-text">{t('app.name')}</h1>
      <p className="mt-2 text-text-muted">{t('app.tagline')}</p>
    </div>
  );
}
