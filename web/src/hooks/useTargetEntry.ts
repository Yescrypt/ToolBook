// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useState } from 'react';
import { useI18n } from '@/lib/i18n';
import { detectTargetKind, normalizeTargetValue, validateTargetValue } from '@/lib/placeholders';
import { useAddTarget, useTargets } from '@/hooks/useTargets';
import type { Target, TargetKind } from '@/lib/types';

export type KindChoice = 'auto' | Exclude<TargetKind, 'file'>;

/**
 * Shared add-target logic for the /targets page and the topbar quick-add:
 * "auto" kind detection, canonical value normalization, translated client
 * errors, and the server's rejection surfaced instead of failing silently.
 */
export function useTargetEntry() {
  const { t } = useI18n();
  const add = useAddTarget();
  const { data: existing } = useTargets();
  const [choice, setChoice] = useState<KindChoice>('auto');
  const [value, setValue] = useState('');
  const [error, setError] = useState<string | null>(null);

  const detected = detectTargetKind(value);
  const effectiveKind: TargetKind | null = choice === 'auto' ? detected : choice;

  function updateValue(next: string) {
    setValue(next);
    setError(null);
  }

  function updateChoice(next: KindChoice) {
    setChoice(next);
    setError(null);
  }

  function submit(onAdded?: (target: Target) => void) {
    if (!value.trim()) {
      setError(t('target.err.empty'));
      return;
    }
    if (!effectiveKind) {
      setError(t('target.err.unknown'));
      return;
    }
    const normalized = normalizeTargetValue(effectiveKind, value);
    const err = validateTargetValue(effectiveKind, normalized);
    if (err) {
      setError(t(`target.err.${err}`));
      return;
    }
    const dup = existing?.find((x) => x.kind === effectiveKind && x.value === normalized);
    if (dup) {
      setValue('');
      onAdded?.(dup);
      return;
    }
    add.mutate(
      { kind: effectiveKind, value: normalized },
      {
        onSuccess: (created) => {
          setValue('');
          setError(null);
          onAdded?.(created);
        },
        onError: () => setError(t('target.err.rejected')),
      },
    );
  }

  return {
    choice,
    setChoice: updateChoice,
    value,
    setValue: updateValue,
    detected,
    error,
    submit,
    pending: add.isPending,
  };
}
