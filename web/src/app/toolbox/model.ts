// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import type { ToolListItem } from '@/lib/types';

export const statuses = ['found', 'package', 'missing', 'unsupported', 'unavailable'] as const;
export type Status = (typeof statuses)[number];
export type Detection = { status: Status; binary?: string; version?: string };
export type Inventory = {
  os: string;
  arch: string;
  scanned_at: string;
  container: boolean;
  tools: Record<string, Detection>;
};
export type Device = { id: string; name: string; inventory: Inventory };
export type Collection = { id: string; name: string; slugs: string[] };
export type Search = { id: string; name: string; query: string; section: string };
export const requirementStatuses = ['pending', 'pass', 'fail', 'na'] as const;
export type Requirement = {
  id: string;
  description: string;
  status: (typeof requirementStatuses)[number];
  evidence: string;
};
export type Project = Collection & {
  task: keyof typeof tasks | '';
  os: string;
  availability: string;
  requirements: Requirement[];
};
export type Preferences = {
  projects: Project[];
  collections: Collection[];
  searches: Search[];
  watch: string[];
  versions: Record<string, string>;
  devices: Device[];
};
export type AppPreferences = {
  revision: string;
  data: Partial<{ [K in keyof Preferences]: Preferences[K] | null }>;
};
export type SavePreferences = (next: Partial<Preferences>) => Promise<boolean>;
export type ToolIndex = ReadonlyMap<string, ToolListItem>;

export const emptyPreferences: Preferences = {
  projects: [],
  collections: [],
  searches: [],
  watch: [],
  versions: {},
  devices: [],
};

export const tasks = {
  files: ['clamav', 'imhex', 'osquery'],
  dependencies: ['syft', 'grype', 'osv-scanner'],
  code: ['shellcheck', 'semgrep', 'checkov'],
  images: ['skopeo', 'trivy', 'syft'],
  logs: ['chainsaw', 'hayabusa', 'osquery'],
  backups: ['rsync', 'rclone'],
} as const;

const minimums = new Map<string, { version: string; feature: string; source: string }>(
  Object.entries({
    imhex: {
      version: '1.38.1',
      feature: '--file-info',
      source: 'https://github.com/WerWolv/ImHex/releases/tag/v1.38.1',
    },
    'osv-scanner': {
      version: '2.0.0',
      feature: 'scan source',
      source: 'https://google.github.io/osv-scanner/migration-guide.html',
    },
    shellcheck: {
      version: '0.7.0',
      feature: '--source-path',
      source: 'https://github.com/koalaman/shellcheck/blob/master/CHANGELOG.md#v070---2019-07-28',
    },
  }),
);

export function minimumFor(slug: string) {
  return minimums.get(slug);
}

export function compareVersion(value: string, minimum: string): number | undefined {
  // Accept plain upstream versions and prereleases. Avoid guessing how a
  // downstream package's epoch, revision or rolling tag relates to upstream.
  const match = /^v?(\d+)\.(\d+)\.(\d+)(-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$/.exec(value);
  if (!match) return undefined;
  const required = minimum.split('.');
  const difference =
    Number(match[1]) - Number(required[0]) ||
    Number(match[2]) - Number(required[1]) ||
    Number(match[3]) - Number(required[2]);
  return difference || (match[4] ? -1 : 0);
}

export function toolHref(slug: string) {
  return `/tool/?slug=${encodeURIComponent(slug)}`;
}

export function safeWebUrl(value?: string): string | undefined {
  if (!value) return undefined;
  try {
    const url = new URL(value);
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password)
      return undefined;
    return url.href;
  } catch {
    return undefined;
  }
}

export function githubRepo(value?: string): string | undefined {
  const source = safeWebUrl(value);
  if (!source) return undefined;
  const url = new URL(source);
  const match = /^\/([a-z\d_.-]+)\/([a-z\d_.-]+)\/?$/i.exec(url.pathname);
  if (url.origin !== 'https://github.com' || !match?.[1] || !match[2]) return undefined;
  return `${url.origin}/${match[1]}/${match[2].replace(/\.git$/, '')}`;
}

export function platform(os: string) {
  return os === 'darwin' || os === 'macos'
    ? 'macOS'
    : os === 'windows'
      ? 'Windows'
      : os === 'linux'
        ? 'Linux'
        : os;
}
