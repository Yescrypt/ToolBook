// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Translated labels for the fixed backend enums (SPEC §6.2, §6.3, §7.2) —
// these are UI strings, not data, so they live in i18n rather than coming
// from the API.

import type { OS, Risk, Tag, TargetKind } from './types';

export function riskKey(risk: Risk): string {
  return `risk.${risk}`;
}

export function tagKey(tag: Tag): string {
  return `tag.${tag}`;
}

export function osKey(os: OS): string {
  return `os.${os}`;
}

export function targetKey(target: TargetKind): string {
  return `target.${target}`;
}

export function langText(
  text: { uz?: string; en?: string } | undefined,
  lang: 'uz' | 'en',
): string {
  if (!text) return '';
  return text[lang] || text.uz || text.en || '';
}

/** True when the preferred language has no text but the other one does. */
export function needsTranslation(
  text: { uz?: string; en?: string } | undefined,
  lang: 'uz' | 'en',
): boolean {
  if (!text) return false;
  return !text[lang] && !!(text.uz || text.en);
}
