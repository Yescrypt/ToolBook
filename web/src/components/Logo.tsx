// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { useId } from 'react';
import clsx from 'clsx';

/**
 * ToolBook mark: an open book whose pages hold a shell prompt (">" and "_").
 * Same drawing as app/icon.svg and internal/app/icon.svg; `animated` plays the
 * intro (pages open, prompt draws, cursor blinks), see .tb-logo in globals.css.
 */
export function Logo({ className, animated = false }: { className?: string; animated?: boolean }) {
  const grad = useId();
  return (
    <svg
      viewBox="0 0 64 64"
      aria-hidden="true"
      className={clsx('tb-logo', animated && 'tb-logo-animated', className)}
    >
      <defs>
        <linearGradient id={grad} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor="#F5CB76" />
          <stop offset="1" stopColor="#D9862A" />
        </linearGradient>
      </defs>
      <rect width="64" height="64" rx="15" fill={`url(#${grad})`} />
      <path
        className="tb-logo-page tb-logo-page-l"
        d="M9 17.5C17 13.5 25 14 30.5 18.5V50C25 45.8 17 45.3 9 48.5Z"
        fill="#0B1220"
      />
      <path
        className="tb-logo-page tb-logo-page-r"
        d="M55 17.5C47 13.5 39 14 33.5 18.5V50C39 45.8 47 45.3 55 48.5Z"
        fill="#0B1220"
      />
      <path
        className="tb-logo-chev"
        d="M15 26.5L21.5 32L15 37.5"
        fill="none"
        stroke="#F5CB76"
        strokeWidth="3.4"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      <rect
        className="tb-logo-cursor"
        x="38.5"
        y="35"
        width="10.5"
        height="3.4"
        rx="1.2"
        fill="#F5CB76"
      />
    </svg>
  );
}
