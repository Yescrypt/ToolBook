// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

// Mirrors internal/placeholder/placeholder.go exactly (SPEC §7). Both sides'
// tests read internal/placeholder/testdata/vectors.json — keep this file in
// lockstep with the Go package whenever one of them changes.

import type { PlaceholderDefaults, Target, TargetKind } from './types';

export type PlaceholderName =
  | 'IP'
  | 'CIDR'
  | 'DOMAIN'
  | 'SUBDOMAIN'
  | 'URL'
  | 'FILE'
  | 'PORT'
  | 'PORTS'
  | 'WORDLIST'
  | 'OUTPUT'
  | 'LHOST'
  | 'LPORT'
  | 'USER'
  | 'USERLIST'
  | 'PASSLIST'
  | 'THREADS'
  | 'MAC'
  | 'IFACE'
  | 'HOST'
  | 'EMAIL'
  | 'HASH'
  | 'PASSWORD'
  | 'TAG';

const TOKEN_RE = /\{\{([A-Z_]+)\}\}/g;

export function defaultSettings(): PlaceholderDefaults {
  return {
    port: '80',
    ports: '1-1000',
    wordlist: '/usr/share/seclists/Discovery/Web-Content/common.txt',
    output: 'out',
    threads: '50',
  };
}

// valuesFor builds the substitution map for the active target plus settings
// defaults (SPEC §7.1, §7.3). target may be null (no active target).
export function valuesFor(
  target: Pick<Target, 'kind' | 'value'> | null,
  d: PlaceholderDefaults,
): Partial<Record<PlaceholderName, string>> {
  const v: Partial<Record<PlaceholderName, string>> = {
    PORT: d.port,
    PORTS: d.ports,
    WORDLIST: d.wordlist,
    OUTPUT: d.output,
    LHOST: d.lhost,
    LPORT: d.lport,
    USER: d.user,
    USERLIST: d.userlist,
    PASSLIST: d.passlist,
    THREADS: d.threads,
  };
  if (!target || !target.value) return v;
  switch (target.kind) {
    case 'ip':
      v.IP = target.value;
      break;
    case 'cidr':
      v.CIDR = target.value;
      break;
    case 'domain':
      v.DOMAIN = target.value;
      v.URL = `https://${target.value}`;
      break;
    case 'subdomain':
      // SPEC §7.3: a subdomain target also fills {{DOMAIN}}; not vice versa.
      v.SUBDOMAIN = target.value;
      v.DOMAIN = target.value;
      v.URL = `https://${target.value}`;
      break;
    case 'url':
      v.URL = target.value;
      break;
    case 'file':
      v.FILE = target.value;
      break;
  }
  return v;
}

export interface FillResult {
  filled: string;
  unfilled: PlaceholderName[];
}

// fillCommand substitutes every recognized `{{NAME}}` token and reports the
// distinct unfilled names in first-seen order (SPEC §7.3, §9.4).
export function fillCommand(
  command: string,
  values: Partial<Record<PlaceholderName, string>>,
): FillResult {
  const seen = new Set<PlaceholderName>();
  const unfilled: PlaceholderName[] = [];
  const filled = command.replace(TOKEN_RE, (match, name: PlaceholderName) => {
    const v = values[name];
    if (v) return v;
    if (!seen.has(name)) {
      seen.add(name);
      unfilled.push(name);
    }
    return match;
  });
  return { filled, unfilled };
}

export type CommandSegment =
  | { kind: 'text'; text: string }
  | { kind: 'placeholder'; name: PlaceholderName; filled: boolean; text: string };

// splitCommand breaks a command into literal-text and placeholder segments
// for highlighting (SPEC §7.3: filled → secondary color, unfilled → primary
// with a dashed underline).
export function splitCommand(
  command: string,
  values: Partial<Record<PlaceholderName, string>>,
): CommandSegment[] {
  const segments: CommandSegment[] = [];
  let last = 0;
  for (const m of command.matchAll(TOKEN_RE)) {
    const name = m[1] as PlaceholderName;
    const start = m.index ?? 0;
    if (start > last) segments.push({ kind: 'text', text: command.slice(last, start) });
    const value = values[name];
    segments.push({ kind: 'placeholder', name, filled: !!value, text: value || m[0] });
    last = start + m[0].length;
  }
  if (last < command.length) segments.push({ kind: 'text', text: command.slice(last) });
  return segments;
}

