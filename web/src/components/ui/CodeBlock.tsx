// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useRef, useState } from 'react';
import clsx from 'clsx';
import { useI18n } from '@/lib/i18n';
import { IconButton } from './IconButton';

// shortcut: no placeholder ({{DOMAIN}}, …) highlighting yet — that needs the
// placeholder system (SPEC §7, P4). Upgrade once internal/placeholder lands.
export function CodeBlock({
  code,
  copyText,
  openUrl,
  className,
}: {
  code: string;
  /** What the copy button puts on the clipboard, if different from the displayed `code`. */
  copyText?: string;
  /** When the command is itself a link (e.g. a reference-only web tool), shows an "open site" button for it. */
  openUrl?: string;
  className?: string;
}) {
  const { t } = useI18n();
  const [state, setState] = useState<'idle' | 'copied' | 'fallback'>('idle');
  const preRef = useRef<HTMLPreElement>(null);

  async function handleCopy() {
    try {
      await navigator.clipboard.writeText(copyText ?? code);
      setState('copied');
    } catch {
      const range = document.createRange();
      if (preRef.current) {
        range.selectNodeContents(preRef.current);
        const selection = window.getSelection();
        selection?.removeAllRanges();
        selection?.addRange(range);
      }
      setState('fallback');
    }
    setTimeout(() => setState('idle'), 1500);
  }

  return (
    <div
      className={clsx(
        'flex items-center gap-2 rounded-md border border-border bg-surface-2 px-3 py-2',
        className,
      )}
    >
      <pre
        ref={preRef}
        className="flex-1 overflow-x-auto whitespace-pre font-mono text-sm text-text"
      >
        {code}
      </pre>
      {openUrl && (
        <IconButton aria-label={t('code.open_site')} onClick={() => window.open(openUrl, '_blank', 'noopener,noreferrer')}>
          ↗
        </IconButton>
      )}
      <IconButton
        aria-label={
          state === 'idle'
            ? t('code.copy')
            : state === 'copied'
              ? t('code.copied')
              : t('code.copy_fallback')
        }
        onClick={handleCopy}
      >
        {state === 'idle' ? '⧉' : '✓'}
      </IconButton>
    </div>
  );
}
