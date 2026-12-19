// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useRef, useState } from 'react';
import type { FormEvent } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  ArrowLeft,
  BookOpen,
  Download,
  ImagePlus,
  LockKeyhole,
  LockKeyholeOpen,
  Pencil,
  Plus,
  Search,
  Share2,
  Trash2,
  Upload,
} from 'lucide-react';
import { apiDelete, apiGet, apiPatch, apiPost, apiUpload, ApiError } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Modal } from '@/components/ui/Modal';
import { PageHeader } from '@/components/ui/PageHeader';
import { Pagination } from '@/components/ui/Pagination';
import { Skeleton } from '@/components/ui/Skeleton';
import { Textarea } from '@/components/ui/Textarea';
import { BookReader } from './BookReader';
import { CommunityBooks } from './CommunityBooks';
import { ShareBooks } from './ShareBooks';
import { coverHref, pdfHref, bookLinkStyle as linkStyle } from './model';
import type { Book } from './model';

const booksPerPage = 9;

function libraryHref(page: number) {
  return page > 1 ? `/books/?page=${page}` : '/books/';
}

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
      if (file.size > (name === 'pdf' ? 500 : 5) * 1024 ** 2) {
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
    <Modal open onClose={onClose} title={t(book ? 'books.edit' : 'books.add')} closable={false}>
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

function LibraryNavigation({ community }: { community: boolean }) {
  const { t } = useI18n();
  const current = ' border-primary/60 bg-primary/10 text-primary';
  return (
    <nav aria-label={t('books.library')} className="flex flex-wrap gap-2">
      <Link
        href="/books/"
        aria-current={!community ? 'page' : undefined}
        className={linkStyle + (!community ? current : '')}
      >
        {t('books.local_library')}
      </Link>
      <Link
        href="/books/?library=community"
        aria-current={community ? 'page' : undefined}
        className={linkStyle + (community ? current : '')}
      >
        {t('books.community_library')}
      </Link>
    </nav>
  );
}

export function BooksPage() {
  const { t } = useI18n();
  const params = useSearchParams();
  const router = useRouter();
  const gridRef = useRef<HTMLUListElement>(null);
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
  const [sharing, setSharing] = useState(false);
  const [deleting, setDeleting] = useState<Book>();
  const remove = useMutation({
    mutationFn: (id: number) => apiDelete(`/books/${id}`),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ['books'] });
      setDeleting(undefined);
    },
  });
  const privacy = useMutation({
    mutationFn: (book: Book) =>
      apiPatch<Book>(`/books/${book.id}/privacy`, { private_only: !book.private_only }),
    onSuccess: (book) =>
      client.setQueryData<Book[]>(['books'], (previous) =>
        previous?.map((item) => (item.id === book.id ? book : item)),
      ),
  });
  const optimize = useMutation({
    mutationFn: () => apiPost<{ saved: number }>('/books/optimize'),
    onSettled: () => client.invalidateQueries({ queryKey: ['books'] }),
  });
  const storedSize = data.reduce((total, book) => total + (book.stored_size ?? book.size), 0);
  const originalSize = data.reduce((total, book) => total + book.size, 0);
  const bookCountLabel = t(data.length === 1 ? 'books.count_one' : 'books.count').replace(
    '{n}',
    String(data.length),
  );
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

  const requestedPage = Number(params.get('page'));
  const totalPages = Math.ceil(books.length / booksPerPage);
  const page = Number.isSafeInteger(requestedPage)
    ? Math.max(1, Math.min(requestedPage, totalPages))
    : 1;
  const firstBook = (page - 1) * booksPerPage;
  const visibleBooks = books.slice(firstBook, firstBook + booksPerPage);
  const bookHref = (id: number) => `/books/?book=${id}${page > 1 ? `&page=${page}` : ''}`;

  function resetPage() {
    if (params.has('page')) router.replace(libraryHref(1), { scroll: false });
  }

  function changePage(nextPage: number) {
    router.push(libraryHref(nextPage), { scroll: false });
    gridRef.current?.scrollIntoView({ block: 'start' });
  }

  if (params.get('library') === 'community' && !reader) {
    return (
      <div className="mx-auto max-w-6xl space-y-6 pb-10">
        <PageHeader title={t('books.community_library')} />
        <LibraryNavigation community />
        <CommunityBooks />
      </div>
    );
  }
  if (isPending) return <Skeleton className="h-56 w-full" />;
  if (isError)
    return (
      <div className="space-y-3">
        <p role="alert">{t('books.load_error')}</p>
        <Button onClick={() => void refetch()}>{t('toolbox.retry')}</Button>
      </div>
    );
  if (reader) {
    if (current)
      return (
        <BookReader
          key={`${current.id}:${current.revision}`}
          book={current}
          backHref={libraryHref(page)}
        />
      );
    return (
      <div className="space-y-4">
        <Link href={libraryHref(page)} className={linkStyle}>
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
        description={`${bookCountLabel} · ${t('books.hint')}`}
        actions={
          <div className="flex flex-wrap gap-2">
            {data.length > 0 && (
              <Button variant="secondary" onClick={() => setSharing(true)}>
                <Share2 size={17} aria-hidden="true" />
                {t('books.share')}
              </Button>
            )}
            <Button onClick={() => setEditor('new')}>
              <Plus size={17} aria-hidden="true" />
              {t('books.add')}
            </Button>
          </div>
        }
      />
      <LibraryNavigation community={false} />
      {privacy.isError && (
        <p role="alert" className="text-sm text-risk-attack">
          {t('books.privacy_error')}
        </p>
      )}
      {data.length > 0 && (
        <div className="space-y-2">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <p className="text-sm text-text-muted">
              {t('books.storage_usage')}{' '}
              <span className="font-mono text-text">{formatBookSize(storedSize)}</span>
              {originalSize > storedSize && (
                <>
                  {' '}
                  · {t('books.storage_saved_total')} {formatBookSize(originalSize - storedSize)}
                </>
              )}
            </p>
            <Button
              variant="secondary"
              size="sm"
              disabled={optimize.isPending}
              onClick={() => optimize.mutate()}
            >
              {t(optimize.isPending ? 'books.optimizing' : 'books.optimize')}
            </Button>
          </div>
          {optimize.isSuccess && (
            <p role="status" className="text-sm text-text-muted">
              {optimize.data.saved
                ? `${t('books.storage_saved')} ${formatBookSize(optimize.data.saved)}`
                : t('books.optimize_no_savings')}
            </p>
          )}
          {optimize.isError && (
            <p role="alert" className="text-sm text-risk-attack">
              {t(
                optimize.error instanceof ApiError && optimize.error.status === 507
                  ? 'books.storage_full'
                  : 'books.optimize_error',
              )}
            </p>
          )}
        </div>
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
              onChange={(event) => {
                setQuery(event.target.value);
                resetPage();
              }}
              className="pl-9"
              placeholder={t('books.search')}
              aria-label={t('books.search')}
            />
          </div>
          <Select
            value={category}
            onChange={(event) => {
              setCategory(event.target.value);
              resetPage();
            }}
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
        <ul
          ref={gridRef}
          className="grid scroll-mt-(--topbar-height) gap-4 sm:grid-cols-2 xl:grid-cols-3"
        >
          {visibleBooks.map((book) => (
            <li
              key={book.id}
              className="flex min-w-0 flex-col overflow-hidden rounded-2xl border border-border bg-surface shadow-sm"
            >
              <Link
                href={bookHref(book.id)}
                aria-label={book.has_cover ? book.title : undefined}
                className={`group relative flex h-60 shrink-0 items-center justify-center overflow-hidden border-b border-border bg-linear-to-br p-2.5 sm:h-64 sm:p-3 ${tones[book.id % tones.length] ?? tones[0]}`}
              >
                {book.has_cover ? (
                  <>
                    <span
                      aria-hidden="true"
                      className="pointer-events-none absolute -inset-8 bg-cover bg-center opacity-40 blur-2xl"
                      style={{ backgroundImage: `url("${coverHref(book)}")` }}
                    />
                    <span aria-hidden="true" className="absolute inset-0 bg-surface/20" />
                    {/* eslint-disable-next-line @next/next/no-img-element -- locally uploaded covers */}
                    <img
                      src={coverHref(book)}
                      alt=""
                      className="relative h-full w-auto max-w-full rounded-md object-contain drop-shadow-lg transition-transform duration-200 group-hover:-translate-y-0.5 motion-reduce:transition-none"
                      loading="lazy"
                    />
                  </>
                ) : (
                  <div className="relative flex aspect-[5/7] h-full max-w-full flex-col justify-between overflow-hidden rounded-r-lg rounded-l-sm border border-l-4 border-border border-l-primary/40 bg-linear-to-br from-primary/10 to-surface-2 p-4 shadow-lg">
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
              </Link>
              <div className="flex flex-1 flex-col gap-2 p-3.5">
                <h2 className="line-clamp-2 text-base font-semibold leading-snug text-text">
                  {book.title}
                </h2>
                <div className="flex min-w-0 items-center gap-2 text-xs text-text-muted">
                  {book.author && (
                    <span className="truncate" title={book.author}>
                      {book.author}
                    </span>
                  )}
                  <span className="ml-auto shrink-0 tabular-nums">
                    PDF · {formatBookSize(book.size)}
                  </span>
                </div>
                {book.category && (
                  <span
                    className="max-w-full self-start truncate rounded bg-surface-2 px-2 py-1 text-xs text-text-muted"
                    title={book.category}
                  >
                    {book.category}
                  </span>
                )}
                {book.description && (
                  <p className="line-clamp-2 text-sm text-text-muted">{book.description}</p>
                )}
                <p className="text-xs text-text-muted">
                  {t(
                    book.community_id &&
                      client
                        .getQueryData<{ books: { id: string }[] }>(['community-books'])
                        ?.books.some(({ id }) => id === book.community_id)
                      ? 'books.status_public'
                      : book.community_pr
                        ? 'books.status_pr'
                        : book.community_id
                          ? 'books.status_shared'
                          : 'books.status_private',
                  )}
                  {book.private_only && ` · ${t('books.status_locked')}`}
                </p>
                {book.uploader && (
                  <p className="text-xs text-text-muted">
                    {t('books.uploaded_by')} <span className="text-text">{book.uploader}</span>
                  </p>
                )}
                <div className="mt-auto flex flex-wrap items-center gap-2 border-t border-border pt-2">
                  <Link href={bookHref(book.id)} className={linkStyle}>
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
                    disabled={privacy.isPending}
                    aria-label={`${t(book.private_only ? 'books.privacy_unlock' : 'books.privacy_lock')} · ${book.title}`}
                    title={t(book.private_only ? 'books.privacy_unlock' : 'books.privacy_lock')}
                    onClick={() => privacy.mutate(book)}
                  >
                    {book.private_only ? (
                      <LockKeyhole size={16} aria-hidden="true" />
                    ) : (
                      <LockKeyholeOpen size={16} aria-hidden="true" />
                    )}
                  </Button>
                  <Button
                    size="sm"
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
      <Pagination
        page={page}
        totalPages={totalPages}
        onPageChange={changePage}
        showGoto={false}
        className="justify-center"
      />
      {sharing && (
        <ShareBooks
          books={data}
          onClose={() => setSharing(false)}
          onShared={() => {
            void client.invalidateQueries({ queryKey: ['books'] });
          }}
        />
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
