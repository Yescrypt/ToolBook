// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { ChevronRight } from 'lucide-react';
import type { ReactNode } from 'react';

/**
 * Styled <details>: a rotating chevron instead of the browser's default
 * marker, a card look that matches the rest of the form, consistent for
 * optional/secondary field groups (flags, example, extra options …).
 */
export function Disclosure({
  summary,
  defaultOpen,
  children,
}: {
  summary: ReactNode;
  defaultOpen?: boolean;
  children: ReactNode;
}) {
  return (
    <details
      open={defaultOpen}
      className="group rounded-lg border border-border bg-surface-2/40 transition-colors duration-150 open:bg-surface-2/70"
    >
      <summary className="flex cursor-pointer list-none items-center gap-2 px-4 py-3 text-sm font-medium text-text select-none [&::-webkit-details-marker]:hidden">
        <ChevronRight
          size={16}
          className="shrink-0 text-text-muted transition-transform duration-200 group-open:rotate-90"
          aria-hidden="true"
        />
        {summary}
      </summary>
      <div className="space-y-3 px-4 pb-4">{children}</div>
    </details>
  );
}
