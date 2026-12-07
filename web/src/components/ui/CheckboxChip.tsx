// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import clsx from 'clsx';
import { Check } from 'lucide-react';
import type { ReactNode } from 'react';

/**
 * Compact, animated pill checkbox — for a set of optional toggles (extra
 * sections, OS targets) that should flow and wrap instead of sitting in a
 * tall grid. The check mark scales in; the pill's border/background fade.
 */
export function CheckboxChip({
  label,
  checked,
  onChange,
}: {
  label: ReactNode;
  checked: boolean;
  onChange: () => void;
}) {
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={checked}
      onClick={onChange}
      className={clsx(
        'inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs transition-all duration-200',
        checked
          ? 'border-primary bg-primary/15 text-text'
          : 'border-border bg-surface-2/70 text-text-muted hover:border-primary/40 hover:text-text',
      )}
    >
      <span
        className={clsx(
          'flex h-3.5 w-3.5 shrink-0 items-center justify-center rounded-full border transition-all duration-200',
          checked ? 'border-primary bg-primary' : 'border-border bg-transparent',
        )}
      >
        <Check
          size={10}
          strokeWidth={3}
          className={clsx(
            'text-primary-fg transition-transform duration-200',
            checked ? 'scale-100' : 'scale-0',
          )}
        />
      </span>
      {label}
    </button>
  );
}
