// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { createContext, useCallback, useContext, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import Link from 'next/link';
import clsx from 'clsx';
import { CircleAlert, CircleCheck, Info, Sparkles, X } from 'lucide-react';
import { useI18n } from '@/lib/i18n';

export type ToastVariant = 'success' | 'error' | 'info' | 'new';

export interface ToastOptions {
  variant?: ToastVariant;
  /** Bold first line; the message becomes the smaller second line. */
  title?: string;
  /** Optional button (link or callback) shown inside the toast. */
  action?: { label: string; href?: string; onClick?: () => void };
  /** Milliseconds; defaults to 3.5 s (6 s for "new" and error toasts). */
  duration?: number;
}

type ToastItem = { id: number; message: string } & ToastOptions;

type ToastContextValue = {
  show: (message: string, options?: ToastOptions) => void;
  success: (message: string, options?: Omit<ToastOptions, 'variant'>) => void;
  error: (message: string, options?: Omit<ToastOptions, 'variant'>) => void;
  info: (message: string, options?: Omit<ToastOptions, 'variant'>) => void;
  /** Highlighted "something new arrived" toast. */
  news: (message: string, options?: Omit<ToastOptions, 'variant'>) => void;
};

const ToastContext = createContext<ToastContextValue | null>(null);

const STYLE: Record<ToastVariant, { icon: typeof Info; color: string }> = {
  success: { icon: CircleCheck, color: 'var(--color-risk-passive)' },
  error: { icon: CircleAlert, color: 'var(--color-risk-attack)' },
  info: { icon: Info, color: 'var(--color-secondary)' },
  new: { icon: Sparkles, color: 'var(--color-primary)' },
};

function ToastCard({ item, onDone }: { item: ToastItem; onDone: (id: number) => void }) {
  const { t } = useI18n();
  const variant = item.variant ?? 'success';
  const { icon: Icon, color } = STYLE[variant];
  const duration = item.duration ?? (variant === 'new' || variant === 'error' ? 6000 : 3500);
  return (
    <div
      role={variant === 'error' ? 'alert' : 'status'}
      className="tb-toast shadow-lift pointer-events-auto relative w-[min(24rem,calc(100vw-2rem))] overflow-hidden rounded-lg border border-border bg-surface-2 text-text"
    >
      <div className="flex items-start gap-3 p-3.5 pr-9">
        <span
          className={clsx(
            'mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-full',
            variant === 'new' && 'tb-toast-pulse',
          )}
          style={{ color, background: `color-mix(in srgb, ${color} 16%, transparent)` }}
        >
          <Icon size={18} aria-hidden="true" />
        </span>
        <div className="min-w-0 flex-1">
          {item.title && <p className="text-sm font-semibold">{item.title}</p>}
          <p className={clsx('text-sm', item.title ? 'text-text-muted' : 'pt-1 text-text')}>
            {item.message}
          </p>
          {item.action &&
            (item.action.href ? (
              <Link
                href={item.action.href}
                onClick={() => onDone(item.id)}
                className="mt-2 inline-block text-sm font-medium hover:underline"
                style={{ color }}
              >
                {item.action.label} →
              </Link>
            ) : (
              <button
                type="button"
                onClick={() => {
                  item.action?.onClick?.();
                  onDone(item.id);
                }}
                className="mt-2 text-sm font-medium hover:underline"
                style={{ color }}
              >
                {item.action.label} →
              </button>
            ))}
        </div>
      </div>
      <button
        type="button"
        aria-label={t('modal.close')}
        onClick={() => onDone(item.id)}
        className="absolute top-2 right-2 rounded p-1 text-text-muted hover:bg-border/40 hover:text-text"
      >
        <X size={14} aria-hidden="true" />
      </button>
      {/* The bar's animation ends exactly when the toast should go; hovering pauses it. */}
      <span
        aria-hidden="true"
        className="tb-toast-bar absolute inset-x-0 bottom-0 h-0.5 origin-left"
        style={{ background: color, animationDuration: `${duration}ms` }}
        onAnimationEnd={() => onDone(item.id)}
      />
    </div>
  );
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([]);
  const nextId = useRef(0);

  const done = useCallback((id: number) => {
    setItems((prev) => prev.filter((item) => item.id !== id));
  }, []);

  const show = useCallback((message: string, options?: ToastOptions) => {
    const id = nextId.current++;
    setItems((prev) => [...prev.slice(-3), { id, message, ...options }]);
  }, []);

  const value = useMemo<ToastContextValue>(
    () => ({
      show,
      success: (m, o) => show(m, { ...o, variant: 'success' }),
      error: (m, o) => show(m, { ...o, variant: 'error' }),
      info: (m, o) => show(m, { ...o, variant: 'info' }),
      news: (m, o) => show(m, { ...o, variant: 'new' }),
    }),
    [show],
  );

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        aria-live="polite"
        className="pointer-events-none fixed right-4 bottom-4 z-50 flex flex-col items-end gap-2 max-sm:right-1/2 max-sm:translate-x-1/2"
      >
        {items.map((item) => (
          <ToastCard key={item.id} item={item} onDone={done} />
        ))}
      </div>
    </ToastContext.Provider>
  );
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error('useToast must be used within <ToastProvider>');
  }
  return ctx;
}
