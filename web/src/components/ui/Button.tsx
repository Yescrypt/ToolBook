// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { ButtonHTMLAttributes } from 'react';
import clsx from 'clsx';

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger';
type Size = 'sm' | 'md';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant;
  size?: Size;
}

const VARIANT_CLASSES: Record<Variant, string> = {
  primary:
    'bg-primary text-primary-fg shadow-[0_0_0_0_var(--color-glow)] hover:-translate-y-px hover:brightness-110 hover:shadow-[0_6px_20px_-6px_var(--color-glow)]',
  secondary:
    'bg-surface-2 text-text border border-border hover:border-primary/60 hover:bg-surface hover:text-primary',
  ghost: 'bg-transparent text-text hover:bg-surface-2 hover:text-primary',
  danger: 'bg-risk-attack text-primary-fg hover:-translate-y-px hover:brightness-110',
};

const SIZE_CLASSES: Record<Size, string> = {
  sm: 'h-8 px-3 text-sm',
  md: 'h-10 px-4 text-base',
};

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { variant = 'primary', size = 'md', className, ...props },
  ref,
) {
  return (
    <button
      ref={ref}
      className={clsx(
        'inline-flex cursor-pointer items-center justify-center gap-2 rounded-lg font-medium transition-[transform,background-color,border-color,color,box-shadow,filter] duration-150 active:translate-y-0 active:scale-[0.97] disabled:pointer-events-none disabled:opacity-50',
        VARIANT_CLASSES[variant],
        SIZE_CLASSES[size],
        className,
      )}
      {...props}
    />
  );
});
