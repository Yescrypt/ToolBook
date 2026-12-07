// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useCallback } from 'react';

const STAGGER_MS = 45;
const MAX_STAGGER_STEPS = 8;

let observer: IntersectionObserver | null = null;

function getObserver(): IntersectionObserver {
  observer ??= new IntersectionObserver(
    (entries) => {
      let step = 0;
      for (const entry of entries) {
        if (!entry.isIntersecting) continue;
        const el = entry.target as HTMLElement;
        el.style.transitionDelay = `${Math.min(step, MAX_STAGGER_STEPS) * STAGGER_MS}ms`;
        el.dataset.reveal = 'in';
        step++;
        observer?.unobserve(el);
      }
    },
    { rootMargin: '0px 0px -6% 0px', threshold: 0.05 },
  );
  return observer;
}

/**
 * Returns a ref callback that "tilts in" its element the first time it
 * scrolls into view. Elements are only hidden once this runs in the
 * browser, so server HTML and reduced-motion users always see content.
 */
export function useReveal<T extends HTMLElement>() {
  return useCallback((el: T | null) => {
    if (!el || typeof IntersectionObserver === 'undefined') return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    if (el.dataset.reveal === 'in') return;
    el.dataset.reveal = 'pending';
    getObserver().observe(el);
  }, []);
}
