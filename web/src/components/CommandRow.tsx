// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import clsx from 'clsx';
import type { KeyboardEvent } from 'react';
import Link from 'next/link';
import { ToolIcon } from './ToolIcon';
import { Info, Star } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { langText, needsTranslation, riskKey, tagKey } from '@/lib/labels';
import { useAddFavorite, useLogHistory, useRemoveFavorite } from '@/hooks/useFavorites';
import { useReveal } from '@/hooks/useReveal';
import { useActiveTarget } from '@/hooks/useTargets';
import { usePlaceholderDefaults } from '@/hooks/useSettings';
import { useToast } from '@/components/ui/Toast';
import { IconButton } from '@/components/ui/IconButton';
import { RiskBadge } from '@/components/ui/RiskBadge';
import { TagChip } from '@/components/ui/TagChip';
import { CommandInfo } from './CommandInfo';
import { CommandMenu } from './CommandMenu';
import { fillCommand, splitCommand, valuesFor } from '@/lib/placeholders';
import type { Command } from '@/lib/types';

function isTypingTarget(el: EventTarget | null): boolean {
  const tag = (el as HTMLElement | null)?.tagName;
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
}

const RISK_EDGE: Record<Command['risk'], string> = {
  passive: 'bg-risk-passive',
  noisy: 'bg-risk-noisy',
  attack: 'bg-risk-attack',
};

function focusSibling(current: HTMLElement, direction: 1 | -1) {
  const rows = Array.from(document.querySelectorAll<HTMLElement>('[data-command-row]'));
  const index = rows.indexOf(current);
  const next = rows[index + direction];
  next?.focus();
}

