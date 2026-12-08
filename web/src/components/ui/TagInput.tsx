// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useId, useState } from 'react';
import type { KeyboardEvent } from 'react';
import { X } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { tagDotColor, tagTintStyle } from '@/lib/tagColor';

/**
 * Free-form, creatable tag editor: type a previously used tag or a brand
 * new one, Enter/comma commits it as a chip. Unlike CheckboxChip (a fixed,
 * known set) the tag vocabulary here only ever grows from what users type.
 */
export function TagInput({
  tags,
  onChange,
  suggestions = [],
  placeholder,
}: {
  tags: string[];
  onChange: (tags: string[]) => void;
  suggestions?: string[];
  placeholder?: string;
}) {
  const { t } = useI18n();
  const [draft, setDraft] = useState('');
  const listId = useId();

  function commit(raw: string) {
    const tag = raw.trim();
    if (tag === '' || tags.includes(tag)) {
      setDraft('');
      return;
    }
    onChange([...tags, tag]);
    setDraft('');
  }

  function handleKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault();
      commit(draft);
    } else if (e.key === 'Backspace' && draft === '' && tags.length > 0) {
      onChange(tags.slice(0, -1));
    }
  }

  return (
    <div className="flex flex-wrap items-center gap-1.5 rounded-lg border border-border bg-surface px-2 py-1.5 transition-colors duration-150 focus-within:border-primary/70">
      {tags.map((tag) => (
        <span
          key={tag}
          style={tagTintStyle(tag)}
          className="tb-tag-chip inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs text-text"
        >
          <span
            className="h-1.5 w-1.5 shrink-0 rounded-full"
            style={{ backgroundColor: tagDotColor(tag) }}
            aria-hidden="true"
          />
          {tag}
          <button
            type="button"
            aria-label={t('notes.tag_remove').replace('{tag}', tag)}
            onClick={() => onChange(tags.filter((x) => x !== tag))}
            className="text-text-muted hover:text-text"
          >
            <X size={12} />
          </button>
        </span>
      ))}
      <input
        list={listId}
        value={draft}
        onChange={(e) => setDraft(e.target.value)}
        onKeyDown={handleKeyDown}
        onBlur={() => commit(draft)}
        placeholder={tags.length === 0 ? placeholder : undefined}
        aria-label={placeholder}
        className="min-w-24 flex-1 bg-transparent py-1 text-sm text-text placeholder:text-text-muted focus:outline-none"
      />
      <datalist id={listId}>
        {suggestions
          .filter((s) => !tags.includes(s))
          .map((s) => (
            <option key={s} value={s} />
          ))}
      </datalist>
    </div>
  );
}
