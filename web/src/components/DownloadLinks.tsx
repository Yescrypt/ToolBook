// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { Download } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { REPO_URL } from '@/lib/version';

const TARGETS = ['Linux', 'Windows'] as const;

/** Links to the latest release builds; stacks into icons when the sidebar is collapsed. */
export function DownloadLinks() {
  const { t } = useI18n();
  return (
    <div className="tb-dl flex items-center gap-1 px-2 pt-2" aria-label={t('download.label')}>
      {TARGETS.map((os) => (
        <a
          key={os}
          href={`${REPO_URL}/releases/latest`}
          target="_blank"
          rel="noopener noreferrer"
          title={`${t('download.label')}: ${os}`}
          className="inline-flex h-7 items-center gap-1 rounded-md border border-border px-2 text-xs text-text-muted transition-colors duration-150 hover:bg-surface-2 hover:text-primary"
        >
          <Download size={13} aria-hidden="true" />
          <span className="tb-dl-text">{os}</span>
        </a>
      ))}
    </div>
  );
}
