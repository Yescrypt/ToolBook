// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useState } from 'react';
import { SEARCH_INPUT_ID } from '@/components/Topbar';
import { TARGET_BAR_BUTTON_ID } from '@/components/TargetBar';

function isTypingTarget(el: EventTarget | null): boolean {
  const tag = (el as HTMLElement | null)?.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
}

// Global shortcuts that apply anywhere on the page (SPEC §9.7): `/` focuses
// search, `t` opens the target bar, `?` opens the shortcuts list. Per-row
// (j/k/c/i/f) and per-page ([/]) shortcuts are handled where they're
// relevant (CommandRow, CommandList) since they need local context this
// hook doesn't have.
export function useKeyboardShortcuts() {
  const [shortcutsOpen, setShortcutsOpen] = useState(false);

  useEffect(() => {
    function handler(e: KeyboardEvent) {
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      if (e.key === '/' && !isTypingTarget(e.target)) {
        e.preventDefault();
        document.getElementById(SEARCH_INPUT_ID)?.focus();
      } else if (e.key === 't' && !isTypingTarget(e.target)) {
        e.preventDefault();
        document.getElementById(TARGET_BAR_BUTTON_ID)?.click();
      } else if (e.key === '?' && !isTypingTarget(e.target)) {
        e.preventDefault();
        setShortcutsOpen((v) => !v);
      }
    }
    document.addEventListener('keydown', handler);
    return () => document.removeEventListener('keydown', handler);
  }, []);

  return { shortcutsOpen, setShortcutsOpen };
}
