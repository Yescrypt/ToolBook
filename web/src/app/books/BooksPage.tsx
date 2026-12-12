// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import type { FormEvent } from 'react';
import Link from 'next/link';
import { useSearchParams } from 'next/navigation';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeft,
  BookOpen,
  Download,
  ImagePlus,
  Pencil,
  Plus,
  Search,
  Trash2,
  Upload,
} from 'lucide-react';
import { apiDelete, apiGet, apiUpload, ApiError } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Modal } from '@/components/ui/Modal';
import { PageHeader } from '@/components/ui/PageHeader';
import { Skeleton } from '@/components/ui/Skeleton';
import { Textarea } from '@/components/ui/Textarea';
import { BookReader } from './BookReader';
import { coverHref, pdfHref, bookLinkStyle as linkStyle } from './model';
import type { Book } from './model';

const tones = [
  'from-primary/25 via-surface to-surface-2',
  'from-secondary/25 via-surface to-surface-2',
  'from-sky-500/25 via-surface to-surface-2',
  'from-violet-500/25 via-surface to-surface-2',
];
function coverAuthor(author: string) {
  const parts = author.trim().split(/\s+/);
  if (author.length <= 18 || parts.length < 2) return author;
  const last = parts.pop();
  return parts.map((name) => `${Array.from(name)[0]}.`).join('') + last;
}

function formatBookSize(bytes: number) {
  if (bytes === 0) return '0 MiB';
  if (bytes < 1024 ** 2) return `${Math.max(1, Math.round(bytes / 1024))} KiB`;
  if (bytes < 1024 ** 3) return `${(bytes / 1024 ** 2).toFixed(2)} MiB`;
  return `${(bytes / 1024 ** 3).toFixed(2)} GiB`;
}

