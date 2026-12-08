// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import type { CSSProperties } from 'react';

/** Deterministic hue (0-359) for a free-form tag string, stable across sessions. */
export function tagHue(tag: string): number {
  let h = 0;
  for (let i = 0; i < tag.length; i++) h = (h * 31 + tag.charCodeAt(i)) | 0;
  return ((h % 360) + 360) % 360;
}

export function tagDotColor(tag: string): string {
  return `hsl(${tagHue(tag)} 70% 55%)`;
}

export function tagTintStyle(tag: string): CSSProperties {
  return { backgroundColor: `hsl(${tagHue(tag)} 70% 50% / 0.14)` };
}
