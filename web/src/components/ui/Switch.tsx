// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import clsx from 'clsx';

export function Switch({
  checked,
  onChange,
  label,
  className,
}: {
  checked: boolean;
  onChange: (checked: boolean) => void;
  label: string;
  className?: string;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      onClick={() => onChange(!checked)}
      className={clsx(
        // Track changes color between states (on = green, off = red — the same
        // risk-passive/risk-attack tokens already used for badges elsewhere)
        // and spells out ON/OFF next to the knob, so the state never relies on
        // color or position alone.
        'relative h-6 w-16 shrink-0 rounded-full border transition-colors duration-150',
        checked ? 'border-risk-passive bg-risk-passive' : 'border-risk-attack bg-risk-attack',
        className,
      )}
    >
      <span
        className={clsx(
          'absolute inset-0 flex items-center text-[10px] font-bold tracking-wide text-white',
          checked ? 'justify-start pl-2' : 'justify-end pr-2',
        )}
      >
        {checked ? 'ON' : 'OFF'}
      </span>
      <span
        className={clsx(
          'absolute left-0.5 top-0.5 h-5 w-5 rounded-full bg-white shadow-sm transition-transform duration-150',
          checked ? 'translate-x-10' : 'translate-x-0',
        )}
      />
    </button>
  );
}
