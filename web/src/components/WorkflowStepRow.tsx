// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import { Info, Star } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { langText } from '@/lib/labels';
import { useCommand } from '@/hooks/useCommands';
import {
  useAddFavorite,
  useFavoriteIds,
  useLogHistory,
  useRemoveFavorite,
} from '@/hooks/useFavorites';
import { useActiveTarget } from '@/hooks/useTargets';
import { usePlaceholderDefaults } from '@/hooks/useSettings';
import { fillCommand, splitCommand, valuesFor } from '@/lib/placeholders';
import { useToast } from '@/components/ui/Toast';
import { IconButton } from '@/components/ui/IconButton';
import { Skeleton } from '@/components/ui/Skeleton';
import { CommandInfo } from './CommandInfo';
import type { LangText, WorkflowStep } from '@/lib/types';

function OrderBadge({ order }: { order: number }) {
  return (
    <span className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-surface-2 text-sm font-semibold text-text">
      {order}
    </span>
  );
}

/** Shared copy/highlight body used by both a real command step and an inline one. */
function StepBody({
  commandText,
  note,
  extra,
}: {
  commandText: string;
  note?: LangText;
  extra: React.ReactNode;
}) {
  const { t, lang } = useI18n();
  const { show } = useToast();
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'fallback'>('idle');
  const preRef = useRef<HTMLPreElement>(null);
  const resetTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const activeTarget = useActiveTarget();
  const placeholderDefaults = usePlaceholderDefaults();
  const placeholderValues = valuesFor(activeTarget, placeholderDefaults);
  const segments = splitCommand(commandText, placeholderValues);

  useEffect(() => {
    return () => {
      if (resetTimer.current) clearTimeout(resetTimer.current);
    };
  }, []);

  async function handleCopy() {
    const { filled, unfilled } = fillCommand(commandText, placeholderValues);
    let succeeded = true;
    try {
      await navigator.clipboard.writeText(filled);
      setCopyState('copied');
    } catch {
      succeeded = false;
      const range = document.createRange();
      if (preRef.current) {
        range.selectNodeContents(preRef.current);
        const selection = window.getSelection();
        selection?.removeAllRanges();
        selection?.addRange(range);
      }
      setCopyState('fallback');
    }
    if (resetTimer.current) clearTimeout(resetTimer.current);
    resetTimer.current = setTimeout(() => setCopyState('idle'), 1500);
    if (unfilled.length > 0) show(`{{${unfilled[0]}}} ${t('command.placeholder_unfilled')}`);
    else if (succeeded) show(t('code.copied'));
  }

  const noteText = note ? langText(note, lang) : '';

  return (
    <div className="flex-1 rounded-lg border border-border bg-surface shadow-[var(--shadow-card)]">
      {noteText && <p className="px-4 pt-3 text-sm text-text-muted">{noteText}</p>}
      <div className="flex items-center gap-2 px-4 py-2">
        <pre
          ref={preRef}
          className="flex-1 overflow-x-auto whitespace-pre rounded-md bg-surface-2 px-3 py-2 font-mono text-sm text-text"
        >
          {segments.map((seg, i) =>
            seg.kind === 'text' ? (
              <span key={i}>{seg.text}</span>
            ) : (
              <span
                key={i}
                title={`{{${seg.name}}}`}
                className={
                  seg.filled
                    ? 'text-secondary'
                    : 'text-primary underline decoration-dashed underline-offset-4'
                }
              >
                {seg.text}
              </span>
            ),
          )}
        </pre>
      </div>
      <div className="flex items-center justify-end gap-1 px-3 pb-2">
        {extra}
        <button
          type="button"
          onClick={() => void handleCopy()}
          className="inline-flex h-8 items-center gap-1.5 rounded-md bg-primary px-3 text-sm font-medium text-primary-fg hover:opacity-90"
        >
          {copyState === 'idle' && t('code.copy')}
          {copyState === 'copied' && `✓ ${t('code.copied')}`}
          {copyState === 'fallback' && t('code.copy_fallback')}
        </button>
      </div>
    </div>
  );
}

function WorkflowCommandStep({ id, order, note }: { id: string; order: number; note?: LangText }) {
  const { t } = useI18n();
  const { data: command, isLoading } = useCommand(id);
  const favoriteIds = useFavoriteIds();
  const addFavorite = useAddFavorite();
  const removeFavorite = useRemoveFavorite();
  const logHistory = useLogHistory();
  const [infoOpen, setInfoOpen] = useState(false);

  if (isLoading || !command) {
    return (
      <div className="flex items-start gap-3">
        <OrderBadge order={order} />
        <Skeleton className="h-16 flex-1" />
      </div>
    );
  }

  const isFavorite = favoriteIds.has(command.id);

  return (
    <div className="flex items-start gap-3">
      <OrderBadge order={order} />
      <div className="flex-1 space-y-0">
        <StepBody
          commandText={command.command}
          note={note}
          extra={
            <>
              <IconButton
                aria-label={t(isFavorite ? 'command.unfavorite' : 'command.favorite')}
                aria-pressed={isFavorite}
                onClick={() =>
                  isFavorite ? removeFavorite.mutate(command.id) : addFavorite.mutate(command.id)
                }
                size="sm"
              >
                <Star
                  size={16}
                  fill={isFavorite ? 'currentColor' : 'none'}
                  className={isFavorite ? 'text-primary' : ''}
                />
              </IconButton>
              <IconButton
                aria-label={t('command.info')}
                aria-expanded={infoOpen}
                onClick={() => setInfoOpen((v) => !v)}
                size="sm"
              >
                <Info size={16} />
              </IconButton>
            </>
          }
        />
        {infoOpen && <CommandInfo command={command} />}
      </div>
    </div>
  );
}

function WorkflowInlineStep({ step, order }: { step: WorkflowStep; order: number }) {
  const { lang } = useI18n();
  const title = step.inline?.title ? langText(step.inline.title, lang) : '';
  return (
    <div className="flex items-start gap-3">
      <OrderBadge order={order} />
      <div className="flex-1">
        {title && <p className="mb-1 text-sm font-medium text-text">{title}</p>}
        <StepBody commandText={step.inline?.command ?? ''} note={step.note} extra={null} />
      </div>
    </div>
  );
}

export function WorkflowStepRow({ step }: { step: WorkflowStep }) {
  if (step.command_id)
    return <WorkflowCommandStep id={step.command_id} order={step.order} note={step.note} />;
  return <WorkflowInlineStep step={step} order={step.order} />;
}