function BookEditor({ book, onClose }: { book?: Book; onClose: () => void }) {
  const { t } = useI18n();
  const client = useQueryClient();
  const [tooLarge, setTooLarge] = useState(false);
  const mutation = useMutation({
    mutationFn: (data: FormData) =>
      apiUpload<Book>(book ? `/books/${book.id}` : '/books', data, book ? 'PATCH' : 'POST'),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ['books'] });
      onClose();
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    for (const name of ['pdf', 'cover']) {
      const file = data.get(name);
      if (!(file instanceof File)) continue;
      if (file.size > (name === 'pdf' ? 200 : 5) * 1024 ** 2) {
        setTooLarge(true);
        return;
      }
      if (!file.size) data.delete(name);
    }
    setTooLarge(false);
    mutation.mutate(data);
  }

  const error = mutation.error;
  return (
    <Modal
      open
      onClose={onClose}
      title={t(book ? 'books.edit' : 'books.add')}
      closable={!mutation.isPending}
    >
      <form className="space-y-4" onSubmit={submit} onChange={() => setTooLarge(false)}>
        <label className="block space-y-1">
          <span>{t('books.title')}</span>
          <Input name="title" required maxLength={160} defaultValue={book?.title} />
        </label>
        <div className="grid gap-3 sm:grid-cols-2">
          <label className="block space-y-1">
            <span>{t('books.author')}</span>
            <Input name="author" required maxLength={120} defaultValue={book?.author} />
          </label>
          <label className="block space-y-1">
            <span>{t('books.uploader')}</span>
            <Input name="uploader" required maxLength={120} defaultValue={book?.uploader} />
          </label>
        </div>
        <label className="block space-y-1">
          <span>{t('books.description')}</span>
          <Textarea
            name="description"
            required
            rows={3}
            maxLength={1500}
            defaultValue={book?.description}
          />
        </label>
        <label className="block space-y-1">
          <span>{t('books.category')}</span>
          <Input name="category" maxLength={60} defaultValue={book?.category} />
        </label>
        <fieldset className="space-y-2 rounded-lg border border-dashed border-border p-3">
          <label className="block space-y-2">
            <span className="flex items-center gap-2 text-sm">
              <ImagePlus size={16} aria-hidden="true" />
              {t('books.cover')}
            </span>
            <input
              name="cover"
              type="file"
              accept="image/jpeg,image/png"
              className="max-w-full text-sm file:mr-3 file:rounded file:border file:border-border file:bg-surface-2 file:px-2 file:py-1 file:text-text"
            />
            <span className="block text-xs text-text-muted">{t('books.cover_limit')}</span>
          </label>
          {book?.has_cover && (
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" name="removeCover" value="1" />
              {t('books.remove_cover')}
            </label>
          )}
        </fieldset>
        <label className="block space-y-2 rounded-lg border border-dashed border-border p-3">
          <span className="flex items-center gap-2 text-sm">
            <Upload size={16} aria-hidden="true" />
            {t(book ? 'books.replace_pdf' : 'books.pdf')}
          </span>
          <input
            name="pdf"
            type="file"
            accept=".pdf,application/pdf"
            required={!book}
            className="max-w-full text-sm file:mr-3 file:rounded file:border file:border-border file:bg-surface-2 file:px-2 file:py-1 file:text-text"
          />
          <span className="block text-xs text-text-muted">
            {book?.filename ? `${book.filename} · ` : ''}
            {t('books.limit')}
          </span>
        </label>
        {(error || tooLarge) && (
          <p role="alert" className="text-sm text-risk-attack">
            {t(
              tooLarge || (error instanceof ApiError && error.status === 413)
                ? 'books.too_large'
                : error instanceof ApiError && error.status === 400
                  ? 'books.invalid'
                  : error instanceof ApiError && error.status === 507
                    ? 'books.storage_full'
                    : 'books.save_error',
            )}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={onClose} disabled={mutation.isPending}>
            {t('books.cancel')}
          </Button>
          <Button type="submit" disabled={mutation.isPending}>
            {t(mutation.isPending ? 'books.uploading' : 'books.save')}
          </Button>
        </div>
      </form>
    </Modal>
  );
}

export function BooksPage() {
  const { t } = useI18n();
  const params = useSearchParams();
  const client = useQueryClient();
  const {
    data = [],
    isPending,
    isError,
    refetch,
  } = useQuery({ queryKey: ['books'], queryFn: () => apiGet<Book[]>('/books') });
  const [query, setQuery] = useState('');
  const [category, setCategory] = useState('');
  const [editor, setEditor] = useState<Book | 'new' | null>(null);
  const [deleting, setDeleting] = useState<Book>();
  const remove = useMutation({
    mutationFn: (id: number) => apiDelete(`/books/${id}`),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ['books'] });
      setDeleting(undefined);
    },
  });
  const reader = params.get('book');
  const current = data.find((book) => String(book.id) === reader);
  const categories = [...new Set(data.map((book) => book.category).filter(Boolean))].sort();
  const term = query.trim().toLowerCase();
  const books = data.filter(
    (book) =>
      (!category || category === book.category) &&
      [book.title, book.author, book.category, book.uploader].some((item) =>
        item.toLowerCase().includes(term),
      ),
  );

  if (isPending) return <Skeleton className="h-56 w-full" />;
  if (isError)
    return (
      <div className="space-y-3">
        <p role="alert">{t('books.load_error')}</p>
        <Button onClick={() => void refetch()}>{t('toolbox.retry')}</Button>
      </div>
    );
  if (reader) {
    if (current) return <BookReader key={`${current.id}:${current.revision}`} book={current} />;
    return (
      <div className="space-y-4">
        <Link href="/books/" className={linkStyle}>
          <ArrowLeft size={16} aria-hidden="true" />
          {t('books.back')}
        </Link>
        <p role="status">{t('books.missing')}</p>
      </div>
    );
  }
  return (
    <div className="mx-auto max-w-6xl space-y-6 pb-10">
      <PageHeader
        title={t('books.library')}
        description={t('books.hint')}
        actions={
          <Button onClick={() => setEditor('new')}>
            <Plus size={17} aria-hidden="true" />
            {t('books.add')}
          </Button>
        }
      />
      {data.length > 0 && (
        <p className="text-sm text-text-muted">
          {t('books.storage_usage')}{' '}
          <span className="font-mono text-text">
            {formatBookSize(data.reduce((total, book) => total + book.size, 0))}
          </span>
        </p>
      )}
      {data.length > 0 && (
        <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_15rem]">
          <div className="relative">
            <Search
              className="pointer-events-none absolute left-3 top-3.5 text-text-muted"
              size={16}
              aria-hidden="true"
            />
            <Input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              className="pl-9"
              placeholder={t('books.search')}
              aria-label={t('books.search')}
            />
          </div>
          <Select
            value={category}
            onChange={(event) => setCategory(event.target.value)}
            aria-label={t('books.category')}
          >
            <option value="">{t('books.all_categories')}</option>
            {categories.map((name) => (
              <option key={name} value={name}>
                {name}
              </option>
            ))}
          </Select>
        </div>
      )}
      {books.length ? (
        <ul className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {books.map((book) => (
            <li
              key={book.id}
              className="flex min-w-0 flex-col overflow-hidden rounded-2xl border border-border bg-surface shadow-sm"
            >
              <Link
                href={`/books/?book=${book.id}`}
                aria-label={book.has_cover ? book.title : undefined}
                className={`group grid h-64 shrink-0 place-items-center overflow-hidden border-b border-border bg-linear-to-br px-5 py-6 sm:h-72 ${tones[book.id % tones.length] ?? tones[0]}`}
              >
                <div className="relative aspect-[5/7] h-full max-h-56 max-w-full overflow-hidden rounded-r-lg rounded-l-sm border border-border bg-surface-2 shadow-xl transition-transform duration-200 group-hover:-translate-y-1">
                  {book.has_cover ? (
                    /* eslint-disable-next-line @next/next/no-img-element -- locally uploaded covers */
                    <img
                      src={coverHref(book)}
                      alt=""
                      className="h-full w-full object-contain"
                      loading="lazy"
                    />
                  ) : (
                    <div className="flex h-full flex-col justify-between border-l-4 border-primary/40 bg-linear-to-br from-primary/10 to-transparent p-4">
                      <span className="line-clamp-4 text-sm leading-snug font-semibold text-text">
                        {book.title}
                      </span>
                      {book.author && (
                        <span
                          title={book.author}
                          className="truncate font-mono text-xs text-text-muted"
                        >
                          {coverAuthor(book.author)}
                        </span>
                      )}
                    </div>
                  )}
                </div>
              </Link>
              <div className="flex flex-1 flex-col gap-3 p-4">
                <h2 className="line-clamp-2 text-lg font-semibold leading-snug text-text">
                  {book.title}
                </h2>
                <div className="flex flex-wrap items-center gap-2 text-xs text-text-muted">
                  {book.author && <span>{book.author}</span>}
                  {book.category && (
                    <span className="rounded bg-surface-2 px-2 py-1">{book.category}</span>
                  )}
                  <span className="ml-auto tabular-nums">PDF · {formatBookSize(book.size)}</span>
                </div>
                {book.description && (
                  <p className="line-clamp-3 text-sm text-text-muted">{book.description}</p>
                )}
                {book.uploader && (
                  <p className="text-xs text-text-muted">
                    {t('books.uploaded_by')} <span className="text-text">{book.uploader}</span>
                  </p>
                )}
                <div className="mt-auto flex flex-wrap items-center gap-2 border-t border-border pt-3">
                  <Link href={`/books/?book=${book.id}`} className={linkStyle}>
                    {t('books.read')}
                  </Link>
                  <a
                    href={`${pdfHref(book.id)}?download=1`}
                    className={linkStyle}
                    aria-label={`${t('books.download')} · ${book.title}`}
                  >
                    <Download size={16} aria-hidden="true" />
                  </a>
                  <Button
                    size="sm"
                    className="ml-auto"
                    variant="ghost"
                    aria-label={`${t('books.edit')} · ${book.title}`}
                    onClick={() => setEditor(book)}
                  >
                    <Pencil size={16} aria-hidden="true" />
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    aria-label={`${t('books.delete')} · ${book.title}`}
                    onClick={() => {
                      remove.reset();
                      setDeleting(book);
                    }}
                  >
                    <Trash2 size={16} aria-hidden="true" />
                  </Button>
                </div>
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <div className="grid place-items-center gap-3 rounded-2xl border border-dashed border-border px-4 py-16 text-center text-text-muted">
          <BookOpen size={34} className="text-primary" aria-hidden="true" />
          <p>{t(data.length ? 'toolbox.no_matches' : 'books.empty')}</p>
        </div>
      )}
      {editor && (
        <BookEditor book={editor === 'new' ? undefined : editor} onClose={() => setEditor(null)} />
      )}
      {deleting && (
        <Modal
          open
          title={t('books.delete_confirm')}
          onClose={() => setDeleting(undefined)}
          closable={!remove.isPending}
        >
          <p className="mb-4 break-words text-text">{deleting.title}</p>
          {remove.isError && (
            <p role="alert" className="mb-3 text-risk-attack">
              {t('books.delete_error')}
            </p>
          )}
          <div className="flex justify-end gap-2">
            <Button
              variant="ghost"
              onClick={() => setDeleting(undefined)}
              disabled={remove.isPending}
            >
              {t('books.cancel')}
            </Button>
            <Button
              variant="danger"
              onClick={() => remove.mutate(deleting.id)}
              disabled={remove.isPending}
            >
              {t('books.delete')}
            </Button>
          </div>
        </Modal>
      )}
    </div>
  );
}
