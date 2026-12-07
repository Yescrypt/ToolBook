// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { InputHTMLAttributes, ReactNode } from 'react';
import clsx from 'clsx';

export interface CheckboxProps extends InputHTMLAttributes<HTMLInputElement> {
  label: ReactNode;
}

export const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(function Checkbox(
  { label, className, id, ...props },
  ref,
) {
  return (
    <label className={clsx('inline-flex items-center gap-2 text-text', className)} htmlFor={id}>
      <input
        ref={ref}
        id={id}
        type="checkbox"
        className="h-4 w-4 rounded-sm border-border accent-primary"
        {...props}
      />
      {label}
    </label>
  );
});
