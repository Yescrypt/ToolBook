// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import clsx from 'clsx';
import type { Risk } from './RiskBadge';

const DOT_CLASSES: Record<Risk, string> = {
  passive: 'bg-risk-passive',
  noisy: 'bg-risk-noisy',
  attack: 'bg-risk-attack',
};

/**
 * Single-select risk chips — the same dot+label pairing as RiskBadge, but as
 * clickable pills, so choosing a risk reads the same as seeing one.
 */
export function RiskPicker({
  value,
  options,
  onChange,
}: {
  value: Risk | '';
  options: { value: Risk; label: string }[];
  onChange: (risk: Risk) => void;
}) {
  return (
    <div role="radiogroup" className="flex flex-wrap gap-1.5">
      {options.map((o) => {
        const active = value === o.value;
        return (
          <button
            key={o.value}
            type="button"
            role="radio"
            aria-checked={active}
            onClick={() => onChange(o.value)}
            className={clsx(
              'inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs transition-all duration-200',
              active
                ? 'border-primary bg-primary/15 text-text'
                : 'border-border bg-surface-2/70 text-text-muted hover:border-primary/40 hover:text-text',
            )}
          >
            <span
              className={clsx(
                'h-2 w-2 rounded-full transition-transform duration-200',
                DOT_CLASSES[o.value],
                active && 'scale-125',
              )}
              aria-hidden="true"
            />
            {o.label}
          </button>
        );
      })}
    </div>
  );
}
