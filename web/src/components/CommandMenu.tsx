// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import Link from 'next/link';
import { Copy, MoreVertical, Pencil, Trash2 } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useDeleteCommand } from '@/hooks/useCommands';
import { useToast } from '@/components/ui/Toast';
import { IconButton } from '@/components/ui/IconButton';
import type { Command } from '@/lib/types';

// SPEC §9.4's context menu (⋯): Edit, Delete, Copy ID. "Dublikat yaratish"
// is deferred — not needed for this pass.
export function CommandMenu({ command, toolSlug }: { command: Command; toolSlug: string }) {
  const { t } = useI18n();
  const { show } = useToast();
  const [open, setOpen] = useState(false);
  const remove = useDeleteCommand(toolSlug);

  function close() {
    setOpen(false);
  }

  function handleDelete() {
    close();
    if (window.confirm(t('command.delete_confirm'))) remove.mutate(command.id);
  }

  function handleCopyId() {
    close();
    void navigator.clipboard.writeText(command.id);
    show(t('code.copied'));
  }

  return (
    <div className="relative">
      <IconButton
        aria-label={t('command.menu')}
        aria-expanded={open}
        size="sm"
        onClick={() => setOpen((v) => !v)}
      >
        <MoreVertical size={16} />
      </IconButton>
      {open && (
        <>
          <button
            type="button"
            tabIndex={-1}
            aria-hidden="true"
            onClick={close}
            className="fixed inset-0 z-10 cursor-default"
          />
          <div className="absolute right-0 top-full z-20 mt-1 w-44 rounded-md border border-border bg-surface py-1 shadow-[var(--shadow-card)]">
            <Link
              href={`/edit?id=${encodeURIComponent(command.id)}&tool=${encodeURIComponent(toolSlug)}`}
              onClick={close}
              className="flex items-center gap-2 px-3 py-2 text-sm text-text hover:bg-surface-2"
            >
              <Pencil size={14} aria-hidden="true" />
              {t('command.edit')}
            </Link>
            <button
              type="button"
              onClick={handleCopyId}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-text hover:bg-surface-2"
            >
              <Copy size={14} aria-hidden="true" />
              {t('command.copy_id')}
            </button>
            <button
              type="button"
              onClick={handleDelete}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-risk-attack hover:bg-surface-2"
            >
              <Trash2 size={14} aria-hidden="true" />
              {t('form.delete')}
            </button>
          </div>
        </>
      )}
    </div>
  );
}
