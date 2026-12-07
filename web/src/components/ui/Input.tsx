// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { InputHTMLAttributes } from 'react';
import clsx from 'clsx';

export const Input = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement>>(
  function Input({ className, ...props }, ref) {
    return (
      <input
        ref={ref}
        className={clsx(
          'h-11 w-full rounded-lg border border-border bg-surface px-3.5 text-text transition-colors duration-150 placeholder:text-text-muted hover:border-primary/40 focus:border-primary/70 aria-[invalid=true]:border-risk-attack',
          className,
        )}
        {...props}
      />
    );
  },
);
