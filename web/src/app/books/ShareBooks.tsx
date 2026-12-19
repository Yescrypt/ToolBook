// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useState } from 'react';
import type { FormEvent } from 'react';
import Link from 'next/link';
import { useMutation } from '@tanstack/react-query';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Modal } from '@/components/ui/Modal';
import { useSyncStatus } from '@/hooks/useSync';
import { ApiError, apiPost } from '@/lib/api';
import { useI18n } from '@/lib/i18n';
import type { Book } from './model';

const fieldLabels = {
  pdf_url: 'books.share_pdf_url',
  source_url: 'books.share_source_url',
  cover_url: 'books.share_cover_url',
  license: 'books.share_license',
} as const;

type ShareField = keyof typeof fieldLabels;
type ShareDetails = Record<ShareField, string>;
type SelectedBook = { book: Book; details: ShareDetails };
type ShareResult = {
  pr_url?: string;
  already_published?: boolean;
  published_ids?: Record<string, string>;
};

const fields = Object.keys(fieldLabels) as ShareField[];
const emptyDetails: ShareDetails = { pdf_url: '', source_url: '', cover_url: '', license: '' };

function isPublicLink(value: string, cover = false) {
  try {
    const link = new URL(value);
    const hosts = ['raw.githubusercontent.com', 'upload.wikimedia.org'];
    return (
      link.protocol === 'https:' &&
      !link.username &&
      !link.password &&
      !link.search &&
      !link.hash &&
      (!link.port || link.port === '443') &&
      (!cover || hosts.includes(link.hostname))
    );
  } catch {
    return false;
  }
}

function githubPullLink(value: string | undefined) {
  return value && /^https:\/\/github\.com\/[\w.-]+\/[\w.-]+\/pull\/\d+\/?$/.test(value)
    ? value
    : null;
}

