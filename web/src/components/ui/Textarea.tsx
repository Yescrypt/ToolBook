// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { TextareaHTMLAttributes } from 'react';
import clsx from 'clsx';

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaHTMLAttributes<HTMLTextAreaElement>>(
  function Textarea({ className, ...props }, ref) {
    return (
      <textarea
        ref={ref}
        className={clsx(
          'w-full rounded-md border border-border bg-surface px-3 py-2 text-text placeholder:text-text-muted',
          className,
        )}
        {...props}
      />
    );
  },
);