export function CommandRow({
  command,
  isFavorite,
  toolSlug,
  toolContext,
}: {
  command: Command;
  isFavorite: boolean;
  /** Owning tool's slug — needed for Edit/Delete regardless of whether the tool badge below is shown. */
  toolSlug: string;
  /** Shown as a link badge when this row is rendered outside its own tool page (search, favorites, history). */
  toolContext?: { slug: string; name: string };
}) {
  const { t, lang } = useI18n();
  const { show } = useToast();
  const [infoOpen, setInfoOpen] = useState(false);
  const [copyState, setCopyState] = useState<'idle' | 'copied' | 'fallback'>('idle');
  const preRef = useRef<HTMLPreElement>(null);
  const revealRef = useReveal<HTMLDivElement>();
  const resetTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const addFavorite = useAddFavorite();
  const removeFavorite = useRemoveFavorite();
  const logHistory = useLogHistory();
  const activeTarget = useActiveTarget();
  const placeholderDefaults = usePlaceholderDefaults();
  const placeholderValues = valuesFor(activeTarget, placeholderDefaults);
  const segments = splitCommand(command.command, placeholderValues);

  useEffect(() => {
    return () => {
      if (resetTimer.current) clearTimeout(resetTimer.current);
    };
  }, []);

  async function handleCopy() {
    // SPEC §7.3: filling only ever happens client-side — the API always
    // returns the raw template.
    const { filled, unfilled } = fillCommand(command.command, placeholderValues);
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
    // Only log a copy that actually reached the clipboard — the fallback
    // path still needs the user to press Ctrl+C themselves.
    if (succeeded) logHistory.mutate(command.id);
    if (unfilled.length > 0) {
      show(`{{${unfilled[0]}}} ${t('command.placeholder_unfilled')}`);
    } else if (succeeded) {
      show(t('code.copied'));
    }
  }

  function handleToggleFavorite() {
    if (isFavorite) removeFavorite.mutate(command.id);
    else addFavorite.mutate(command.id);
  }

  function handleKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    if (isTypingTarget(e.target)) return;
    // A modifier means the browser/OS owns this key (Ctrl/Cmd+C copy,
    // Cmd+F find, …) — never hijack it as a single-letter row shortcut.
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    switch (e.key) {
      case 'j':
        e.preventDefault();
        focusSibling(e.currentTarget, 1);
        break;
      case 'k':
        e.preventDefault();
        focusSibling(e.currentTarget, -1);
        break;
      case 'c':
        e.preventDefault();
        void handleCopy();
        break;
      case 'i':
        e.preventDefault();
        setInfoOpen((v) => !v);
        break;
      case 'f':
        e.preventDefault();
        handleToggleFavorite();
        break;
      case 'Escape':
        setInfoOpen(false);
        break;
      default:
        break;
    }
  }

  const title = langText(command.title, lang) || command.command;
  const translationNeeded = needsTranslation(command.title, lang);

  return (
    <div
      ref={revealRef}
      data-command-row
      data-command-id={command.id}
      tabIndex={0}
      onKeyDown={handleKeyDown}
      className="group relative tb-card rounded-lg border border-border bg-surface shadow-[var(--shadow-card)] transition-[border-color,box-shadow] duration-200 hover:border-primary/40 hover:shadow-lift focus-within:border-primary/50 focus-visible:border-primary/60"
    >
      <span
        aria-hidden="true"
        className={clsx(
          'absolute top-3 bottom-3 left-0 w-[3px] rounded-r-full opacity-70 transition-opacity group-hover:opacity-100',
          RISK_EDGE[command.risk],
        )}
      />
      <div className="flex flex-wrap items-center justify-between gap-2 px-4 pt-3">
        <div className="flex flex-wrap items-center gap-2">
          <RiskBadge risk={command.risk} label={t(riskKey(command.risk))} />
          {toolContext && (
            <Link
              href={`/tool/?slug=${encodeURIComponent(toolContext.slug)}`}
              className="inline-flex min-w-0 max-w-full items-center gap-1.5 rounded-md border border-border bg-surface-2 px-2 py-1 text-xs font-medium text-text hover:text-primary"
            >
              <ToolIcon slug={toolContext.slug} name={toolContext.name} lazy size={16} />
              <span className="truncate">{toolContext.name}</span>
            </Link>
          )}
          <span className="min-w-0 wrap-anywhere font-medium text-text">{title}</span>
          {translationNeeded && (
            <TagChip className="text-text-muted">{t('translation.needed')}</TagChip>
          )}
        </div>
        <div className="flex flex-wrap gap-1.5">
          {command.tags?.map((tag) => (
            <TagChip key={tag}>{t(tagKey(tag))}</TagChip>
          ))}
        </div>
      </div>

      <div className="flex items-start px-4 py-2">
        <span
          aria-hidden="true"
          className="select-none rounded-l-md border-r border-border/60 bg-surface-2 py-2 pr-2 pl-3 font-mono text-sm text-primary"
        >
          $
        </span>
        <pre
          ref={preRef}
          className="min-w-0 flex-1 overflow-x-auto whitespace-pre rounded-r-md bg-surface-2 px-3 py-2 font-mono text-sm text-text"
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

      <div className="flex items-center justify-end gap-1 px-3 pb-2 print:hidden">
        <IconButton
          aria-label={t(isFavorite ? 'command.unfavorite' : 'command.favorite')}
          aria-pressed={isFavorite}
          onClick={handleToggleFavorite}
          size="sm"
        >
          <Star
            size={16}
            fill={isFavorite ? 'currentColor' : 'none'}
            className={isFavorite ? 'text-primary' : ''}
          />
        </IconButton>
        <button
          type="button"
          aria-expanded={infoOpen}
          onClick={() => setInfoOpen((v) => !v)}
          className="inline-flex h-8 items-center gap-1.5 rounded-md border border-border bg-surface-2 px-3 text-sm font-medium text-text hover:border-primary"
        >
          <Info size={15} aria-hidden="true" />
          {t('command.info')}
        </button>
        <button
          type="button"
          onClick={() => void handleCopy()}
          className="inline-flex h-8 items-center gap-1.5 rounded-md bg-primary px-3 text-sm font-medium text-primary-fg hover:opacity-90"
        >
          {copyState === 'idle' && t('code.copy')}
          {copyState === 'copied' && `✓ ${t('code.copied')}`}
          {copyState === 'fallback' && t('code.copy_fallback')}
        </button>
        <CommandMenu command={command} toolSlug={toolSlug} />
      </div>

      {/* shortcut: no open/close animation yet (SPEC §10.5 wants <=150ms) —
          revisit once a project-wide motion utility exists. */}
      {infoOpen && <CommandInfo command={command} />}
    </div>
  );
}
