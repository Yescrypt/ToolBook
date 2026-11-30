// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import { describe, expect, it } from 'vitest';

// Kept in sync with web/src/styles/tokens.css (SPEC §10.1 "Odyssey" palette).
const DARK = {
  bg: '#0b1220',
  surface: '#111a2e',
  surface2: '#16213a',
  text: '#e6edf7',
  textMuted: '#94a3b8',
  primary: '#e0a84f',
  primaryFg: '#0b1220',
  secondary: '#38bdf8',
};

const LIGHT = {
  bg: '#f7f8fb',
  surface: '#ffffff',
  surface2: '#eef2f7',
  text: '#0b1220',
  textMuted: '#475569',
  primary: '#9c6310',
  primaryFg: '#ffffff',
  secondary: '#0369a1',
};

function srgbChannel(c: number): number {
  const v = c / 255;
  return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
}

function relativeLuminance(hex: string): number {
  const n = Number.parseInt(hex.slice(1), 16);
  const r = (n >> 16) & 0xff;
  const g = (n >> 8) & 0xff;
  const b = n & 0xff;
  return 0.2126 * srgbChannel(r) + 0.7152 * srgbChannel(g) + 0.0722 * srgbChannel(b);
}

function contrastRatio(a: string, b: string): number {
  const l1 = relativeLuminance(a);
  const l2 = relativeLuminance(b);
  const lighter = Math.max(l1, l2);
  const darker = Math.min(l1, l2);
  return (lighter + 0.05) / (darker + 0.05);
}

// SPEC §10.1: normal text >= 4.5:1.
const AA_NORMAL_TEXT = 4.5;

describe.each([
  ['dark', DARK],
  ['light', LIGHT],
])('%s theme contrast (WCAG AA, normal text >= 4.5:1)', (_name, palette) => {
  const pairs: [string, string, string][] = [
    ['bg vs text', palette.bg, palette.text],
    ['surface vs text', palette.surface, palette.text],
    ['surface2 vs text', palette.surface2, palette.text],
    ['bg vs text-muted', palette.bg, palette.textMuted],
    ['surface vs text-muted', palette.surface, palette.textMuted],
    ['primary vs primary-fg', palette.primary, palette.primaryFg],
    ['bg vs secondary', palette.bg, palette.secondary],
  ];

  it.each(pairs)('%s meets AA', (_label, fg, bg) => {
    expect(contrastRatio(fg, bg)).toBeGreaterThanOrEqual(AA_NORMAL_TEXT);
  });
});
