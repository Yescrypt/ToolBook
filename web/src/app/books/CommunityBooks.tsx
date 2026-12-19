// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useRef, useState } from 'react';
import { useMutation, useQuery } from '@tanstack/react-query';
import { BookOpen, ExternalLink } from 'lucide-react';
import { apiGet, apiPost } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import { useSyncStatus } from '@/hooks/useSync';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Modal } from '@/components/ui/Modal';
import { Pagination } from '@/components/ui/Pagination';
import { Select } from '@/components/ui/Select';
import { Skeleton } from '@/components/ui/Skeleton';
import { bookLinkStyle } from './model';

type CommunityBook = {
  id: string;
  title: string;
  author: string;
  description?: string;
  category?: string;
  uploader?: string;
  owner: string;
  pdf_url: string;
  cover_url?: string;
  license: string;
  source_url: string;
};

type Catalog = { books: CommunityBook[] };

const pageSize = 9;

function publicLink(value: string): string | undefined {
  try {
    const url = new URL(value);
    if (url.protocol === 'https:' && !url.username && !url.password) return url.href;
  } catch {
    return;
  }
}

function CommunityBookCard({ book, onRemove }: { book: CommunityBook; onRemove?: () => void }) {
  const { t } = useI18n();
  const [failedCover, setFailedCover] = useState<string>();
  const pdf = publicLink(book.pdf_url);
  const source = publicLink(book.source_url);
  const coverPath = `/api/v1/books/community/cover/${encodeURIComponent(book.id)}`;
  const cover = book.cover_url === coverPath ? coverPath : undefined;

  return (
    <li className="flex min-w-0 flex-col overflow-hidden rounded-2xl border border-border bg-surface shadow-sm">
      <div className="flex h-48 items-center justify-center border-b border-border bg-surface-2 p-4">
        {cover && failedCover !== cover ? (
          // eslint-disable-next-line @next/next/no-img-element -- same-origin community cover
          <img
            src={cover}
            loading="lazy"
            alt=""
            className="h-full max-w-full rounded-md object-contain shadow-sm"
            onError={() => setFailedCover(cover)}
          />
        ) : (
          <BookOpen aria-hidden="true" size={40} className="text-primary" />
        )}
      </div>
      <div className="flex flex-1 flex-col gap-2 p-4">
        <h2 className="text-base font-semibold leading-snug break-words">{book.title}</h2>
        {book.author && <p className="text-sm break-words text-text-muted">{book.author}</p>}
        {book.category && (
          <span className="self-start rounded bg-surface-2 px-2 py-1 text-xs break-all text-text-muted">
            {book.category}
          </span>
        )}
        {book.description && (
          <p className="line-clamp-3 text-sm break-words text-text-muted">{book.description}</p>
        )}
        {book.uploader && (
          <p className="text-xs break-words text-text-muted">
            {t('books.uploaded_by')} <span className="text-text">{book.uploader}</span>
          </p>
        )}
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-text-muted">
          <span className="break-all">{book.license}</span>
          {source && (
            <a className="underline" href={source} target="_blank" rel="noreferrer">
              {t('books.community_source')}
            </a>
          )}
        </div>
        {(pdf || onRemove) && (
          <div className="mt-auto flex flex-wrap gap-2 border-t border-border pt-3">
            {pdf && (
              <a href={pdf} className={bookLinkStyle} target="_blank" rel="noreferrer">
                <ExternalLink size={16} aria-hidden="true" />
                {t('books.read')}
              </a>
            )}
            {onRemove && (
              <Button variant="ghost" size="sm" onClick={onRemove}>
                {t('books.community_remove')}
              </Button>
            )}
          </div>
        )}
      </div>
    </li>
  );
}

function RemoveCommunityBook({ book, onClose }: { book: CommunityBook; onClose: () => void }) {
  const { t } = useI18n();
  const request = useMutation({
    mutationFn: () =>
      apiPost<{ pr_url?: string; already_published?: boolean }>('/books/community/remove', {
        id: book.id,
      }),
  });
  const href = request.data?.pr_url && publicLink(request.data.pr_url);
  const pr = href && new URL(href).hostname === 'github.com' ? href : undefined;

  return (
    <Modal
      open
      title={t('books.community_remove_confirm')}
      closable={!request.isPending}
      onClose={onClose}
    >
      <p className="mb-3 break-words">{book.title}</p>
      {request.isError && (
        <p role="alert" className="mb-3 text-risk-attack">
          {t('books.community_remove_error')}
        </p>
      )}
      {request.data?.already_published && (
        <p role="status" className="mb-3">
          {t('books.community_removed')}
        </p>
      )}
      <div className="flex flex-wrap justify-end gap-2">
        <Button variant="ghost" onClick={onClose} disabled={request.isPending}>
          {t(request.isSuccess ? 'notes.share_close' : 'books.cancel')}
        </Button>
        {pr && (
          <a href={pr} className={bookLinkStyle} rel="noreferrer" target="_blank">
            {t('sync.view_pr')}
          </a>
        )}
        {!request.isSuccess && (
          <Button variant="danger" onClick={() => request.mutate()} disabled={request.isPending}>
            {t('books.community_remove')}
          </Button>
        )}
      </div>
    </Modal>
  );
}

