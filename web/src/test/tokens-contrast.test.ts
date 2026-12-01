// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import { describe, expect, it } from 'vitest';

// Kept in sync with web/src/styles/tokens.css (mint-on-charcoal palette, SPEC §10.1 change).
const DARK = {
  bg: '#070c0b',
  surface: '#0e1513',
  surface2: '#151e1b',
  text: '#e8efec',
  textMuted: '#94a59e',
  primary: '#34d3a3',
  primaryFg: '#03130d',
  secondary: '#5fd8c4',
  riskAttack: '#ef4444',
};

const LIGHT = {
  bg: '#f3f8f6',
  surface: '#ffffff',
  surface2: '#eaf2ef',
  text: '#0a1311',
  textMuted: '#455852',
  primary: '#0a7558',
  primaryFg: '#ffffff',
  secondary: '#0a6870',
  riskAttack: '#b91c1c',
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
    // server-unreachable banner (AppShell) — primary-fg happens to flip
    // dark/light exactly right for this pairing too; locked in so a future
    // token change can't silently break it.
    ['risk-attack vs primary-fg', palette.riskAttack, palette.primaryFg],
  ];

  it.each(pairs)('%s meets AA', (_label, fg, bg) => {
    expect(contrastRatio(fg, bg)).toBeGreaterThanOrEqual(AA_NORMAL_TEXT);
  });
});

// Letter avatars (SPEC §10.6) render at several sizes (36-48px in this
// phase's components) — small enough, at semibold weight, that axe-core
// and a strict WCAG reading both treat them as normal text, so hold them
// to the 4.5:1 floor rather than the large-text 3:1 one (caught by a real
// axe serious violation on avatar-6 at 36px during P3's E2E pass).
const AVATAR_FG = '#ffffff';
const AVATAR_COLORS = [
  '#2563eb',
  '#7c3aed',
  '#be185d',
  '#dc2626',
  '#b45309',
  '#047857',
  '#0e7490',
  '#4f46e5',
];

describe('letter-avatar palette contrast (WCAG AA, normal text >= 4.5:1)', () => {
  it.each(AVATAR_COLORS)('avatar color %s vs white text meets AA', (bg) => {
    expect(contrastRatio(AVATAR_FG, bg)).toBeGreaterThanOrEqual(AA_NORMAL_TEXT);
  });
});
