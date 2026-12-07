// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useRef, useState } from 'react';
import clsx from 'clsx';
import { Upload } from 'lucide-react';
import { useI18n } from '@/lib/i18n';

const MAX_BYTES = 5 * 1024 * 1024;

/**
 * Plain textarea with a line-number gutter (kept in sync on scroll), an
 * error-line marker and drag-and-drop file loading — deliberately not a
 * heavy code-editor library (SPEC §14.1.4).
 */
export function JsonEditor({
  value,
  onChange,
  errorLine,
  onError,
}: {
  value: string;
  onChange: (text: string) => void;
  errorLine?: number | null;
  onError: (message: string) => void;
}) {
  const { t } = useI18n();
  const gutterRef = useRef<HTMLDivElement>(null);
  const [dragging, setDragging] = useState(false);
  const lines = Math.max(1, value.split('\n').length);

  async function loadFile(file: File | undefined) {
    if (!file) return;
    if (file.size > MAX_BYTES) {
      onError(t('import.file_too_big'));
      return;
    }
    onChange(await file.text());
  }

  return (
    <div
      onDragOver={(e) => {
        e.preventDefault();
        setDragging(true);
      }}
      onDragLeave={() => setDragging(false)}
      onDrop={(e) => {
        e.preventDefault();
        setDragging(false);
        void loadFile(e.dataTransfer.files[0]);
      }}
      className={clsx(
        'relative flex h-96 overflow-hidden rounded-md border bg-surface-2 font-mono text-sm transition-colors',
        dragging ? 'border-primary' : 'border-border',
      )}
    >
      <div
        ref={gutterRef}
        aria-hidden="true"
        className="select-none overflow-hidden border-r border-border bg-surface px-2 py-3 text-right leading-6 text-text-muted"
      >
        {Array.from({ length: lines }, (_, i) => (
          <div key={i} className={clsx(errorLine === i + 1 && 'font-semibold text-risk-attack')}>
            {i + 1}
          </div>
        ))}
      </div>
      <textarea
        value={value}
        onChange={(e) => onChange(e.target.value)}
        onScroll={(e) => {
          if (gutterRef.current) gutterRef.current.scrollTop = e.currentTarget.scrollTop;
        }}
        placeholder={t('import.editor_placeholder')}
        aria-label={t('import.editor')}
        spellCheck={false}
        autoCapitalize="off"
        autoComplete="off"
        wrap="off"
        className="min-w-0 flex-1 resize-none bg-transparent px-3 py-3 leading-6 text-text outline-none placeholder:text-text-muted"
      />
      {dragging && (
        <div className="pointer-events-none absolute inset-0 flex items-center justify-center gap-2 bg-surface/90 text-primary">
          <Upload size={20} aria-hidden="true" />
          {t('import.drop_here')}
        </div>
      )}
    </div>
  );
}
