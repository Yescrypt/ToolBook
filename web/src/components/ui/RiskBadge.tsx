// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import clsx from 'clsx';

export type Risk = 'passive' | 'noisy' | 'attack';

const DOT_CLASSES: Record<Risk, string> = {
  passive: 'bg-risk-passive',
  noisy: 'bg-risk-noisy',
  attack: 'bg-risk-attack',
};

// Risk is always conveyed by the dot AND this text label together — never
// color alone (SPEC §10.5 accessibility).
export function RiskBadge({
  risk,
  label,
  className,
}: {
  risk: Risk;
  label: string;
  className?: string;
}) {
  return (
    <span
      className={clsx(
        'inline-flex items-center gap-1.5 rounded-sm border border-border px-2 py-0.5 text-xs text-text',
        className,
      )}
    >
      <span className={clsx('h-2 w-2 rounded-full', DOT_CLASSES[risk])} aria-hidden="true" />
      {label}
    </span>
  );
}