const BASE_FORBIDDEN = ' ;|&$`()<>\\\'"*?!{}[]#';
const SETTINGS_FORBIDDEN = ' ;|&$`()<>\'"*?!{}[]#';
const URL_FORBIDDEN_RE = /[\s"'`<>]/;
const DOMAIN_RE = /^([a-z0-9](-?[a-z0-9])*\.)+[a-z]{2,63}$/;

function hasControlChar(s: string): boolean {
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c < 0x20 || c === 0x7f) return true;
  }
  return false;
}

function containsAny(s: string, chars: string): boolean {
  for (const ch of chars) if (s.includes(ch)) return true;
  return false;
}

function validIP(s: string): boolean {
  if (s.includes('%')) return false; // zone suffix forbidden (SPEC §7.2)
  return isValidIPv4(s) || isValidIPv6(s);
}

function isValidIPv4(s: string): boolean {
  const parts = s.split('.');
  if (parts.length !== 4) return false;
  return parts.every((p) => /^\d{1,3}$/.test(p) && Number(p) <= 255 && (p === '0' || p[0] !== '0'));
}

function isValidIPv6(s: string): boolean {
  // Delegates to the platform's own parser rather than reimplementing RFC 4291.
  try {
    return !!new URL(`http://[${s}]`);
  } catch {
    return false;
  }
}

function validCIDR(s: string): boolean {
  const [addr, len] = s.split('/');
  if (!addr || len === undefined || !/^\d{1,3}$/.test(len)) return false;
  const n = Number(len);
  if (isValidIPv4(addr)) return n <= 32;
  if (isValidIPv6(addr)) return n <= 128;
  return false;
}

// toASCIIDomain is a minimal ASCII-only path plus RFC 3492 punycode for
// non-ASCII labels — enough to mirror golang.org/x/net/idna's ToASCII for
// the common case without a new dependency. The server remains the
// authoritative validator (internal/placeholder.Validate).
export function toASCIIDomain(input: string): string {
  const lower = input.trim().toLowerCase();
  return lower
    .split('.')
    .map((label) => (/^[\x00-\x7f]*$/.test(label) ? label : `xn--${punyEncode(label)}`))
    .join('.');
}

function validDomain(ascii: string): boolean {
  return ascii.length >= 1 && ascii.length <= 253 && DOMAIN_RE.test(ascii);
}

function validSubdomain(ascii: string): boolean {
  return validDomain(ascii) && ascii.split('.').length >= 3;
}

function validURL(s: string): boolean {
  if (URL_FORBIDDEN_RE.test(s)) return false;
  let u: URL;
  try {
    u = new URL(s);
  } catch {
    return false;
  }
  if (u.protocol !== 'http:' && u.protocol !== 'https:') return false;
  if (u.username || u.password) return false;
  return u.hostname !== '';
}

export type TargetError =
  'empty' | 'control' | 'forbidden' | 'ip' | 'cidr' | 'domain' | 'subdomain' | 'url' | 'kind';

// validateTargetValue mirrors internal/placeholder.Validate (SPEC §7.2):
// the shared shell-injection character set plus per-kind format rules.
// It returns a short error code (the UI translates it via target.err.*).
export function validateTargetValue(kind: TargetKind, value: string): TargetError | null {
  if (!value) return 'empty';
  if (hasControlChar(value)) return 'control';
  if (kind === 'url') {
    return validURL(value) ? null : 'url';
  }
  if (containsAny(value, BASE_FORBIDDEN)) return 'forbidden';
  switch (kind) {
    case 'ip':
      return validIP(value) ? null : 'ip';
    case 'cidr':
      return validCIDR(value) ? null : 'cidr';
    case 'domain':
      return validDomain(toASCIIDomain(value)) ? null : 'domain';
    case 'subdomain':
      return validSubdomain(toASCIIDomain(value)) ? null : 'subdomain';
    default:
      return 'kind';
  }
}

