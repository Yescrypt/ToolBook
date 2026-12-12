// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import type { PDFDocumentLoadingTask, PDFDocumentProxy } from 'pdfjs-dist';
import Link from 'next/link';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeft,
  ChevronLeft,
  ChevronRight,
  Download,
  ExternalLink,
  Info,
  Minus,
  NotebookPen,
  Pencil,
  Plus,
  Trash2,
  Type,
  X,
} from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Modal } from '@/components/ui/Modal';
import { Textarea } from '@/components/ui/Textarea';
import { apiDelete, apiGet, apiPatch, apiPost } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { bookColors, bookLinkStyle, pdfHref } from './model';
import type { Book, BookAnnotation, BookColor, NoteStyle, SelectionDraft } from './model';
import { PdfPage } from './PdfPage';

type Editor = { selection: SelectionDraft } | { annotation: BookAnnotation };

function AnnotationEditor({
  editor,
  pending,
  error,
  close,
  save,
}: {
  editor: Editor;
  pending: boolean;
  error: boolean;
  close: () => void;
  save: (style: NoteStyle) => void;
}) {
  const { t } = useI18n();
  const existing = 'annotation' in editor ? editor.annotation : undefined;
  const [color, setColor] = useState<BookColor>(existing?.color ?? 'amber');
  const quote = 'selection' in editor ? editor.selection.quote : editor.annotation.quote;

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const note = String(new FormData(event.currentTarget).get('note') ?? '').trim();
    save({ color, note });
  }

  return (
    <Modal
      open
      title={t(existing ? 'books.edit_note' : 'books.add_note')}
      onClose={close}
      closable={!pending}
    >
      <form className="space-y-4" onSubmit={submit}>
        <blockquote
          className="max-h-32 overflow-auto whitespace-pre-wrap rounded-lg border-l-4 bg-surface-2 p-3 text-sm"
          style={{ borderColor: bookColors[color] }}
        >
          {quote}
        </blockquote>
        <fieldset className="flex gap-3">
          <legend className="mb-2 text-sm text-text-muted">{t('books.highlight_color')}</legend>
          {(Object.keys(bookColors) as BookColor[]).map((item) => (
            <label key={item} className="cursor-pointer">
              <input
                className="peer sr-only"
                type="radio"
                name="color"
                value={item}
                checked={item === color}
                onChange={() => setColor(item)}
              />
              <span
                className="block size-8 rounded-full border-2 border-surface ring-offset-2 ring-offset-surface peer-checked:ring-2 peer-focus-visible:ring-2"
                style={{ backgroundColor: bookColors[item] }}
              />
              <span className="sr-only">{t(`books.color_${item}`)}</span>
            </label>
          ))}
        </fieldset>
        <label className="block space-y-2">
          <span className="text-sm">{t('books.note')}</span>
          <Textarea name="note" rows={4} maxLength={2000} defaultValue={existing?.note} />
        </label>
        {error && (
          <p role="alert" className="text-sm text-risk-attack">
            {t('books.note_error')}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={close} disabled={pending}>
            {t('books.cancel')}
          </Button>
          <Button type="submit" disabled={pending}>
            {t('books.save')}
          </Button>
        </div>
      </form>
    </Modal>
  );
}

export function BookReader({ book, backHref }: { book: Book; backHref: string }) {
  const { t } = useI18n();
  const client = useQueryClient();
  const [document, setDocument] = useState<PDFDocumentProxy>();
  const [loadError, setLoadError] = useState(false);
  const [pageResult, setPageResult] = useState<'text' | 'image' | 'error'>();
  const [page, setPage] = useState(1);
  const [zoom, setZoom] = useState(1);
  const [textMode, setTextMode] = useState(false);
  const [width, setWidth] = useState(600);
  const [panels, setPanels] = useState<'notes' | 'details'>();
  const [draft, setDraft] = useState<SelectionDraft | null>(null);
  const [editor, setEditor] = useState<Editor>();
  const [deleting, setDeleting] = useState<BookAnnotation>();
  const stage = useRef<HTMLDivElement>(null);
  const path = `/books/${book.id}/annotations`;
  const queryKey = ['book-annotations', book.id];
  const notes = useQuery({ queryKey, queryFn: () => apiGet<BookAnnotation[]>(path) });
  const annotations = notes.data ?? [];

  useEffect(() => {
    let cancelled = false;
    let task: PDFDocumentLoadingTask | undefined;
    async function open() {
      const pdf = await import('pdfjs-dist');
      if (cancelled) return;
      const assets = '/pdfjs/';
      pdf.GlobalWorkerOptions.workerSrc = `${assets}pdf.worker.min.mjs?v=${pdf.version}`;
      task = pdf.getDocument({
        url: `${pdfHref(book.id)}?revision=${book.revision}`,
        disableAutoFetch: book.size >= 16 * 1024 ** 2,
        disableStream: book.size >= 16 * 1024 ** 2,
        rangeChunkSize: 256 * 1024,
        cMapUrl: `${assets}cmaps/`,
        cMapPacked: true,
        standardFontDataUrl: `${assets}standard_fonts/`,
        iccUrl: `${assets}iccs/`,
        wasmUrl: `${assets}wasm/`,
      });
      const loaded = await task.promise;
      if (!cancelled) setDocument(loaded);
    }
    void open().catch(() => {
      if (!cancelled) setLoadError(true);
    });
    return () => {
      cancelled = true;
      void task?.destroy().catch(() => undefined);
    };
  }, [book.id, book.revision, book.size]);

  useEffect(() => {
    const element = stage.current;
    if (!element) return;
    const resize = new ResizeObserver(([entry]) => {
      if (entry) setWidth(Math.round(entry.contentRect.width));
    });
    resize.observe(element);
    return () => resize.disconnect();
  }, []);

  const save = useMutation({
    mutationFn: async ({ edit, style }: { edit: Editor; style: NoteStyle }) => {
      if ('annotation' in edit) return apiPatch(`${path}/${edit.annotation.id}`, style);
      return apiPost(path, { ...edit.selection, ...style, revision: book.revision });
    },
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey });
      setEditor(undefined);
      setDraft(null);
    },
  });
  const remove = useMutation({
    mutationFn: (id: number) => apiDelete(`${path}/${id}`),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey });
      setDeleting(undefined);
    },
  });

  function goTo(number: number) {
    if (!document || !Number.isInteger(number)) return;
    const next = Math.min(document.numPages, Math.max(1, number));
    if (next !== page) {
      setPage(next);
      setDraft(null);
      setPageResult(undefined);
    }
    stage.current?.scrollIntoView({ block: 'nearest' });
  }

  const availableDraft = draft?.page === page ? draft : null;
  const showPanel = (panel: 'notes' | 'details') =>
    setPanels((active) => (active === panel ? undefined : panel));
  const total = document?.numPages ?? 0;

  return (
    <section className="mx-auto max-w-6xl space-y-4 pb-6">
      <header className="sticky top-(--topbar-height) z-10 flex flex-wrap items-center gap-2 rounded-xl border border-border bg-surface p-2 shadow-sm">
        <Link
          href={backHref}
          className={bookLinkStyle}
          aria-label={t('books.back')}
          title={t('books.back')}
        >
          <ArrowLeft size={16} aria-hidden="true" />
        </Link>
        <h1
          className="min-w-32 flex-1 truncate pl-1 text-sm font-semibold sm:text-base"
          title={book.title}
        >
          {book.title}
        </h1>
        <Button
          size="sm"
          variant="ghost"
          onClick={() => showPanel('details')}
          aria-pressed={panels === 'details'}
          aria-label={t('books.details')}
          title={t('books.details')}
        >
          <Info size={16} aria-hidden="true" />
        </Button>
        <Button
          size="sm"
          variant={textMode && pageResult === 'text' ? 'primary' : 'secondary'}
          disabled={pageResult !== 'text'}
          aria-pressed={textMode && pageResult === 'text'}
          onClick={() => setTextMode((value) => !value)}
        >
          <Type size={15} aria-hidden="true" />
          {t('books.text_mode')}
        </Button>
        <Button
          size="sm"
          variant="secondary"
          aria-label={t('books.zoom_out')}
          title={t('books.zoom_out')}
          disabled={zoom <= 0.75 || !total}
          onClick={() => setZoom((value) => Math.max(0.75, value - 0.25))}
        >
          <Minus size={15} aria-hidden="true" />
        </Button>
        <span className="px-1 text-xs tabular-nums text-text-muted">{Math.round(zoom * 100)}%</span>
        <Button
          size="sm"
          variant="secondary"
          aria-label={t('books.zoom_in')}
          title={t('books.zoom_in')}
          disabled={zoom >= 2 || !total}
          onClick={() => setZoom((value) => Math.min(2, value + 0.25))}
        >
          <Plus size={15} aria-hidden="true" />
        </Button>
        <Button
          size="sm"
          variant={panels === 'notes' ? 'primary' : 'secondary'}
          onClick={() => showPanel('notes')}
          aria-pressed={panels === 'notes'}
        >
          <NotebookPen size={16} aria-hidden="true" />
          {t('books.my_notes')} <span className="font-mono tabular-nums">{annotations.length}</span>
        </Button>
        <a
          className={bookLinkStyle}
          href={`${pdfHref(book.id)}?download=1`}
          aria-label={t('books.download')}
          title={t('books.download')}
        >
          <Download size={16} aria-hidden="true" />
        </a>
      </header>

      <div
        className={
          panels ? 'grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_18rem]' : 'space-y-4'
        }
      >
        <div className="min-w-0 space-y-3">
          <div
            ref={stage}
            className="min-h-64 overflow-x-auto rounded-xl border border-border bg-surface/50 px-2 py-4 sm:px-5"
          >
            {document && !loadError && pageResult !== 'error' && (
              <PdfPage
                pdf={document}
                page={page}
                width={Math.max(180, Math.round(Math.min(width, 720) * zoom))}
                marks={annotations.filter(
                  (note) => note.revision === book.revision && note.page === page,
                )}
                textMode={textMode && pageResult === 'text'}
                onSelect={setDraft}
                onResult={setPageResult}
              />
            )}
            {!loadError && !pageResult && (
              <p role="status" className="p-5 text-center text-sm text-text-muted">
                {t('toolbox.loading')}
              </p>
            )}
            {(loadError || pageResult === 'error') && (
              <div className="space-y-3 p-6 text-center">
                <p role="alert" className="text-sm text-text-muted">
                  {t('books.reader_error')}
                </p>
                <a
                  className={bookLinkStyle}
                  href={pdfHref(book.id)}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  <ExternalLink size={15} aria-hidden="true" />
                  {t('books.open_tab')}
                </a>
              </div>
            )}
          </div>
          {availableDraft && (
            <div className="fixed bottom-5 left-1/2 z-20 flex max-w-[calc(100%-1rem)] -translate-x-1/2 items-center gap-2 rounded-xl border border-primary/40 bg-surface p-2 shadow-xl">
              <Button
                size="sm"
                onPointerDown={(event) => event.preventDefault()}
                onClick={() => {
                  save.reset();
                  setEditor({ selection: availableDraft });
                  window.getSelection()?.removeAllRanges();
                }}
              >
                <Pencil size={16} aria-hidden="true" />
                {t('books.add_note')}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                aria-label={t('books.cancel')}
                onClick={() => {
                  window.getSelection()?.removeAllRanges();
                  setDraft(null);
                }}
              >
                <X size={16} aria-hidden="true" />
              </Button>
            </div>
          )}
          {pageResult === 'image' && (
            <p role="status" className="text-center text-xs text-text-muted">
              {t('books.scan_hint')}
            </p>
          )}
          {total > 0 && (
            <nav
              aria-label={t('books.pages')}
              className="mx-auto flex max-w-[45rem] flex-wrap items-center justify-between gap-2"
            >
              <Button
                size="sm"
                variant="secondary"
                onClick={() => goTo(page - 1)}
                disabled={page <= 1}
              >
                <ChevronLeft size={16} aria-hidden="true" />
                {t('books.previous')}
              </Button>
              <form
                key={page}
                className="flex items-center gap-2 text-sm text-text-muted"
                onSubmit={(event) => {
                  event.preventDefault();
                  goTo(Number(new FormData(event.currentTarget).get('page')));
                }}
              >
                <input
                  name="page"
                  type="number"
                  min={1}
                  max={total}
                  defaultValue={page}
                  aria-label={t('books.page')}
                  className="w-14 rounded-lg border border-border bg-surface px-1 py-1 text-center text-text"
                />
                <span className="tabular-nums">/ {total}</span>
              </form>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => goTo(page + 1)}
                disabled={page >= total}
              >
                {t('books.next')}
                <ChevronRight size={16} aria-hidden="true" />
              </Button>
            </nav>
          )}
        </div>

        {panels === 'details' && (
          <aside className="-order-1 space-y-3 rounded-xl border border-border bg-surface p-4 lg:order-none">
            <h2 className="font-semibold">{t('books.details')}</h2>
            {book.description && (
              <p className="whitespace-pre-wrap break-words text-sm text-text-muted">
                {book.description}
              </p>
            )}
            <dl className="space-y-2 text-sm">
              {(
                [
                  ['author', book.author],
                  ['uploader', book.uploader],
                  ['category', book.category],
                ] as const
              )
                .filter(([, value]) => value)
                .map(([label, value]) => (
                  <div key={label}>
                    <dt className="text-xs text-text-muted">{t(`books.${label}`)}</dt>
                    <dd className="break-words">{value}</dd>
                  </div>
                ))}
            </dl>
            <a
              className={bookLinkStyle}
              href={pdfHref(book.id)}
              target="_blank"
              rel="noopener noreferrer"
            >
              <ExternalLink size={15} aria-hidden="true" />
              {t('books.open_tab')}
            </a>
          </aside>
        )}

        {panels === 'notes' && (
          <aside className="-order-1 space-y-3 rounded-xl border border-border bg-surface p-4 lg:order-none">
            <h2 className="font-semibold">{t('books.my_notes')}</h2>
            {notes.isPending ? (
              <p role="status" className="text-sm text-text-muted">
                {t('toolbox.loading')}
              </p>
            ) : notes.isError ? (
              <Button size="sm" onClick={() => void notes.refetch()}>
                {t('toolbox.retry')}
              </Button>
            ) : (
              !annotations.length && (
                <p className="text-sm text-text-muted">{t('books.note_hint')}</p>
              )
            )}
            <ul className="space-y-3">
              {annotations.map((note) => (
                <li
                  key={note.id}
                  className="space-y-2 rounded-lg border border-border border-l-4 p-3"
                  style={{ borderLeftColor: bookColors[note.color] }}
                >
                  <div className="flex flex-wrap items-center justify-between gap-1">
                    {note.revision === book.revision ? (
                      <button
                        type="button"
                        className="text-xs text-primary hover:underline"
                        onClick={() => goTo(note.page)}
                      >
                        {t('books.page')} {note.page}
                      </button>
                    ) : (
                      <span className="text-xs text-text-muted">
                        {t('books.previous_pdf')} · {t('books.page')} {note.page}
                      </span>
                    )}
                    <div className="flex">
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={t('books.edit_note')}
                        onClick={() => {
                          save.reset();
                          setEditor({ annotation: note });
                        }}
                      >
                        <Pencil size={14} aria-hidden="true" />
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={t('books.delete_note')}
                        onClick={() => {
                          remove.reset();
                          setDeleting(note);
                        }}
                      >
                        <Trash2 size={14} aria-hidden="true" />
                      </Button>
                    </div>
                  </div>
                  <blockquote className="max-h-28 overflow-auto whitespace-pre-wrap break-words text-xs text-text-muted">
                    {note.quote}
                  </blockquote>
                  {note.note && (
                    <p className="whitespace-pre-wrap break-words text-sm">{note.note}</p>
                  )}
                </li>
              ))}
            </ul>
          </aside>
        )}
      </div>
      {editor && (
        <AnnotationEditor
          editor={editor}
          pending={save.isPending}
          error={save.isError}
          close={() => {
            setEditor(undefined);
            setDraft(null);
          }}
          save={(style) => save.mutate({ edit: editor, style })}
        />
      )}
      {deleting && (
        <Modal
          open
          title={t('books.delete_note')}
          onClose={() => setDeleting(undefined)}
          closable={!remove.isPending}
        >
          <div className="space-y-4">
            <p>{t('books.delete_note_confirm')}</p>
            {remove.isError && (
              <p role="alert" className="text-sm text-risk-attack">
                {t('books.note_error')}
              </p>
            )}
            <div className="flex justify-end gap-2">
              <Button
                variant="ghost"
                disabled={remove.isPending}
                onClick={() => setDeleting(undefined)}
              >
                {t('books.cancel')}
              </Button>
              <Button
                variant="danger"
                disabled={remove.isPending}
                onClick={() => remove.mutate(deleting.id)}
              >
                {t('books.delete')}
              </Button>
            </div>
          </div>
        </Modal>
      )}
    </section>
  );
}
