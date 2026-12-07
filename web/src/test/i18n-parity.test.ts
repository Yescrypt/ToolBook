// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { describe, expect, it } from 'vitest';
import uz from '@/i18n/uz.json';
import en from '@/i18n/en.json';

// SPEC §11 MUST: uz.json and en.json carry the exact same key set.
describe('i18n key parity', () => {
  it('uz.json has every key en.json has', () => {
    expect(Object.keys(uz).sort()).toEqual(Object.keys(en).sort());
  });

  it('no key has an empty value', () => {
    for (const [dictName, dict] of [
      ['uz', uz],
      ['en', en],
    ] as const) {
      for (const [key, value] of Object.entries(dict)) {
        expect(value.trim(), `${dictName}.${key} is empty`).not.toBe('');
      }
    }
  });
});
