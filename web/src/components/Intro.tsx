// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useRef, useState } from 'react';
import clsx from 'clsx';
import { ShieldCheck } from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import type { Lang } from '@/lib/i18n';
import { Logo } from '@/components/Logo';

// Same key the old disclaimer modal used, so people who already agreed skip the intro.
const STORAGE_KEY = 'toolbook.disclaimer_accepted';
const PROMPT = 'toolbook start';
const NAME = 'ToolBook';
// Native names on purpose: each option reads in its own language.
const LANG_NAMES: Record<Lang, string> = { uz: "O'zbekcha", en: 'English' };

/**
 * First-run intro: a terminal types the start command, the logo opens, the name
 * rises letter by letter, then the language choice and the authorized-use
 * agreement appear. Pressing Start stores the agreement and fades into the app.
 * Timing lives in the .tb-intro-* rules in globals.css; reduced motion skips it.
 */
export function Intro() {
  const { t, lang, setLang } = useI18n();
  const [show, setShow] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [skipped, setSkipped] = useState(false);
  const [typed, setTyped] = useState(0);
  const startRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    // localStorage is unknown at build time; start hidden on both sides, then sync.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setShow(window.localStorage.getItem(STORAGE_KEY) !== '1');
  }, []);

  useEffect(() => {
    if (!show || skipped || typed >= PROMPT.length) return;
    const id = window.setTimeout(() => setTyped((n) => n + 1), typed === 0 ? 350 : 55);
    return () => window.clearTimeout(id);
  }, [show, skipped, typed]);

  useEffect(() => {
    if (!show) return;
    const id = window.setTimeout(() => startRef.current?.focus(), skipped ? 0 : 2900);
    return () => window.clearTimeout(id);
  }, [show, skipped]);

  if (!show) return null;

  function skip() {
    setSkipped(true);
    setTyped(PROMPT.length);
  }

  function start() {
    window.localStorage.setItem(STORAGE_KEY, '1');
    setLeaving(true);
    window.setTimeout(() => setShow(false), 650);
  }

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="tb-intro-title"
      className={clsx('tb-intro', skipped && 'tb-intro-skipped', leaving && 'tb-intro-out')}
    >
      <div className="tb-intro-grid" aria-hidden="true" />
      <div className="tb-intro-glow" aria-hidden="true" />

      {!leaving && !skipped && (
        <button type="button" onClick={skip} className="tb-intro-skip-btn">
          {t('intro.skip')}
        </button>
      )}

      <div className="relative flex w-full max-w-xl flex-col items-center px-6 text-center">
        <p className="tb-intro-term font-mono text-sm text-[#9fb0c8]" aria-hidden="true">
          <span className="text-[#F5CB76]">$</span> {PROMPT.slice(0, typed)}
          <span className="tb-intro-caret" />
        </p>

        <div className="tb-intro-logo">
          <Logo animated className="h-24 w-24 rounded-[22px]" />
        </div>

        <h1
          id="tb-intro-title"
          className="mt-6 text-5xl font-bold tracking-tight text-white sm:text-6xl"
          aria-label={NAME}
        >
          {NAME.split('').map((ch, i) => (
            <span
              key={i}
              aria-hidden="true"
              className="tb-intro-letter"
              style={{ animationDelay: skipped ? '0ms' : `${1250 + i * 55}ms` }}
            >
              {ch}
            </span>
          ))}
        </h1>
        <p className="tb-intro-tag mt-3 text-base text-[#9fb0c8]">{t('intro.tagline')}</p>

        <div className="tb-intro-panel mt-10 w-full">
          <p className="mb-3 text-xs font-medium tracking-widest text-[#7d8ba1] uppercase">
            {t('disclaimer.choose_language')}
          </p>
          <div className="grid grid-cols-2 gap-3">
            {(['uz', 'en'] as Lang[]).map((candidate) => (
              <button
                key={candidate}
                type="button"
                aria-pressed={lang === candidate}
                onClick={() => setLang(candidate)}
                className={clsx('tb-intro-lang', lang === candidate && 'tb-intro-lang-on')}
              >
                <span className="font-mono text-xs text-[#F5CB76]">{candidate.toUpperCase()}</span>
                <span className="text-base font-semibold text-white">{LANG_NAMES[candidate]}</span>
              </button>
            ))}
          </div>

          <div className="mt-5 flex gap-3 rounded-xl border border-white/10 bg-white/[0.03] p-4 text-left">
            <ShieldCheck className="mt-0.5 h-5 w-5 shrink-0 text-[#F5CB76]" aria-hidden="true" />
            <div>
              <p className="text-sm font-semibold text-white">{t('disclaimer.title')}</p>
              <p className="mt-1 text-xs leading-relaxed text-[#9fb0c8]">{t('disclaimer.body')}</p>
            </div>
          </div>

          <button ref={startRef} type="button" onClick={start} className="tb-intro-start">
            {t('intro.start')}
          </button>
          <p className="mt-2 text-xs text-[#7d8ba1]">{t('intro.agree_note')}</p>
        </div>
      </div>
    </div>
  );
}