export function ShareBooks({
  books,
  onClose,
  onShared,
}: {
  books: Book[];
  onClose: () => void;
  onShared?: (prUrl?: string, ids?: Record<string, string>) => void;
}) {
  const { t } = useI18n();
  const status = useSyncStatus(true);
  const shareableBooks = books.filter((book) => !book.private_only);
  const share = useMutation({
    mutationFn: (selection: SelectedBook[]) =>
      apiPost<ShareResult>('/books/community/share', {
        acknowledged: true,
        books: selection.map(({ book, details }) => ({
          id: book.id,
          updated: book.updated,
          metadata: {
            title: book.title,
            author: book.author,
            uploader: book.uploader,
            description: book.description,
            category: book.category,
          },
          ...details,
        })),
      }),
    onSuccess: (result) => onShared?.(result.pr_url, result.published_ids),
  });
  const [selection, setSelection] = useState<Record<number, ShareDetails>>({});
  const [preview, setPreview] = useState<SelectedBook[] | null>(null);
  const [approved, setApproved] = useState(false);
  const [invalid, setInvalid] = useState(false);
  const selectedCount = shareableBooks.filter(({ id }) => selection[id]).length;
  const pullLink = githubPullLink(share.data?.pr_url);

  function toggle(book: Book, selected: boolean) {
    setSelection((previous) => {
      if (selected) return { ...previous, [book.id]: emptyDetails };
      const next = { ...previous };
      delete next[book.id];
      return next;
    });
    setInvalid(false);
  }

  function review(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const selected: SelectedBook[] = [];
    for (const book of shareableBooks) {
      const fields = selection[book.id];
      if (!fields) continue;
      const details = {
        pdf_url: fields.pdf_url.trim(),
        source_url: fields.source_url.trim(),
        cover_url: fields.cover_url.trim(),
        license: fields.license.trim(),
      };
      if (
        !isPublicLink(details.pdf_url) ||
        !isPublicLink(details.source_url) ||
        (details.cover_url !== '' && !isPublicLink(details.cover_url, true)) ||
        !details.license
      ) {
        setInvalid(true);
        return;
      }
      selected.push({ book, details });
    }
    if (selected.length) {
      setApproved(false);
      setPreview(selected);
    }
  }

  return (
    <Modal open onClose={onClose} title={t('books.share')} closable={false}>
      <h2 className="mb-3 text-lg font-medium">{t('books.share')}</h2>
      {share.data ? (
        <div className="space-y-3">
          <p role="status" className="text-sm">
            {t(share.data.already_published ? 'books.share_published' : 'books.share_done')}
          </p>
          {pullLink && (
            <a
              href={pullLink}
              target="_blank"
              rel="noopener noreferrer"
              className="text-sm text-secondary underline"
            >
              {t('books.share_open_pr')}
            </a>
          )}
          <div className="flex justify-end">
            <Button variant="secondary" onClick={onClose}>
              {t('notes.share_close')}
            </Button>
          </div>
        </div>
      ) : preview ? (
        <div className="space-y-4">
          <p className="text-sm text-text-muted">{t('books.share_review')}</p>
          <ul className="max-h-[40vh] space-y-2 overflow-auto">
            {preview.map(({ book, details }) => (
              <li key={book.id} className="space-y-1 rounded-lg border border-border p-3 text-sm">
                <p className="font-medium">{book.title}</p>
                <dl className="grid grid-cols-[auto_1fr] gap-x-2 gap-y-1 wrap-anywhere">
                  <dt>{t('books.author')}</dt>
                  <dd>{book.author}</dd>
                  <dt>{t('books.uploader')}</dt>
                  <dd>{book.uploader}</dd>
                  {book.category && (
                    <>
                      <dt>{t('books.category')}</dt>
                      <dd>{book.category}</dd>
                    </>
                  )}
                  {book.description && (
                    <>
                      <dt>{t('books.description')}</dt>
                      <dd className="whitespace-pre-wrap">{book.description}</dd>
                    </>
                  )}
                  {fields.map(
                    (field) =>
                      details[field] && (
                        <div key={field} className="contents">
                          <dt>{t(fieldLabels[field])}</dt>
                          <dd>{details[field]}</dd>
                        </div>
                      ),
                  )}
                </dl>
              </li>
            ))}
          </ul>
          <label className="flex items-start gap-2 text-sm">
            <input
              type="checkbox"
              className="mt-1 accent-primary"
              checked={approved}
              disabled={share.isPending}
              onChange={(event) => setApproved(event.target.checked)}
            />
            {t('books.share_acknowledge')}
          </label>
          {status.data?.connected === false && (
            <Link
              href="/settings/"
              target="_blank"
              rel="noopener noreferrer"
              className="block text-sm text-secondary underline"
            >
              {t('notes.share_connect')}
            </Link>
          )}
          {status.isError && (
            <Button variant="secondary" onClick={() => void status.refetch()}>
              {t('error.retry')}
            </Button>
          )}
          {share.isError && (
            <p role="alert" className="text-sm text-risk-attack">
              {share.error instanceof ApiError && share.error.problem.detail
                ? share.error.problem.detail
                : t('books.share_error')}
            </p>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            <Button
              variant="secondary"
              disabled={share.isPending}
              onClick={() => {
                share.reset();
                setPreview(null);
              }}
            >
              {t('books.share_edit')}
            </Button>
            <Button
              disabled={!approved || status.data?.connected !== true || share.isPending}
              onClick={() => share.mutate(preview)}
            >
              {t(share.isPending ? 'books.share_sending' : 'books.share_confirm')}
            </Button>
          </div>
        </div>
      ) : (
        <form className="space-y-4" onSubmit={review}>
          <p className="text-sm text-text-muted">{t('books.share_intro')}</p>
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              variant="secondary"
              size="sm"
              disabled={selectedCount === books.length}
              onClick={() =>
                setSelection((previous) =>
                  Object.fromEntries(
                    shareableBooks.map(({ id }) => [id, previous[id] ?? emptyDetails]),
                  ),
                )
              }
            >
              {t('books.share_all')}
            </Button>
            <Button
              type="button"
              variant="secondary"
              size="sm"
              disabled={!selectedCount}
              onClick={() => {
                setSelection({});
                setInvalid(false);
              }}
            >
              {t('books.share_clear')}
            </Button>
            <span role="status" className="text-sm text-text-muted">
              {t('books.share_selected').replace('{n}', String(selectedCount))}
            </span>
          </div>
          <ul className="max-h-[44vh] space-y-2 overflow-auto">
            {books.map((book) => {
              const details = book.private_only ? undefined : selection[book.id];
              return (
                <li key={book.id} className="rounded-lg border border-border p-3">
                  <label className="flex items-start gap-2 text-sm">
                    <input
                      type="checkbox"
                      className="mt-1 accent-primary"
                      checked={Boolean(details)}
                      disabled={book.private_only}
                      onChange={(event) => toggle(book, event.target.checked)}
                    />
                    <span className="break-words font-medium">{book.title}</span>
                    {!details && (
                      <span className="ml-auto text-xs text-text-muted">
                        {t(book.private_only ? 'books.status_locked' : 'books.share_not_selected')}
                      </span>
                    )}
                  </label>
                  {details && (
                    <div className="mt-3 space-y-2">
                      {fields.map((field) => (
                        <label key={field} className="block space-y-1 text-sm">
                          <span>{t(fieldLabels[field])}</span>
                          <Input
                            type={field === 'license' ? 'text' : 'url'}
                            required={field !== 'cover_url'}
                            maxLength={field === 'license' ? 120 : 2048}
                            value={details[field]}
                            onChange={(event) => {
                              setInvalid(false);
                              setSelection((previous) => ({
                                ...previous,
                                [book.id]: { ...details, [field]: event.target.value },
                              }));
                            }}
                          />
                          {field === 'cover_url' && (
                            <span className="block text-xs text-text-muted">
                              {t('books.share_cover_host')}
                            </span>
                          )}
                        </label>
                      ))}
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
          {invalid && (
            <p role="alert" className="text-sm text-risk-attack">
              {t('books.share_invalid')}
            </p>
          )}
          <div className="flex flex-wrap justify-end gap-2">
            <Button type="button" variant="secondary" onClick={onClose}>
              {t('books.cancel')}
            </Button>
            <Button type="submit" disabled={!selectedCount}>
              {t('books.share_preview')}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  );
}
