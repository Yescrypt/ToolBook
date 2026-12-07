// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import {
  BookOpenText,
  ClipboardCopy,
  Crosshair,
  MousePointerClick,
  Puzzle,
  ShieldAlert,
  WifiOff,
} from 'lucide-react';
import { useI18n } from '@/lib/i18n';
import { useAppVersion } from '@/hooks/useServerHealth';
import { useSections } from '@/hooks/useTools';
import { REPO_URL } from '@/lib/version';
import { Logo } from '@/components/Logo';
import { CountUp } from '@/components/CountUp';
import { SOCIAL_LINKS } from '@/components/SocialLinks';

const PRINCIPLES = [
  { icon: ClipboardCopy, key: 'copy' },
  { icon: WifiOff, key: 'local' },
  { icon: BookOpenText, key: 'explain' },
  { icon: Puzzle, key: 'yours' },
] as const;

const STEPS = [Crosshair, MousePointerClick, ClipboardCopy] as const;

export default function AboutPage() {
  const version = useAppVersion();
  const { t } = useI18n();
  const { data: sections } = useSections();
  const used = (sections ?? []).filter((s) => s.tool_count > 0);
  const tools = used.reduce((n, s) => n + s.tool_count, 0);

  return (
    <div className="relative mx-auto max-w-5xl">
      {/* slow drifting glow behind the hero; frozen for reduced motion */}
      <div
        aria-hidden="true"
        className="tb-about-glow pointer-events-none absolute inset-x-0 -top-24 h-[28rem] overflow-hidden"
      >
        <span className="tb-about-orb tb-about-orb-a" />
        <span className="tb-about-orb tb-about-orb-b" />
      </div>

      <section className="relative flex flex-col items-center pt-10 pb-12 text-center">
        <Logo animated className="h-20 w-20 drop-shadow-[0_0_36px_var(--color-glow)]" />
        <p className="tb-eyebrow mt-6">{t('about.kicker')}</p>
        <h1 className="mt-2 text-4xl font-semibold tracking-tight text-text sm:text-5xl">
          {t('app.name')}
        </h1>
        <p className="mt-4 max-w-2xl text-balance text-text-muted">{t('about.description')}</p>
        <div className="mt-6 flex flex-wrap items-center justify-center gap-2 text-sm">
          <span className="rounded-full border border-border bg-surface/70 px-3 py-1 font-mono text-text">
            v{version}
          </span>
          <span className="rounded-full border border-border bg-surface/70 px-3 py-1 text-text-muted">
            {t('about.license')}
          </span>
        </div>
        <div className="mt-6 flex flex-wrap justify-center gap-3">
          <a
            href={REPO_URL}
            target="_blank"
            rel="noopener noreferrer nofollow"
            className="rounded-full bg-primary px-5 py-2 text-sm font-medium text-primary-fg shadow-[0_0_24px_var(--color-glow)] transition-transform duration-150 hover:-translate-y-0.5"
          >
            {t('about.github')}
          </a>
          <a
            href={`${REPO_URL}/releases`}
            target="_blank"
            rel="noopener noreferrer nofollow"
            className="rounded-full border border-border bg-surface/70 px-5 py-2 text-sm font-medium text-text transition-colors duration-150 hover:border-primary/60"
          >
            {t('about.releases')}
          </a>
        </div>
      </section>

      <dl className="relative grid grid-cols-2 overflow-hidden rounded-xl border border-border bg-surface/70 backdrop-blur sm:grid-cols-4">
        {[
          { v: tools, label: t('about.stat_tools') },
          { v: used.length, label: t('about.stat_sections') },
          { v: 2, label: t('about.stat_langs') },
          { v: 0, label: t('about.stat_telemetry') },
        ].map((s) => (
          <div
            key={s.label}
            className="flex flex-col-reverse items-center gap-1 border-border px-4 py-5 sm:[&:not(:last-child)]:border-r"
          >
            <dt className="text-xs tracking-wider text-text-muted uppercase">{s.label}</dt>
            <dd className="text-3xl font-light text-text tabular-nums">
              <CountUp value={s.v} />
            </dd>
          </div>
        ))}
      </dl>

      <h2 className="tb-eyebrow mt-14 mb-4">{t('about.principles')}</h2>
      <div className="grid gap-4 sm:grid-cols-2">
        {PRINCIPLES.map(({ icon: Icon, key }) => (
          <div
            key={key}
            className="group rounded-xl border border-border bg-surface/60 p-5 transition-colors duration-200 hover:border-primary/50"
          >
            <span className="inline-flex h-10 w-10 items-center justify-center rounded-lg bg-primary/12 text-primary transition-transform duration-200 group-hover:-translate-y-0.5">
              <Icon size={20} aria-hidden="true" />
            </span>
            <h3 className="mt-3 font-medium text-text">{t(`about.p_${key}`)}</h3>
            <p className="mt-1 text-sm text-text-muted">{t(`about.p_${key}_d`)}</p>
          </div>
        ))}
      </div>

      <h2 className="tb-eyebrow mt-14 mb-4">{t('about.how')}</h2>
      <ol className="grid gap-4 sm:grid-cols-3">
        {STEPS.map((Icon, i) => (
          <li key={i} className="relative rounded-xl border border-border bg-surface/60 p-5">
            <span className="absolute top-4 right-4 font-mono text-xs text-text-muted">
              0{i + 1}
            </span>
            <Icon size={20} className="text-secondary" aria-hidden="true" />
            <h3 className="mt-3 font-medium text-text">{t(`about.step${i + 1}`)}</h3>
            <p className="mt-1 text-sm text-text-muted">{t(`about.step${i + 1}_d`)}</p>
          </li>
        ))}
      </ol>

      <div className="mt-14 grid gap-4 md:grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)]">
        <section className="rounded-xl border border-border bg-surface/60 p-5">
          <h2 className="tb-eyebrow">{t('about.made_by')}</h2>
          <p className="mt-3 text-lg font-medium text-text">Omadbek Xusanboyev / Yescrypt</p>
          <p className="mt-1 text-sm text-text-muted">{t('about.author_note')}</p>
          <div className="mt-4 flex flex-wrap gap-2">
            {SOCIAL_LINKS.map((l) => (
              <a
                key={l.key}
                href={l.href}
                target="_blank"
                rel="noopener noreferrer nofollow"
                className="inline-flex items-center gap-2 rounded-full border border-border px-3 py-1.5 text-sm text-text-muted transition-colors duration-150 hover:border-primary/60 hover:text-text"
              >
                <svg
                  viewBox="0 0 24 24"
                  width="14"
                  height="14"
                  fill="currentColor"
                  aria-hidden="true"
                >
                  <path d={l.d} />
                </svg>
                {l.key}
              </a>
            ))}
          </div>
        </section>

        <section className="rounded-xl border border-risk-attack/30 bg-risk-attack/5 p-5">
          <h2 className="flex items-center gap-2 font-medium text-text">
            <ShieldAlert size={18} className="text-risk-attack" aria-hidden="true" />
            {t('about.disclaimer_title')}
          </h2>
          <p className="mt-2 text-sm text-text-muted">{t('disclaimer.body')}</p>
        </section>
      </div>
    </div>
  );
}
