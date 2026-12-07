// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useI18n } from '@/lib/i18n';
import { useAppVersion } from '@/hooks/useServerHealth';
import { REPO_URL } from '@/lib/version';

export function Footer() {
  const { t } = useI18n();
  const version = useAppVersion();
  return (
    <footer className="border-t border-border px-3 py-3 text-center text-xs text-text-muted">
      ToolBook v{version} · {t('footer.built_by')} ·{' '}
      <a href={`${REPO_URL}/blob/main/LICENSE`} className="hover:text-text">
        {t('footer.license')}
      </a>{' '}
      ·{' '}
      <a
        href={REPO_URL}
        target="_blank"
        rel="noopener noreferrer nofollow"
        className="hover:text-text"
      >
        {t('footer.github')}
      </a>
    </footer>
  );
}
