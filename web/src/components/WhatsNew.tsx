// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useRef } from 'react';
import { useI18n } from '@/lib/i18n';
import { useAppVersion } from '@/hooks/useServerHealth';
import { useSections } from '@/hooks/useTools';
import { useToast } from '@/components/ui/Toast';

const KEY = 'toolbook.seen';

function readSeen(): { v?: string; tools?: number } | null {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? 'null') as { v?: string; tools?: number } | null;
  } catch {
    return null;
  }
}

/**
 * Remembers the version and tool count of the last visit and, when either
 * changed (an update brought new tools), shows one friendly toast. The very
 * first visit only records the numbers.
 */
export function WhatsNew() {
  const { t } = useI18n();
  const { news, info } = useToast();
  const version = useAppVersion();
  const sections = useSections();
  const done = useRef(false);

  const tools = sections.data?.reduce((sum, s) => sum + s.tool_count, 0) ?? 0;

  useEffect(() => {
    if (done.current || tools === 0) return;
    done.current = true;
    const seen = readSeen();
    try {
      localStorage.setItem(KEY, JSON.stringify({ v: version, tools }));
    } catch {
      /* storage blocked: skip the toast, nothing breaks */
    }
    if (!seen) return;
    const added = tools - (seen.tools ?? tools);
    if (added > 0) {
      news(t('whatsnew.tools').replace('{n}', String(added)), {
        title:
          seen.v !== version ? t('whatsnew.updated').replace('{v}', version) : t('whatsnew.title'),
        action: { label: t('whatsnew.see'), href: '/' },
      });
    } else if (seen.v && seen.v !== version) {
      news(t('whatsnew.updated').replace('{v}', version), { title: t('whatsnew.title') });
    }
  }, [tools, version, news, t]);

  // A background/CLI restart onto a new build (manual stop+start, apt
  // upgrade, the one-click apply flow, …) doesn't touch this already-open
  // tab's JS; the health poll (useServerHealth, every 15s) is the only way
  // it finds out. First observed value is the baseline, not a change: it was
  // served by the very build this bundle came from, so it only ever differs
  // from a later poll once the running server has actually been replaced.
  const sessionVersion = useRef<string | null>(null);
  const reloadAnnounced = useRef(false);
  useEffect(() => {
    if (!version) return;
    if (sessionVersion.current === null) {
      sessionVersion.current = version;
      return;
    }
    if (version !== sessionVersion.current && !reloadAnnounced.current) {
      reloadAnnounced.current = true;
      info(t('whatsnew.reload_body').replace('{v}', version), {
        title: t('whatsnew.reload_title'),
        action: { label: t('whatsnew.reload_action'), onClick: () => window.location.reload() },
        duration: 20_000,
      });
    }
  }, [version, info, t]);

  return null;
}
