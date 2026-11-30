// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026 outis (Yescrypt). MIT License.

import clsx from 'clsx';

const AVATAR_CLASSES = [
  'bg-avatar-1',
  'bg-avatar-2',
  'bg-avatar-3',
  'bg-avatar-4',
  'bg-avatar-5',
  'bg-avatar-6',
  'bg-avatar-7',
  'bg-avatar-8',
];

function fnv32(str: string): number {
  let hash = 0x811c9dc5;
  for (let i = 0; i < str.length; i++) {
    hash ^= str.charCodeAt(i);
    hash = Math.imul(hash, 0x01000193);
  }
  return hash >>> 0;
}

function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  if (words.length >= 2) return (words[0]!.charAt(0) + words[1]!.charAt(0)).toUpperCase();
  return name.slice(0, 2).toUpperCase();
}

// shortcut: letter-avatar only (SPEC §10.6 priority 3) — upload and Simple
// Icons rendering need the GET /tools/{slug}/icon endpoint, built alongside
// IconPicker in P5. Upgrade this to an <img> once that lands.
export function ToolIcon({
  slug,
  name,
  size = 40,
  className,
}: {
  slug: string;
  name: string;
  size?: number;
  className?: string;
}) {
  const colorClass = AVATAR_CLASSES[fnv32(slug) % AVATAR_CLASSES.length];
  return (
    <span
      aria-hidden="true"
      className={clsx(
        'inline-flex shrink-0 items-center justify-center rounded-full font-semibold text-avatar-fg',
        colorClass,
        className,
      )}
      style={{ width: size, height: size, fontSize: size * 0.4 }}
    >
      {initials(name)}
    </span>
  );
}
