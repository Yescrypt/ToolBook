// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

'use client';

import { useRef, useState } from 'react';
import { useI18n } from '@/lib/i18n';
import { Tabs } from '@/components/ui/Tabs';
import { Input } from '@/components/ui/Input';
import { Button } from '@/components/ui/Button';
import { ToolIcon } from '@/components/ToolIcon';
import { useSearchSimpleIcons, useSetToolIcon, useUploadToolIcon } from '@/hooks/useTools';
import { API_BASE } from '@/lib/api';
import type { Icon } from '@/lib/types';

type Mode = 'letter' | 'simpleicons' | 'upload';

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

function fnv32(s: string): number {
  let hash = 0x811c9dc5;
  for (let i = 0; i < s.length; i++) {
    hash ^= s.charCodeAt(i);
    hash = Math.imul(hash, 0x01000193);
  }
  return hash >>> 0;
}

function initials(name: string): string {
  const words = name.trim().split(/\s+/).filter(Boolean);
  if (words.length >= 2) return (words[0]!.charAt(0) + words[1]!.charAt(0)).toUpperCase();
  return name.slice(0, 2).toUpperCase();
}

/** Client-side-only preview of the letter avatar the server would render —
 * needed because a brand-new tool (create mode) has no slug route to fetch
 * the real `<img>` from yet. Mirrors internal/icons.Letter exactly. */
function LetterPreview({ slug, name, size }: { slug: string; name: string; size: number }) {
  return (
    <span
      aria-hidden="true"
      className="inline-flex shrink-0 items-center justify-center rounded-md font-semibold text-white"
      style={{
        width: size,
        height: size,
        fontSize: size * 0.4,
        backgroundColor: AVATAR_COLORS[fnv32(slug) % 8],
      }}
    >
      {initials(name)}
    </span>
  );
}

export function IconPicker({
  slug,
  name,
  value,
  onChange,
  canUpload,
}: {
  slug: string;
  name: string;
  value: Icon;
  onChange: (icon: Icon) => void;
  /** True once the tool row exists (edit mode): picking letter/simpleicons
   * persists immediately via PATCH, and upload becomes available. In
   * create mode the pick is only staged locally until the form submits. */
  canUpload: boolean;
}) {
  const { t } = useI18n();
  const [mode, setMode] = useState<Mode>(value.type);
  const [query, setQuery] = useState('');
  const { data: results, isLoading: searching } = useSearchSimpleIcons(query);
  const upload = useUploadToolIcon(slug);
  const setIcon = useSetToolIcon(slug);
  const fileRef = useRef<HTMLInputElement>(null);

  function pick(icon: Icon) {
    onChange(icon);
    if (canUpload) setIcon.mutate(icon);
  }

  function handleModeChange(next: string) {
    setMode(next as Mode);
    if (next === 'letter') pick({ type: 'letter' });
  }

  function handleFile(file: File | undefined) {
    if (!file) return;
    upload.mutate(file, { onSuccess: () => onChange({ type: 'upload' }) });
  }

  return (
    <div className="space-y-3">
      <div className="flex items-center gap-3">
        {canUpload ? (
          <ToolIcon slug={slug} name={name} size={48} />
        ) : value.type === 'simpleicons' && value.value ? (
          // eslint-disable-next-line @next/next/no-img-element -- icon bytes come from our own API, not next/image's remote loader
          <img
            src={`${API_BASE}/icons/simpleicons/${encodeURIComponent(value.value)}`}
            alt=""
            width={48}
            height={48}
          />
        ) : (
          <LetterPreview slug={slug || name || 'preview'} name={name} size={48} />
        )}
      </div>

      <Tabs
        items={[
          { id: 'letter', label: t('icon.letter') },
          { id: 'simpleicons', label: t('icon.simpleicons') },
          { id: 'upload', label: t('icon.upload') },
        ]}
        activeId={mode}
        onChange={handleModeChange}
      />

      {mode === 'simpleicons' && (
        <div className="space-y-2">
          <Input
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder={t('icon.search_placeholder')}
            aria-label={t('icon.search_placeholder')}
          />
          {searching && <p className="text-sm text-text-muted">{t('icon.searching')}</p>}
          {results && results.items.length === 0 && (
            <p className="text-sm text-text-muted">{t('icon.no_results')}</p>
          )}
          {results && results.items.length > 0 && (
            <div className="grid grid-cols-6 gap-2 sm:grid-cols-8">
              {results.items.map((iconSlug) => (
                <button
                  key={iconSlug}
                  type="button"
                  title={iconSlug}
                  onClick={() => pick({ type: 'simpleicons', value: iconSlug })}
                  className="flex h-10 w-10 items-center justify-center rounded-md border border-border bg-surface hover:bg-surface-2 aria-pressed:border-primary"
                  aria-pressed={value.type === 'simpleicons' && value.value === iconSlug}
                >
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img
                    src={`${API_BASE}/icons/simpleicons/${encodeURIComponent(iconSlug)}`}
                    alt={iconSlug}
                    width={24}
                    height={24}
                  />
                </button>
              ))}
            </div>
          )}
        </div>
      )}

      {mode === 'upload' && (
        <div>
          {canUpload ? (
            <>
              <Button type="button" variant="secondary" onClick={() => fileRef.current?.click()}>
                {t('icon.choose_file')}
              </Button>
              <input
                ref={fileRef}
                type="file"
                accept="image/png,image/webp,image/svg+xml"
                className="hidden"
                onChange={(e) => handleFile(e.target.files?.[0])}
              />
              <p className="mt-1 text-xs text-text-muted">{t('icon.upload_hint')}</p>
              {upload.isError && (
                <p className="mt-1 text-xs text-risk-attack">{t('error.load_failed')}</p>
              )}
            </>
          ) : (
            <p className="text-sm text-text-muted">{t('icon.upload_requires_saved_tool')}</p>
          )}
        </div>
      )}
    </div>
  );
}