function stripTrailingDot(s: string): string {
  return s.endsWith('.') ? s.slice(0, -1) : s;
}

/**
 * Guesses what kind of target a pasted value is, so the user doesn't have
 * to pick "domain" before typing a domain. Returns null when nothing fits.
 */
export function detectTargetKind(raw: string): Exclude<TargetKind, 'file'> | null {
  const v = raw.trim();
  if (!v) return null;
  if (/^https?:\/\//i.test(v)) return validURL(v) ? 'url' : null;
  if (v.includes('/')) return validCIDR(v) ? 'cidr' : null;
  if (validIP(v)) return 'ip';
  const ascii = toASCIIDomain(stripTrailingDot(v));
  if (validSubdomain(ascii)) return 'subdomain';
  if (validDomain(ascii)) return 'domain';
  return null;
}

/**
 * Canonical stored form: trimmed; domains lowercased, trailing dot dropped
 * and IDN labels punycoded, so the value pasted into a shell command is
 * plain ASCII.
 */
export function normalizeTargetValue(kind: TargetKind, raw: string): string {
  const v = raw.trim();
  if (kind === 'domain' || kind === 'subdomain') return toASCIIDomain(stripTrailingDot(v));
  return v;
}

// validateSetting mirrors internal/placeholder.ValidateSetting: the looser
// settings character rule (backslash allowed for Windows paths).
export function validateSetting(value: string): string | null {
  if (hasControlChar(value) || containsAny(value, SETTINGS_FORBIDDEN)) {
    return 'value contains a forbidden character';
  }
  return null;
}

// --- RFC 3492 punycode encoder (public-domain algorithm; no dependency) ---

const PUNY_BASE = 36;
const PUNY_T_MIN = 1;
const PUNY_T_MAX = 26;
const PUNY_SKEW = 38;
const PUNY_DAMP = 700;
const PUNY_INITIAL_BIAS = 72;
const PUNY_INITIAL_N = 128;

function punyAdapt(delta: number, numPoints: number, firstTime: boolean): number {
  let d = firstTime ? Math.floor(delta / PUNY_DAMP) : delta >> 1;
  d += Math.floor(d / numPoints);
  let k = 0;
  while (d > ((PUNY_BASE - PUNY_T_MIN) * PUNY_T_MAX) >> 1) {
    d = Math.floor(d / (PUNY_BASE - PUNY_T_MIN));
    k += PUNY_BASE;
  }
  return k + Math.floor(((PUNY_BASE - PUNY_T_MIN + 1) * d) / (d + PUNY_SKEW));
}

function punyEncodeDigit(d: number): string {
  return String.fromCharCode(d + 22 + (d < 26 ? 75 : 0));
}

function punyEncode(input: string): string {
  const cps = Array.from(input).map((c) => c.codePointAt(0) as number);
  let n = PUNY_INITIAL_N;
  let delta = 0;
  let bias = PUNY_INITIAL_BIAS;
  const basic = cps.filter((c) => c < 0x80);
  let output = basic.map((c) => String.fromCodePoint(c)).join('');
  const b = basic.length;
  let handled = b;
  if (b > 0) output += '-';
  while (handled < cps.length) {
    let m = Infinity;
    for (const c of cps) if (c >= n && c < m) m = c;
    delta += (m - n) * (handled + 1);
    n = m;
    for (const c of cps) {
      if (c < n) delta++;
      if (c === n) {
        let q = delta;
        for (let k = PUNY_BASE; ; k += PUNY_BASE) {
          const t = k <= bias ? PUNY_T_MIN : k >= bias + PUNY_T_MAX ? PUNY_T_MAX : k - bias;
          if (q < t) break;
          output += punyEncodeDigit(t + ((q - t) % (PUNY_BASE - t)));
          q = Math.floor((q - t) / (PUNY_BASE - t));
        }
        output += punyEncodeDigit(q);
        bias = punyAdapt(delta, handled + 1, handled === b);
        delta = 0;
        handled++;
      }
    }
    delta++;
    n++;
  }
  return output;
}
