// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 outis (Yescrypt). MIT License.

'use client';

import { useEffect, useState } from 'react';
import { useI18n } from '@/lib/i18n';
import type { Lang } from '@/lib/i18n';
import { Modal } from '@/components/ui/Modal';

const STORAGE_KEY = 'toolbook.disclaimer_accepted';

// shortcut: acceptance lives in localStorage only until GET/PUT /settings
// exists (SPEC §8.4, P2) to persist settings.disclaimer_accepted server-side.
export function DisclaimerModal() {
  const { t, lang, setLang } = useI18n();
  const [accepted, setAccepted] = useState(true);

  useEffect(() => {
    // Reads localStorage after mount, deliberately: unknown at build/SSR
    // time, so rendering "accepted" first on both client and server avoids
    // a hydration mismatch, then syncs to the real stored choice.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setAccepted(window.localStorage.getItem(STORAGE_KEY) === '1');
  }, []);

  function accept() {
    window.localStorage.setItem(STORAGE_KEY, '1');
    setAccepted(true);
  }

  return (
    <Modal open={!accepted} onClose={() => {}} closable={false} title={t('disclaimer.title')}>
      <h2 className="mb-3 text-lg font-semibold text-text">{t('disclaimer.title')}</h2>
      <p className="mb-4 text-sm text-text-muted">{t('disclaimer.body')}</p>
      <div className="mb-4 flex items-center gap-2 text-sm text-text-muted">
        {t('disclaimer.choose_language')}:
        {(['uz', 'en'] as Lang[]).map((candidate) => (
          <button
            key={candidate}
            type="button"
            aria-pressed={lang === candidate}
            onClick={() => setLang(candidate)}
            className={
              lang === candidate
                ? 'rounded-sm bg-primary px-2 py-1 text-primary-fg'
                : 'rounded-sm px-2 py-1 hover:text-text'
            }
          >
            {t(`lang.${candidate}`)}
          </button>
        ))}
      </div>
      <button
        type="button"
        onClick={accept}
        className="h-10 w-full rounded-md bg-primary px-4 font-medium text-primary-fg hover:opacity-90"
      >
        {t('disclaimer.accept')}
      </button>
    </Modal>
  );
}
