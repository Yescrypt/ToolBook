// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { InputHTMLAttributes, ReactNode } from 'react';
import clsx from 'clsx';

export interface RadioProps extends InputHTMLAttributes<HTMLInputElement> {
  label: ReactNode;
}

export const Radio = forwardRef<HTMLInputElement, RadioProps>(function Radio(
  { label, className, id, ...props },
  ref,
) {
  return (
    <label className={clsx('inline-flex items-center gap-2 text-text', className)} htmlFor={id}>
      <input
        ref={ref}
        id={id}
        type="radio"
        className="h-4 w-4 border-border accent-primary"
        {...props}
      />
      {label}
    </label>
  );
});
