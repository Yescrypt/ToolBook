// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { createContext, useContext, useLayoutEffect } from 'react';

/** AppShell provides the setter; a page calls useBleed() to reach it. */
export const BleedContext = createContext<((v: boolean) => void) | null>(null);

/**
 * While `active`, asks the page shell to run <main> edge-to-edge (no content
 * padding, no footer) — for an immersive canvas, like the tool map or the
 * notes graph. Un-asks on unmount or when `active` flips back to false, so a
 * page with more than one view (e.g. a list/graph toggle) can turn it on and
 * off as the user switches.
 */
export function useBleed(active: boolean) {
  const setBleed = useContext(BleedContext);
  // Layout effect, not a plain effect: it must land before the browser
  // paints, or switching routes/views flashes the wrong <main> layout for a
  // frame.
  useLayoutEffect(() => {
    if (!setBleed) return;
    setBleed(active);
    return () => setBleed(false);
  }, [active, setBleed]);
}