export function CommunityBooks() {
  const { t } = useI18n();
  const [search, setSearch] = useState('');
  const [category, setCategory] = useState('');
  const [page, setPage] = useState(1);
  const [removing, setRemoving] = useState<CommunityBook>();
  const results = useRef<HTMLUListElement>(null);
  const catalog = useQuery({
    queryKey: ['community-books'],
    queryFn: () => apiGet<Catalog>('/books/community'),
    networkMode: 'always',
    staleTime: 5 * 60 * 1000,
    retry: false,
  });
  const sync = useSyncStatus(Boolean(catalog.data?.books.length));
  const login = sync.data?.connected ? sync.data.login?.toLowerCase() : undefined;

  if (catalog.isPending) {
    return (
      <div role="status">
        <span className="sr-only">{t('toolbox.loading')}</span>
        <Skeleton className="h-48" />
      </div>
    );
  }

  if (!catalog.data) {
    return (
      <div className="flex flex-wrap items-center gap-3">
        <p role="alert" className="text-sm text-risk-attack">
          {t('books.community_error')}
        </p>
        <Button size="sm" variant="secondary" onClick={() => void catalog.refetch()}>
          {t('error.retry')}
        </Button>
      </div>
    );
  }

  const books = catalog.data.books;
  if (!books.length) {
    return (
      <div className="grid place-items-center gap-3 rounded-2xl border border-dashed border-border px-4 py-16 text-center text-text-muted">
        <BookOpen size={34} aria-hidden="true" className="text-primary" />
        <p>{t('books.community_empty')}</p>
      </div>
    );
  }

  const categories = Array.from(
    new Set(books.flatMap((book) => (book.category ? [book.category] : []))),
  ).sort();
  const needle = search.trim().toLowerCase();
  const matching = books.filter(
    (book) =>
      (!category || book.category === category) &&
      `${book.title} ${book.author} ${book.description ?? ''}`.toLowerCase().includes(needle),
  );
  const totalPages = Math.max(1, Math.ceil(matching.length / pageSize));
  const current = Math.min(page, totalPages);
  const visibleBooks = matching.slice((current - 1) * pageSize, current * pageSize);

  function changePage(next: number) {
    setPage(next);
    results.current?.scrollIntoView({ block: 'start' });
  }

  return (
    <div className="space-y-4">
      <p className="text-sm text-text-muted">{t('books.community_pdf_hint')}</p>
      <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_15rem]">
        <Input
          value={search}
          placeholder={t('books.search')}
          aria-label={t('books.search')}
          onChange={(event) => {
            setSearch(event.target.value);
            setPage(1);
          }}
        />
        <Select
          value={category}
          aria-label={t('books.category')}
          onChange={(event) => {
            setCategory(event.target.value);
            setPage(1);
          }}
        >
          <option value="">{t('books.all_categories')}</option>
          {categories.map((name) => (
            <option key={name} value={name}>
              {name}
            </option>
          ))}
        </Select>
      </div>
      {visibleBooks.length > 0 ? (
        <ul
          ref={results}
          className="grid scroll-mt-(--topbar-height) gap-4 sm:grid-cols-2 xl:grid-cols-3"
        >
          {visibleBooks.map((book) => (
            <CommunityBookCard
              key={book.id}
              book={book}
              onRemove={
                login && login === book.owner.toLowerCase() ? () => setRemoving(book) : undefined
              }
            />
          ))}
        </ul>
      ) : (
        <p role="status" className="py-8 text-center text-text-muted">
          {t('toolbox.no_matches')}
        </p>
      )}
      <Pagination
        page={current}
        totalPages={totalPages}
        onPageChange={changePage}
        showGoto={false}
        className="justify-center"
      />
      {removing && <RemoveCommunityBook book={removing} onClose={() => setRemoving(undefined)} />}
    </div>
  );
}
