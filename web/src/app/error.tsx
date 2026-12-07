// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect } from 'react';
import { useI18n } from '@/lib/i18n';
import { Button } from '@/components/ui/Button';

// Route-level error boundary: shows what failed and where, instead of
// Next's blank "This page couldn't load". Text only, never HTML.
export default function RouteError({ error, reset }: { error: Error; reset: () => void }) {
  const { t } = useI18n();
  useEffect(() => {
    console.error('[ToolBook] page crashed:', error);
  }, [error]);

  return (
    <div role="alert" className="mx-auto max-w-2xl space-y-4 py-16">
      <h1 className="text-2xl text-text">{t('error.page_crashed')}</h1>
      <p className="text-sm text-text-muted">{t('error.page_crashed_hint')}</p>
      <pre className="overflow-x-auto rounded-md border border-risk-attack/50 bg-surface-2 p-3 font-mono text-xs whitespace-pre-wrap text-text">
        {error.message}
        {error.stack ? `\n\n${error.stack.split('\n').slice(1, 8).join('\n')}` : ''}
      </pre>
      <Button onClick={reset}>{t('error.reload')}</Button>
    </div>
  );
}
