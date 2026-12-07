// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { SelectHTMLAttributes } from 'react';
import clsx from 'clsx';

export const Select = forwardRef<HTMLSelectElement, SelectHTMLAttributes<HTMLSelectElement>>(
  function Select({ className, children, ...props }, ref) {
    return (
      <select
        ref={ref}
        className={clsx(
          'tb-select h-11 w-full cursor-pointer appearance-none rounded-lg border border-border bg-surface pr-9 pl-3.5 text-text transition-colors duration-150 hover:border-primary/40 focus:border-primary/70',
          className,
        )}
        {...props}
      >
        {children}
      </select>
    );
  },
);
