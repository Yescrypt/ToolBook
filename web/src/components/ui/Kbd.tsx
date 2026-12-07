// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import type { HTMLAttributes } from 'react';
import clsx from 'clsx';

export function Kbd({ className, ...props }: HTMLAttributes<HTMLElement>) {
  return (
    <kbd
      className={clsx(
        'rounded-sm border border-border bg-surface-2 px-1.5 py-0.5 font-mono text-xs text-text-muted',
        className,
      )}
      {...props}
    />
  );
}
