// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import clsx from 'clsx';
import { API_BASE } from '@/lib/api';

// Server-rendered (upload / Simple Icons / letter avatar, in that priority
// order — SPEC §10.6) via GET /tools/{slug}/icon, served with its own
// strict sandboxed CSP (§12.5). The endpoint falls back to a letter avatar
// by itself, so this component never needs to know which kind it got.
// Icons are served with no-store, but an <img> whose src never changes is not
// re-requested; bumping this after an upload/pick makes every icon reload.
let iconRev = 0;
export function bumpIconRev() {
  iconRev = Date.now();
}

export function ToolIcon({
  slug,
  name,
  size = 40,
  className,
  lazy = false,
}: {
  slug: string;
  name: string;
  size?: number;
  className?: string;
  lazy?: boolean;
}) {
  return (
    // eslint-disable-next-line @next/next/no-img-element -- icon bytes come from our own API, not a URL next/image's remote loader should fetch
    <img
      src={`${API_BASE}/tools/${encodeURIComponent(slug)}/icon${iconRev ? `?v=${iconRev}` : ''}`}
      alt=""
      aria-hidden="true"
      loading={lazy ? 'lazy' : undefined}
      width={size}
      height={size}
      className={clsx('inline-block shrink-0 rounded-full bg-icon-plate', className)}
    />
  );
}
