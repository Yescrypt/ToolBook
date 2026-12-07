// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useState } from 'react';
import { useI18n } from '@/lib/i18n';
import { Logo } from '@/components/Logo';

// Once per browser session: every `toolbook` launch opens a fresh tab, reloads don't replay it.
const SEEN_KEY = 'toolbook.intro_seen';
const NAME = 'ToolBook';
const WORDS = ['RECON', 'SCAN', 'EXPLOIT', 'REPORT'];
// Background texture only — placeholders, never real targets.
const LINES = [
  'nmap -sC -sV -p- {IP}',
  'ffuf -u http://{IP}/FUZZ -w words.txt',
  'gobuster dir -u http://{DOMAIN} -w common.txt',
  'hydra -l {USER} -P rockyou.txt ssh://{IP}',
  'sqlmap -u "http://{DOMAIN}/?id=1" --batch',
  'nxc smb {IP} -u {USER} -p pass',
  'curl -sI http://{DOMAIN}',
  'john --wordlist=rockyou.txt hash.txt',
  'tcpdump -i {IFACE} -w cap.pcap',
  'ssh {USER}@{IP}',
];
const TOTAL_MS = 6000; // keep in step with the .tb-intro-* delays in globals.css

/**
 * Launch intro: a short, button-less motion piece (~6 s) — a counting loader,
 * the pentest phases flashing in giant type over streaming commands, the logo
 * and name, the authorized-use line, then a curtain split into the app.
 * Click or any key skips; reduced motion skips it entirely.
 */
export function Intro() {
  const { t } = useI18n();
  const [show, setShow] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [count, setCount] = useState(0);

  useEffect(() => {
    // storage is unknown at build time; start hidden on both sides, then sync
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduce || window.sessionStorage.getItem(SEEN_KEY) === '1') return;
    window.sessionStorage.setItem(SEEN_KEY, '1');
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setShow(true);
  }, []);

  useEffect(() => {
    if (!show) return;
    const t0 = performance.now();
    let raf = 0;
    const tick = (now: number) => {
      const p = Math.min(1, (now - t0) / 1100);
      setCount(Math.round(100 * (1 - (1 - p) ** 3)));
      if (p < 1) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    const done = window.setTimeout(() => setShow(false), TOTAL_MS);
    const skip = () => {
      setLeaving(true);
      window.setTimeout(() => setShow(false), 500);
    };
    window.addEventListener('keydown', skip, { once: true });
    window.addEventListener('pointerdown', skip, { once: true });
    return () => {
      cancelAnimationFrame(raf);
      window.clearTimeout(done);
      window.removeEventListener('keydown', skip);
      window.removeEventListener('pointerdown', skip);
    };
  }, [show]);

  if (!show) return null;

  return (
    <div className={leaving ? 'tb-intro tb-intro-out' : 'tb-intro'} aria-hidden="true">
      <div className="tb-intro-half tb-intro-half-top" />
      <div className="tb-intro-half tb-intro-half-bot" />

      <div className="tb-intro-stage">
        <div className="tb-intro-lines font-mono">
          {[0, 1, 2].map((col) => (
            <div key={col} className="tb-intro-col" style={{ animationDelay: `${-col * 2.3}s` }}>
              {[...LINES, ...LINES, ...LINES, ...LINES].map((_, i) => (
                <p key={i}>
                  <span className="text-[#F5CB76]">$</span> {LINES[(i + col * 3) % LINES.length]}
                </p>
              ))}
            </div>
          ))}
        </div>

        <div className="tb-intro-loader font-mono">
          <span className="tb-intro-count">{String(count).padStart(3, '0')}</span>
          <span className="tb-intro-bar" />
        </div>

        {WORDS.map((w, i) => (
          <div key={w} className="tb-intro-word-wrap">
            <span className="tb-intro-word" style={{ animationDelay: `${1300 + i * 420}ms` }}>
              {w}
            </span>
          </div>
        ))}

        <div className="tb-intro-brand">
          <div className="tb-intro-logo">
            <Logo animated className="h-24 w-24 rounded-[22px]" />
          </div>
          <h1 className="mt-6 text-6xl font-bold tracking-tight text-white sm:text-7xl">
            {NAME.split('').map((ch, i) => (
              <span key={i} className="tb-intro-letter" style={{ animationDelay: `${3250 + i * 55}ms` }}>
                {ch}
              </span>
            ))}
          </h1>
          <p className="tb-intro-tag mt-3 text-base text-[#9fb0c8]">{t('intro.tagline')}</p>
          <p className="tb-intro-legal mt-8 font-mono text-[11px] tracking-[0.25em] text-[#F5CB76]/80 uppercase">
            {t('disclaimer.title')}
          </p>
        </div>
      </div>
    </div>
  );
}
