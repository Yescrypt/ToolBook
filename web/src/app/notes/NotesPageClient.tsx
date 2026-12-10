// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useState } from 'react';
import clsx from 'clsx';
import { GitPullRequest, List, Network, Search, StickyNote, Pencil, Trash2 } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import {
  useNotes,
  useNoteTags,
  useCreateNote,
  useUpdateNote,
  useDeleteNote,
} from '@/hooks/useNotes';
import type { Note } from '@/lib/types';
import { tagDotColor, tagTintStyle } from '@/lib/tagColor';
import { useBleed } from '@/lib/bleed';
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
import { Drawer } from '@/components/ui/Drawer';
import { NotesGraph } from './NotesGraph';
import { NoteShareDialog } from './NoteShareDialog';

type Draft = { id: number | null; title: string; body: string; tags: string[] };
type ViewMode = 'list' | 'graph';

const EMPTY_DRAFT: Draft = { id: null, title: '', body: '', tags: [] };
const VIEW_STORAGE_KEY = 'toolbook.notes_view';

export function NotesPageClient() {
  const { t } = useI18n();
  const [q, setQ] = useState('');
  const [activeTag, setActiveTag] = useState<string | undefined>(undefined);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [toDelete, setToDelete] = useState<Note | null>(null);
  const [toShare, setToShare] = useState<number | null>(null);
  const [view, setView] = useState<ViewMode>('list');

  // Reads after mount, deliberately: unknown at prerender time (SPEC's
  // localStorage-after-mount convention, same as lib/i18n.ts).
  useEffect(() => {
    const stored = window.localStorage.getItem(VIEW_STORAGE_KEY);
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (stored === 'graph') setView('graph');
  }, []);
  function changeView(next: ViewMode) {
    setView(next);
    window.localStorage.setItem(VIEW_STORAGE_KEY, next);
  }

  const { data, isLoading, isError, refetch } = useNotes({ q, tag: activeTag });
  // Graph view explores the whole web, independent of the list's search/tag
  // filter, so clicking a hub there never shrinks the graph itself.
  const { data: allNotes } = useNotes({});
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

  // Graph mode runs edge-to-edge like the tool map, filling the viewport
  // instead of sitting in a small fixed-height box with empty canvas it
  // can't grow into.
  useBleed(view === 'graph');

  const viewActions = (
    <div className="flex items-center gap-2">
      <div className="inline-flex rounded-md border border-border bg-surface/80 p-0.5 text-sm backdrop-blur-md">
        <button
          type="button"
          aria-pressed={view === 'list'}
          onClick={() => changeView('list')}
          title={t('notes.view_list')}
          aria-label={t('notes.view_list')}
          className={clsx(
            'inline-flex items-center gap-1.5 rounded-sm px-2 py-1',
            view === 'list' ? 'bg-primary text-primary-fg' : 'text-text-muted hover:text-text',
          )}
        >
          <List size={14} aria-hidden="true" />
        </button>
        <button
          type="button"
          aria-pressed={view === 'graph'}
          onClick={() => changeView('graph')}
          title={t('notes.view_graph')}
          aria-label={t('notes.view_graph')}
          className={clsx(
            'inline-flex items-center gap-1.5 rounded-sm px-2 py-1',
            view === 'graph' ? 'bg-primary text-primary-fg' : 'text-text-muted hover:text-text',
          )}
        >
          <Network size={14} aria-hidden="true" />
        </button>
      </div>
      <Button onClick={openCreate}>{t('notes.new')}</Button>
    </div>
  );

  return (
    <div className={view === 'graph' ? 'relative min-h-[420px] flex-1' : 'space-y-6'}>
      {view === 'graph' && (
        <>
          <NotesGraph
            notes={allNotes?.items ?? []}
            activeTag={activeTag}
            query={q}
            onToggleTag={(tag) => setActiveTag(activeTag === tag ? undefined : tag)}
            onOpenNote={openEdit}
          />
          {/* Same floating-card header as the tool map, so the canvas runs
              all the way to the top bar instead of starting below a page header. */}
          <div className="pointer-events-none absolute left-3 right-3 top-3 z-20 flex flex-wrap items-start gap-3">
            <div className="pointer-events-auto min-w-0 rounded-xl border border-border bg-surface/80 px-3 py-2 backdrop-blur-md">
              <h1 className="text-base font-semibold leading-tight">{t('nav.notes')}</h1>
              <p className="max-w-md text-xs text-text-muted">{t('notes.graph_hint')}</p>
            </div>
            <div className="pointer-events-auto relative ml-auto w-full max-w-xs">
              <Search
                size={14}
                className="pointer-events-none absolute left-2.5 top-1/2 z-10 -translate-y-1/2 text-text-muted"
                aria-hidden="true"
              />
              <Input
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder={t('notes.search_placeholder')}
                aria-label={t('notes.search_placeholder')}
                className="h-9 bg-surface/80 pl-8 backdrop-blur-md"
              />
            </div>
            <div className="pointer-events-auto">{viewActions}</div>
          </div>
        </>
      )}

      {view === 'list' && (
        <div className="space-y-6">
          <PageHeader
            eyebrow={t('sidebar.library')}
            title={t('nav.notes')}
            description={t('notes.sub')}
            actions={viewActions}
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
              <div
                className="flex flex-wrap items-center gap-1.5"
                role="group"
                aria-label={t('notes.filter_tags')}
              >
                {tags.map((tag) => (
                  <button
                    key={tag}
                    type="button"
                    aria-pressed={activeTag === tag}
                    onClick={() => setActiveTag(activeTag === tag ? undefined : tag)}
                    className={clsx(
                      'inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs',
                      activeTag === tag
                        ? 'bg-primary text-primary-fg'
                        : 'bg-surface-2 text-text-muted hover:text-text',
                    )}
                  >
                    <span
                      className="h-1.5 w-1.5 shrink-0 rounded-full"
                      style={{
                        backgroundColor: activeTag === tag ? 'currentColor' : tagDotColor(tag),
                      }}
                      aria-hidden="true"
                    />
                    {tag}
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>
      )}

      {view === 'list' && isLoading && (
        <div className="columns-1 gap-3 sm:columns-2 lg:columns-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="mb-3 h-36 w-full break-inside-avoid" />
          ))}
        </div>
      )}

      {view === 'list' && isError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {view === 'list' && data && data.items.length === 0 && (
        <EmptyState
          icon={<StickyNote size={32} />}
          title={t('notes.empty_title')}
          description={t('notes.empty_hint')}
          action={<Button onClick={openCreate}>{t('notes.new')}</Button>}
        />
      )}

      {view === 'list' && data && data.items.length > 0 && (
        <div className="columns-1 gap-3 sm:columns-2 lg:columns-3">
          {data.items.map((n) => (
            <article
              key={n.id}
              style={{
                borderLeftColor:
                  n.tags.length > 0 ? tagDotColor(n.tags[0]!) : 'var(--color-border)',
              }}
              className="group mb-3 flex break-inside-avoid flex-col gap-2 rounded-xl border border-border border-l-[3px] bg-surface p-4 shadow-sm transition-[transform,box-shadow,border-color] duration-200 hover:-translate-y-0.5 hover:shadow-lg"
            >
              <div className="flex items-start justify-between gap-2">
                <h3 className="min-w-0 truncate font-medium text-text">{n.title}</h3>
                <div className="flex shrink-0 gap-1 transition-opacity sm:opacity-0 sm:group-hover:opacity-100 sm:group-focus-within:opacity-100">
                  <IconButton aria-label={t('notes.edit')} size="sm" onClick={() => openEdit(n)}>
                    <Pencil size={14} />
                  </IconButton>
                  <IconButton
                    aria-label={t('notes.share')}
                    size="sm"
                    onClick={() => setToShare(n.id)}
                  >
                    <GitPullRequest size={14} aria-hidden="true" />
                  </IconButton>
                  <IconButton
                    aria-label={t('notes.delete')}
                    size="sm"
                    onClick={() => setToDelete(n)}
                  >
                    <Trash2 size={14} />
                  </IconButton>
                </div>
              </div>
              <pre className="line-clamp-5 flex-1 whitespace-pre-wrap break-words rounded-lg bg-surface-2/60 px-3 py-2 font-mono text-xs text-text-muted">
                {n.body}
              </pre>
              {n.tags.length > 0 && (
                <div className="flex flex-wrap gap-1">
                  {n.tags.map((tag) => (
                    <TagChip key={tag} style={tagTintStyle(tag)} className="gap-1.5 rounded-full">
                      <span
                        className="h-1.5 w-1.5 shrink-0 rounded-full"
                        style={{ backgroundColor: tagDotColor(tag) }}
                        aria-hidden="true"
                      />
                      {tag}
                    </TagChip>
                  ))}
                </div>
              )}
            </article>
          ))}
        </div>
      )}

      <Drawer
        open={draft !== null}
        onClose={() => setDraft(null)}
        title={draft?.id === null ? t('notes.new') : t('notes.edit')}
        side="right"
        widthClassName="w-[600px] max-w-[85vw] p-6"
      >
        {draft && (
          <div className="flex h-full flex-col gap-4">
            <h2 className="text-lg font-semibold text-text">
              {draft.id === null ? t('notes.new') : t('notes.edit')}
            </h2>
            <div>
              <label className="mb-1 block text-sm text-text-muted" htmlFor="note-title">
                {t('notes.field_title')}
              </label>
              <Input
                id="note-title"
                autoFocus
                value={draft.title}
                onChange={(e) => setDraft({ ...draft, title: e.target.value })}
                placeholder={t('notes.title_example')}
                className="h-11 text-base"
              />
              <p className="mt-1 text-xs text-text-muted">{t('notes.title_caption')}</p>
            </div>
            <div className="flex min-h-0 flex-1 flex-col">
              <label className="mb-1 block text-sm text-text-muted" htmlFor="note-body">
                {t('notes.field_body')}
              </label>
              <Textarea
                id="note-body"
                value={draft.body}
                onChange={(e) => setDraft({ ...draft, body: e.target.value })}
                placeholder={t('notes.body_example')}
                rows={18}
                className="flex-1 font-mono text-sm"
              />
              <p className="mt-1 text-xs text-text-muted">{t('notes.body_caption')}</p>
            </div>
            <div>
              <p className="mb-1 text-sm text-text-muted">{t('notes.field_tags')}</p>
              <TagInput
                tags={draft.tags}
                onChange={(tags) => setDraft({ ...draft, tags })}
                suggestions={tags ?? []}
                placeholder={t('notes.tags_placeholder')}
              />
              <p className="mt-1 text-xs text-text-muted">{t('notes.tags_caption')}</p>
            </div>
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
      </Drawer>

      {toShare !== null && (
        <NoteShareDialog id={toShare} onClose={() => setToShare(null)} />
      )}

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
