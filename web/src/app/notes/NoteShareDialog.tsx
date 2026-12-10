// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import Link from 'next/link';
import { useState } from 'react';
import { Button } from '@/components/ui/Button';
import { Modal } from '@/components/ui/Modal';
import { useNoteSharePreview, useShareNote } from '@/hooks/useNotes';
import { useSyncStatus } from '@/hooks/useSync';
import { ApiError } from '@/lib/api';
import { useI18n } from '@/lib/i18n';

export function NoteShareDialog({ id, onClose }: { id: number; onClose: () => void }) {
  const { t } = useI18n();
  const preview = useNoteSharePreview(id);
  const status = useSyncStatus(true);
  const share = useShareNote(id);
  const [approvedRevision, setApprovedRevision] = useState<string | null>(null);
  const current = preview.data;
  const approved = current !== undefined && current.revision === approvedRevision;
  const connected = status.data?.connected === true;

  function submit() {
    if (!connected || !current || !approved || share.isPending) return;
    share.mutate(current.revision, {
      onError: (error) => {
        if (error instanceof ApiError && error.status === 409) {
          setApprovedRevision(null);
          void preview.refetch();
        }
      },
    });
  }

  return (
    <Modal open onClose={onClose} title={t('notes.share')} closable={!share.isPending}>
      <div className="space-y-4">
        <h2 className="text-lg font-medium text-text">{t('notes.share')}</h2>
        {share.data ? (
          <div className="space-y-3">
            <p role="status" className="text-sm text-text">
              {t(share.data.already_published ? 'notes.share_published' : 'notes.share_done')}
            </p>
            {share.data.pr_url && (
              <a
                href={share.data.pr_url}
                target="_blank"
                rel="noopener noreferrer"
                className="text-sm text-secondary underline"
              >
                {t('notes.share_open_pr')}
              </a>
            )}
          </div>
        ) : (
          <>
            <p className="text-sm text-text-muted">{t('notes.share_public')}</p>
            {preview.isPending && <p role="status">{t('notes.share_loading')}</p>}
            {preview.isError && (
              <Button variant="secondary" onClick={() => void preview.refetch()}>
                {t('error.retry')}
              </Button>
            )}
            {current && !preview.isError && (
              <>
                <p className="break-all text-sm text-text-muted">
                  {t('notes.share_destination').replace('{repo}', current.upstream).replace('{branch}', current.base)}
                </p>
                <pre className="max-h-[34vh] overflow-auto rounded-md bg-surface-2 p-3 text-xs whitespace-pre-wrap wrap-break-word">
                  {current.markdown}
                </pre>
                {connected && (
                  <label className="flex items-start gap-2 text-sm text-text">
                    <input
                      type="checkbox"
                      className="mt-1 accent-primary"
                      checked={approved}
                      disabled={share.isPending || preview.isFetching}
                      onChange={(event) => setApprovedRevision(event.target.checked ? current.revision : null)}
                    />
                    {t('notes.share_acknowledge')}
                  </label>
                )}
              </>
            )}
            {status.data?.connected === false && (
              <Link href="/settings/" className="text-sm text-secondary underline">
                {t('notes.share_connect')}
              </Link>
            )}
            {share.isError && (
              <p role="alert" className="text-sm text-risk-attack">
                {share.error instanceof ApiError && share.error.problem.detail
                  ? share.error.problem.detail
                  : t('notes.share_error')}
              </p>
            )}
          </>
        )}
        <div className="flex flex-wrap justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={share.isPending}>
            {t(share.data ? 'notes.share_close' : 'notes.cancel')}
          </Button>
          {!share.data && connected && (
            <Button onClick={submit} disabled={!approved || preview.isFetching || preview.isError || share.isPending}>
              {t(share.isPending ? 'notes.share_sending' : 'notes.share_confirm')}
            </Button>
          )}
        </div>
      </div>
    </Modal>
  );
}
