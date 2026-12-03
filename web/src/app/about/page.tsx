// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

'use client';

import { useI18n } from '@/lib/i18n';
import { useAppVersion } from '@/hooks/useServerHealth';
import { REPO_URL } from '@/lib/version';

export default function AboutPage() {
  const version = useAppVersion();
  const { t } = useI18n();
  return (
    <div className="max-w-2xl">
      <h1 className="text-2xl font-semibold text-text">{t('about.title')}</h1>
      <p className="mt-2 text-text-muted">{t('about.description')}</p>

      <dl className="mt-6 space-y-2 text-sm">
        <div className="flex gap-2">
          <dt className="text-text-muted">{t('about.version')}:</dt>
          <dd className="text-text">v{version}</dd>
        </div>
        <div className="flex gap-2">
          <dt className="text-text-muted">{t('about.license')}</dt>
        </div>
        <div className="flex gap-2">
          <dt className="font-medium text-text">{t('about.author')}</dt>
        </div>
      </dl>

      <a
        href={REPO_URL}
        target="_blank"
        rel="noopener noreferrer nofollow"
        className="mt-4 inline-block text-secondary hover:underline"
      >
        {t('about.github')}
      </a>

      <h2 className="mt-8 text-lg font-semibold text-text">{t('about.disclaimer_title')}</h2>
      <p className="mt-2 text-sm text-text-muted">{t('disclaimer.body')}</p>
    </div>
  );
}
