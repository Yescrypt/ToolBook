// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import clsx from 'clsx';
import { Search, StickyNote, Pencil, Trash2 } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import {
  useNotes,
  useNoteTags,
  useCreateNote,
  useUpdateNote,
  useDeleteNote,
} from '@/hooks/useNotes';
import type { Note } from '@/lib/types';
import { PageHeader } from '@/components/ui/PageHeader';
import { Skeleton } from '@/components/ui/Skeleton';
import { EmptyState } from '@/components/ui/EmptyState';
import { Button } from '@/components/ui/Button';
import { IconButton } from '@/components/ui/IconButton';
import { Input } from '@/components/ui/Input';
import { Textarea } from '@/components/ui/Textarea';
import { TagInput } from '@/components/ui/TagInput';
import { TagChip } from '@/components/ui/TagChip';
import { Modal } from '@/components/ui/Modal';

type Draft = { id: number | null; title: string; body: string; tags: string[] };

const EMPTY_DRAFT: Draft = { id: null, title: '', body: '', tags: [] };

export function NotesPageClient() {
  const { t } = useI18n();
  const [q, setQ] = useState('');
  const [activeTag, setActiveTag] = useState<string | undefined>(undefined);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [toDelete, setToDelete] = useState<Note | null>(null);

  const { data, isLoading, isError, refetch } = useNotes({ q, tag: activeTag });
  const { data: tags } = useNoteTags();
  const create = useCreateNote();
  const update = useUpdateNote();
  const remove = useDeleteNote();

  function openCreate() {
    setDraft({ ...EMPTY_DRAFT });
  }
  function openEdit(n: Note) {
    setDraft({ id: n.id, title: n.title, body: n.body, tags: n.tags });
  }

  function save() {
    if (!draft || draft.title.trim() === '' || draft.body.trim() === '') return;
    const input = { title: draft.title.trim(), body: draft.body, tags: draft.tags };
    if (draft.id === null) {
      create.mutate(input, { onSuccess: () => setDraft(null) });
    } else {
      update.mutate({ id: draft.id, input }, { onSuccess: () => setDraft(null) });
    }
  }

  function confirmDelete() {
    if (!toDelete) return;
    remove.mutate(toDelete.id, { onSuccess: () => setToDelete(null) });
  }

  const saving = create.isPending || update.isPending;

  return (
    <div className="space-y-6">
      <PageHeader
        eyebrow={t('sidebar.library')}
        title={t('nav.notes')}
        description={t('notes.sub')}
        actions={<Button onClick={openCreate}>{t('notes.new')}</Button>}
      />

      <div className="flex flex-wrap items-center gap-3 border-b border-border pb-3">
        <div className="relative min-w-56 flex-1 basis-80">
          <Search
            size={16}
            className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-text-muted"
            aria-hidden="true"
          />
          <Input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={t('notes.search_placeholder')}
            aria-label={t('notes.search_placeholder')}
            className="h-9 pl-9"
          />
        </div>
        {tags && tags.length > 0 && (
          <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label={t('notes.filter_tags')}>
            {tags.map((tag) => (
              <button
                key={tag}
                type="button"
                aria-pressed={activeTag === tag}
                onClick={() => setActiveTag(activeTag === tag ? undefined : tag)}
                className={clsx(
                  'rounded-sm px-2 py-1 text-xs',
                  activeTag === tag
                    ? 'bg-primary text-primary-fg'
                    : 'bg-surface-2 text-text-muted hover:text-text',
                )}
              >
                {tag}
              </button>
            ))}
          </div>
        )}
      </div>

      {isLoading && (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-36 w-full" />
          ))}
        </div>
      )}

      {isError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {data && data.items.length === 0 && (
        <EmptyState
          icon={<StickyNote size={32} />}
          title={t('notes.empty_title')}
          description={t('notes.empty_hint')}
          action={<Button onClick={openCreate}>{t('notes.new')}</Button>}
        />
      )}

      {data && data.items.length > 0 && (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {data.items.map((n) => (
            <article
              key={n.id}
              className="flex flex-col gap-2 rounded-lg border border-border bg-surface p-4"
            >
              <div className="flex items-start justify-between gap-2">
                <h3 className="min-w-0 truncate font-medium text-text">{n.title}</h3>
                <div className="flex shrink-0 gap-1">
                  <IconButton aria-label={t('notes.edit')} size="sm" onClick={() => openEdit(n)}>
                    <Pencil size={14} />
                  </IconButton>
                  <IconButton aria-label={t('notes.delete')} size="sm" onClick={() => setToDelete(n)}>
                    <Trash2 size={14} />
                  </IconButton>
                </div>
              </div>
              <pre className="line-clamp-4 flex-1 whitespace-pre-wrap break-words font-mono text-xs text-text-muted">
                {n.body}
              </pre>
              {n.tags.length > 0 && (
                <div className="flex flex-wrap gap-1">
                  {n.tags.map((tag) => (
                    <TagChip key={tag}>{tag}</TagChip>
                  ))}
                </div>
              )}
            </article>
          ))}
        </div>
      )}

      <Modal
        open={draft !== null}
        onClose={() => setDraft(null)}
        title={draft?.id === null ? t('notes.new') : t('notes.edit')}
      >
        {draft && (
          <div className="space-y-4">
            <Input
              autoFocus
              value={draft.title}
              onChange={(e) => setDraft({ ...draft, title: e.target.value })}
              placeholder={t('notes.field_title')}
              aria-label={t('notes.field_title')}
            />
            <Textarea
              value={draft.body}
              onChange={(e) => setDraft({ ...draft, body: e.target.value })}
              placeholder={t('notes.field_body')}
              aria-label={t('notes.field_body')}
              rows={8}
              className="font-mono text-sm"
            />
            <TagInput
              tags={draft.tags}
              onChange={(tags) => setDraft({ ...draft, tags })}
              suggestions={tags ?? []}
              placeholder={t('notes.tags_placeholder')}
            />
            <div className="flex justify-end gap-2">
              <Button variant="secondary" onClick={() => setDraft(null)}>
                {t('notes.cancel')}
              </Button>
              <Button
                onClick={save}
                disabled={saving || draft.title.trim() === '' || draft.body.trim() === ''}
              >
                {t('notes.save')}
              </Button>
            </div>
          </div>
        )}
      </Modal>

      <Modal
        open={toDelete !== null}
        onClose={() => setToDelete(null)}
        title={t('notes.delete_confirm_title')}
      >
        {toDelete && (
          <div className="space-y-4">
            <p className="text-sm text-text-muted">
              {t('notes.delete_confirm_body').replace('{title}', toDelete.title)}
            </p>
            <div className="flex justify-end gap-2">
              <Button variant="secondary" onClick={() => setToDelete(null)}>
                {t('notes.cancel')}
              </Button>
              <Button variant="danger" onClick={confirmDelete} disabled={remove.isPending}>
                {t('notes.delete')}
              </Button>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
}
