// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { forwardRef } from 'react';
import type { ButtonHTMLAttributes } from 'react';
import clsx from 'clsx';
import { Tooltip } from './Tooltip';

export interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  'aria-label': string;
  size?: 'sm' | 'md';
}

const SIZE_CLASSES = { sm: 'h-8 w-8', md: 'h-10 w-10' };

export const IconButton = forwardRef<HTMLButtonElement, IconButtonProps>(function IconButton(
  { className, size = 'md', ...props },
  ref,
) {
  return (
    <Tooltip label={props['aria-label']}>
      <button
        ref={ref}
        className={clsx(
          'inline-flex items-center justify-center rounded-md text-text transition-colors duration-150 hover:bg-surface-2',
          SIZE_CLASSES[size],
          className,
        )}
        {...props}
      />
    </Tooltip>
  );
});
