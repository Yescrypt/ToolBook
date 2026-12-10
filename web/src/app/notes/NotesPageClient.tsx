// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import clsx from 'clsx';
import ReactMarkdown from 'react-markdown';
import {
  GitPullRequest,
  Hash,
  List,
  Network,
  Plus,
  Search,
  StickyNote,
  Trash2,
  X,
} from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import {
  useNotes,
  useNotesGraph,
  useNoteTags,
  useCreateNote,
  useUpdateNote,
  useDeleteNote,
} from '@/hooks/useNotes';
import type { Note } from '@/lib/types';
import { tagDotColor, tagTintStyle } from '@/lib/tagColor';
import { useBleed } from '@/lib/bleed';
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
  const { t, lang } = useI18n();
  const [q, setQ] = useState('');
  const [activeTag, setActiveTag] = useState<string | undefined>(undefined);
  const [draft, setDraft] = useState<Draft | null>(null);
  const originalDraft = useRef<Draft>(EMPTY_DRAFT);
  const [preview, setPreview] = useState(false);
  const [discard, setDiscard] = useState(false);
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

  const {
    data,
    isLoading,
    isError,
    isFetchNextPageError,
    refetch,
    hasNextPage,
    fetchNextPage,
    isFetching,
  } = useNotes({ q, tag: activeTag }, view === 'list');
  const notes = [
    ...new Map(
      data?.pages.flatMap((page) => page.items.map((note) => [note.id, note] as const)),
    ).values(),
  ];
  // Graph view explores the whole web, independent of the list's search/tag
  // filter, so clicking a hub there never shrinks the graph itself.
  const graph = useNotesGraph(view === 'graph');
  const { data: tags } = useNoteTags();
  const create = useCreateNote();
  const update = useUpdateNote();
  const remove = useDeleteNote();

  function openDraft(value: Draft) {
    create.reset();
    update.reset();
    originalDraft.current = value;
    setPreview(false);
    setDraft(value);
  }

  function openCreate() {
    openDraft(EMPTY_DRAFT);
  }

  function openEdit(n: Note) {
    openDraft({ id: n.id, title: n.title, body: n.body, tags: n.tags });
  }

  function requestClose() {
    if (!draft || saving) return;
    const original = originalDraft.current;
    if (
      draft.title !== original.title ||
      draft.body !== original.body ||
      JSON.stringify(draft.tags) !== JSON.stringify(original.tags)
    ) {
      setDiscard(true);
    } else {
      setDraft(null);
    }
  }

  function save() {
    if (saving || !draft || draft.title.trim() === '' || draft.body.trim() === '') return;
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
  const filtered = Boolean(q.trim() || activeTag);
  const total = view === 'graph' ? graph.data?.length : data?.pages[0]?.total;
  const clearFilters = () => {
    setQ('');
    setActiveTag(undefined);
  };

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
          <List size={15} aria-hidden="true" />
          <span className="hidden sm:inline">{t('notes.view_list')}</span>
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
          <Network size={15} aria-hidden="true" />
          <span className="hidden sm:inline">{t('notes.view_graph')}</span>
        </button>
      </div>
      <Button onClick={openCreate}>
        <Plus size={16} aria-hidden="true" />
        {t('notes.new')}
      </Button>
    </div>
  );

  const filters = (
    <div className="flex flex-wrap items-center gap-2.5 rounded-xl border border-border bg-surface/70 p-2.5">
      <div className="relative min-w-0 flex-1 basis-52 lg:max-w-xs">
        <Search
          size={16}
          className="pointer-events-none absolute left-3 top-1/2 z-10 -translate-y-1/2 text-text-muted"
          aria-hidden="true"
        />
        <Input
          value={q}
          onChange={(event) => setQ(event.target.value)}
          placeholder={t('notes.search_placeholder')}
          aria-label={t('notes.search_placeholder')}
          className="h-9 pl-9 pr-9"
        />
        {q && (
          <button
            type="button"
            onClick={() => setQ('')}
            aria-label={t('notes.clear_search')}
            className="absolute inset-y-0 right-1 grid w-8 place-items-center rounded text-text-muted hover:text-text"
          >
            <X size={15} aria-hidden="true" />
          </button>
        )}
      </div>
      {tags && tags.length > 0 && (
        <div
          className="tb-scroll flex min-w-0 basis-full items-center gap-1.5 overflow-x-auto py-0.5 lg:flex-1 lg:basis-48"
          role="group"
          aria-label={t('notes.filter_tags')}
        >
          <button
            type="button"
            aria-pressed={!activeTag}
            onClick={() => setActiveTag(undefined)}
            className={clsx(
              'shrink-0 rounded-full border px-2.5 py-1 text-xs',
              activeTag
                ? 'border-border text-text-muted hover:text-text'
                : 'border-primary/60 bg-primary/15 text-text',
            )}
          >
            {t('notes.all_tags')}
          </button>
          {tags.map((tag) => (
            <button
              key={tag}
              type="button"
              aria-pressed={activeTag === tag}
              onClick={() => setActiveTag(activeTag === tag ? undefined : tag)}
              style={
                activeTag === tag
                  ? { ...tagTintStyle(tag), borderColor: tagDotColor(tag) }
                  : undefined
              }
              className="inline-flex shrink-0 items-center gap-1.5 rounded-full border border-border px-2.5 py-1 text-xs text-text-muted hover:text-text aria-pressed:text-text"
            >
              <span
                className="size-1.5 rounded-full"
                style={{ background: tagDotColor(tag) }}
                aria-hidden="true"
              />
              {tag}
            </button>
          ))}
        </div>
      )}
    </div>
  );

  return (
    <div
      className={
        view === 'graph' ? 'flex min-h-[440px] flex-1 flex-col gap-3 p-3 sm:p-5' : 'space-y-5'
      }
    >
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-text sm:text-3xl">
            {t('nav.notes')}
          </h1>
          <p className="mt-1 text-sm text-text-muted">
            {total === undefined
              ? t('notes.sub')
              : t(filtered && view === 'list' ? 'notes.result_count' : 'notes.count').replace(
                  '{n}',
                  String(total),
                )}
          </p>
        </div>
        {viewActions}
      </header>
      {filters}

      {view === 'graph' && (
        <>
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-text-muted">
            <span className="inline-flex items-center gap-1.5">
              <Hash size={13} aria-hidden="true" />
              {t('notes.field_tags')}
            </span>
            <span className="inline-flex items-center gap-1.5">
              <StickyNote size={13} aria-hidden="true" />
              {t('nav.notes')}
            </span>
            <span className="sm:ml-auto">{t('notes.graph_hint')}</span>
          </div>
          {graph.data && (
            <NotesGraph
              notes={graph.data}
              activeTag={activeTag}
              query={q}
              onToggleTag={(tag) => setActiveTag(activeTag === tag ? undefined : tag)}
              onOpenNote={openEdit}
            />
          )}
          {graph.isLoading && (
            <p role="status" className="m-auto py-12 text-sm text-text-muted">
              {t('notes.loading')}
            </p>
          )}
          {graph.isError && (
            <EmptyState
              title={t('error.load_failed')}
              action={
                <Button variant="secondary" onClick={() => void graph.refetch()}>
                  {t('error.retry')}
                </Button>
              }
            />
          )}
        </>
      )}

      {view === 'list' && isLoading && (
        <div className="grid items-start gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="mb-3 h-36 w-full break-inside-avoid" />
          ))}
        </div>
      )}

      {view === 'list' && isError && !isFetchNextPageError && (
        <EmptyState
          title={t('error.load_failed')}
          action={<Button onClick={() => void refetch()}>{t('error.retry')}</Button>}
        />
      )}

      {view === 'list' && data && notes.length === 0 && (
        <EmptyState
          icon={<StickyNote size={32} />}
          title={t(filtered ? 'notes.no_results' : 'notes.empty_title')}
          description={filtered ? undefined : t('notes.empty_hint')}
          action={
            filtered ? (
              <Button variant="secondary" onClick={clearFilters}>
                {t('notes.clear_filters')}
              </Button>
            ) : (
              <Button onClick={openCreate}>{t('notes.new')}</Button>
            )
          }
        />
      )}

      {view === 'list' && notes.length > 0 && (
        <div className="grid items-start gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {notes.map((n) => (
            <article
              key={n.id}
              style={{
                borderLeftColor:
                  n.tags.length > 0 ? tagDotColor(n.tags[0]!) : 'var(--color-border)',
              }}
              className="group flex min-w-0 flex-col gap-3 rounded-xl border border-border border-l-[3px] bg-surface p-4 shadow-sm transition-[border-color,box-shadow] hover:shadow-lg"
            >
              <div className="flex items-start justify-between gap-2">
                <h3 className="min-w-0 text-base font-semibold text-text">
                  <button
                    type="button"
                    onClick={() => openEdit(n)}
                    title={n.title}
                    className="block max-w-full truncate text-left hover:text-primary"
                  >
                    {n.title}
                  </button>
                </h3>
                <div className="flex shrink-0 gap-1">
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
                    onClick={() => {
                      remove.reset();
                      setToDelete(n);
                    }}
                  >
                    <Trash2 size={14} />
                  </IconButton>
                </div>
              </div>
              <p className="line-clamp-3 min-h-[3.75rem] whitespace-pre-wrap wrap-anywhere text-sm leading-5 text-text-muted">
                {n.body}
              </p>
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
              {n.updated && (
                <time
                  dateTime={n.updated}
                  className="border-t border-border pt-2 text-xs text-text-muted"
                >
                  {new Date(n.updated).toLocaleDateString(lang === 'uz' ? 'uz-Latn-UZ' : 'en', {
                    day: 'numeric',
                    month: 'short',
                    year: 'numeric',
                  })}
                </time>
              )}
            </article>
          ))}
        </div>
      )}

      {view === 'list' && hasNextPage && (
        <Button variant="secondary" disabled={isFetching} onClick={() => void fetchNextPage()}>
          {t(
            isFetchNextPageError ? 'error.retry' : isFetching ? 'notes.loading' : 'notes.load_more',
          )}
        </Button>
      )}

      <Drawer
        open={draft !== null}
        onClose={requestClose}
        title={draft?.id === null ? t('notes.new') : t('notes.edit')}
        side="right"
        widthClassName="w-[680px] max-w-full p-4 sm:p-6"
      >
        {draft && (
          <div
            className="flex h-full min-h-[540px] flex-col gap-4"
            onKeyDown={(event) => {
              if (
                !event.defaultPrevented &&
                event.key === 'Enter' &&
                (event.ctrlKey || event.metaKey)
              ) {
                event.preventDefault();
                save();
              }
            }}
          >
            <header className="flex items-center justify-between gap-3 border-b border-border pb-4">
              <div>
                <h2 className="text-xl font-semibold text-text">
                  {t(draft.id === null ? 'notes.new' : 'notes.edit')}
                </h2>
                <p className="text-xs text-text-muted">{t('notes.local')}</p>
              </div>
              <IconButton
                aria-label={t('notes.share_close')}
                onClick={requestClose}
                disabled={saving}
              >
                <X size={17} aria-hidden="true" />
              </IconButton>
            </header>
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
              <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                {preview ? (
                  <span className="text-sm text-text-muted">{t('notes.field_body')}</span>
                ) : (
                  <label className="text-sm text-text-muted" htmlFor="note-body">
                    {t('notes.field_body')}
                  </label>
                )}
                <Button variant="secondary" size="sm" onClick={() => setPreview(!preview)}>
                  {t(preview ? 'notes.write' : 'notes.preview')}
                </Button>
              </div>
              {preview ? (
                <div className="tb-note-preview tb-scroll min-h-40 flex-1 overflow-auto rounded-lg border border-border bg-surface-2/50 p-4 text-sm text-text">
                  <ReactMarkdown
                    skipHtml
                    components={{
                      img: ({ alt }) => <span>{alt}</span>,
                      a: ({ children }) => (
                        <span className="underline decoration-dotted">{children}</span>
                      ),
                    }}
                  >
                    {draft.body || t('notes.preview_empty')}
                  </ReactMarkdown>
                </div>
              ) : (
                <Textarea
                  id="note-body"
                  value={draft.body}
                  onChange={(e) => setDraft({ ...draft, body: e.target.value })}
                  placeholder={t('notes.body_example')}
                  rows={18}
                  className="min-h-40 flex-1 font-mono text-sm"
                />
              )}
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
            {(create.isError || update.isError) && (
              <p role="alert" className="text-sm text-risk-attack">
                {t('notes.save_failed')}
              </p>
            )}
            <div className="flex justify-end gap-2 border-t border-border pt-4">
              <Button variant="secondary" onClick={requestClose} disabled={saving}>
                {t('notes.cancel')}
              </Button>
              <Button
                onClick={save}
                disabled={saving || draft.title.trim() === '' || draft.body.trim() === ''}
              >
                {t(saving ? 'notes.saving' : 'notes.save')}
              </Button>
            </div>
          </div>
        )}
      </Drawer>

      <Modal open={discard} onClose={() => setDiscard(false)} title={t('notes.discard_title')}>
        <h2 className="text-base font-semibold">{t('notes.discard_title')}</h2>
        <div className="mt-4 flex flex-wrap justify-end gap-2">
          <Button variant="secondary" onClick={() => setDiscard(false)}>
            {t('notes.keep_editing')}
          </Button>
          <Button
            variant="danger"
            onClick={() => {
              setDiscard(false);
              setDraft(null);
            }}
          >
            {t('notes.discard')}
          </Button>
        </div>
      </Modal>

      {toShare !== null && <NoteShareDialog id={toShare} onClose={() => setToShare(null)} />}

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
            {remove.isError && (
              <p role="alert" className="text-sm text-risk-attack">
                {t('notes.delete_failed')}
              </p>
            )}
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
