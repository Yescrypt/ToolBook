// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import clsx from 'clsx';
import type { HTMLAttributes } from 'react';

export function TagChip({ className, ...props }: HTMLAttributes<HTMLSpanElement>) {
  return (
    <span
      className={clsx(
        'inline-flex items-center rounded-sm bg-surface-2 px-2 py-0.5 text-xs text-text',
        className,
      )}
      {...props}
    />
  );
}
