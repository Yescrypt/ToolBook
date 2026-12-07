// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import { ArrowUpCircle, Copy, X } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { ApiError } from '@/lib/api';
import { useApplyUpdate, useUpdateInfo } from '@/hooks/useUpdate';
import { useToast } from '@/components/ui/Toast';

const DISMISS_KEY = 'toolbook.update.dismissed';

/** Slim notice under the top bar when a newer release exists. */
export function UpdateBanner() {
  const { t } = useI18n();
  const { show } = useToast();
  const { data } = useUpdateInfo();
  const apply = useApplyUpdate();
  const [hidden, setHidden] = useState<string | null>(() =>
    typeof window === 'undefined' ? null : window.localStorage.getItem(DISMISS_KEY),
  );
  const [done, setDone] = useState(false);

  if (!data?.available || !data.latest || hidden === data.latest) return null;
  const latest = data.latest;

  async function copy() {
    try {
      await navigator.clipboard.writeText(data?.command ?? '');
      show(t('update.copied'));
    } catch {
      show(t('code.copy_fallback'));
    }
  }

  function dismiss() {
    window.localStorage.setItem(DISMISS_KEY, latest);
    setHidden(latest);
  }

  return (
    <div
      role="status"
      className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-border bg-primary/10 px-4 py-2 text-sm print:hidden"
    >
      <ArrowUpCircle size={16} className="text-primary" aria-hidden="true" />
      <span className="text-text">
        {done
          ? t('update.done')
          : `${t('update.available')} v${latest} (${t('update.you_have')} v${data.current})`}
      </span>
      {!done && data.command && (
        <>
          <code className="rounded-sm bg-surface-2 px-2 py-0.5 font-mono text-xs text-text">
            {data.command}
          </code>
          <button
            type="button"
            onClick={() => void copy()}
            className="inline-flex items-center gap-1 text-primary hover:underline"
          >
            <Copy size={13} aria-hidden="true" />
            {t('code.copy')}
          </button>
        </>
      )}
      {!done && data.can_apply && (
        <button
          type="button"
          disabled={apply.isPending}
          onClick={() =>
            apply.mutate(undefined, {
              onSuccess: () => {
                setDone(true);
                reloadWhenRestarted(data.current);
              },
              onError: (e) => show(e instanceof ApiError ? e.message : t('error.load_failed')),
            })
          }
          className="rounded-md bg-primary px-3 py-1 text-xs font-medium text-primary-fg disabled:opacity-60"
        >
          {apply.isPending ? t('update.updating') : t('update.apply')}
        </button>
      )}
      {data.release_url && (
        <a
          href={data.release_url}
          target="_blank"
          rel="noopener noreferrer nofollow"
          className="text-text-muted hover:text-text"
        >
          {t('update.whats_new')}
        </a>
      )}
      <button
        type="button"
        onClick={dismiss}
        aria-label={t('update.dismiss')}
        className="ml-auto text-text-muted hover:text-text"
      >
        <X size={15} aria-hidden="true" />
      </button>
    </div>
  );
}

/** After a one-click update the server restarts itself; reload once the new version answers. */
function reloadWhenRestarted(oldVersion: string | undefined) {
  const started = Date.now();
  const timer = window.setInterval(() => {
    if (Date.now() - started > 90_000) {
      window.clearInterval(timer); // give up: the banner already says how to restart by hand
      return;
    }
    fetch('/api/v1/health')
      .then((r) => (r.ok ? (r.json() as Promise<{ version?: string }>) : null))
      .then((h) => {
        if (h?.version && h.version !== oldVersion) {
          window.clearInterval(timer);
          window.location.reload();
        }
      })
      .catch(() => undefined); // server is between versions
  }, 1500);
}
