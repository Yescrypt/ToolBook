// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, expect, it } from 'vitest';
import type { TargetKind } from '@/lib/types';
import {
  defaultSettings,
  detectTargetKind,
  fillCommand,
  normalizeTargetValue,
  valuesFor,
  validateTargetValue,
} from '@/lib/placeholders';

// Single source of truth shared with internal/placeholder's Go tests
// (SPEC §7.2's own text requires this).
const vectorsPath = path.resolve(__dirname, '../../../internal/placeholder/testdata/vectors.json');
const vectors = JSON.parse(readFileSync(vectorsPath, 'utf8')) as {
  valid: { kind: TargetKind; value: string }[];
  invalid: { kind: TargetKind; value: string; reason: string }[];
  fill: {
    command: string;
    target: { kind: TargetKind; value: string } | null;
    settings: Record<string, string>;
    filled: string;
    unfilled: string[];
  }[];
};

describe('validateTargetValue (mirrors internal/placeholder.Validate)', () => {
  it('accepts every valid vector', () => {
    for (const c of vectors.valid) {
      expect(validateTargetValue(c.kind, c.value), `${c.kind} ${c.value}`).toBeNull();
    }
  });

  it('rejects every invalid vector', () => {
    for (const c of vectors.invalid) {
      expect(
        validateTargetValue(c.kind, c.value),
        `${c.kind} ${c.value}: ${c.reason}`,
      ).not.toBeNull();
    }
  });
});

describe('fillCommand (mirrors internal/placeholder.Fill)', () => {
  it('matches every fill vector', () => {
    for (const c of vectors.fill) {
      const values = valuesFor(c.target, { ...defaultSettings(), ...c.settings });
      const { filled, unfilled } = fillCommand(c.command, values);
      expect(filled, c.command).toBe(c.filled);
      expect(unfilled, c.command).toEqual(c.unfilled);
    }
  });
});

describe('detectTargetKind', () => {
  it.each([
    ['10.0.0.1', 'ip'],
    ['::1', 'ip'],
    ['10.0.0.0/24', 'cidr'],
    ['example.com', 'domain'],
    ['Example.COM.', 'domain'],
    ['api.example.com', 'subdomain'],
    ['https://example.com/login?x=1', 'url'],
    ['  example.org  ', 'domain'],
  ] as const)('%s -> %s', (value, kind) => {
    expect(detectTargetKind(value)).toBe(kind);
  });

  it.each([
    '',
    'not a target',
    'example.com/path',
    'ftp://example.com',
    'example.com; rm',
    '10.0.0.0/99',
  ])('rejects %j', (value) => {
    expect(detectTargetKind(value)).toBeNull();
  });
});

describe('normalizeTargetValue', () => {
  it('lowercases domains, drops the trailing dot and punycodes IDN labels', () => {
    expect(normalizeTargetValue('domain', ' Example.COM. ')).toBe('example.com');
    expect(normalizeTargetValue('domain', 'münchen.example')).toBe('xn--mnchen-3ya.example');
  });
  it('leaves non-domain kinds as trimmed input', () => {
    expect(normalizeTargetValue('url', ' https://Example.com/A ')).toBe('https://Example.com/A');
    expect(normalizeTargetValue('ip', ' 10.0.0.1 ')).toBe('10.0.0.1');
  });
});
