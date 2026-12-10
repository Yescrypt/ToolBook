// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { Hash, Maximize2, Minus, Plus, StickyNote } from 'lucide-react';
import type { Note } from '@/lib/types';
import { tagDotColor } from '@/lib/tagColor';
import { useI18n } from '@/lib/i18n';
import {
  buildGraph,
  contentBounds,
  estimateCanvasSize,
  hydratePositions,
  seedPositions,
  stepSimulation,
  type GNode,
  type GPos,
} from './graph';

interface View {
  x: number;
  y: number;
  k: number;
}

const MIN_K = 0.3;
const MAX_K = 4;
const FIT_MAX_K = 1.8;
const FIT_PAD_TOP = 26;
const FIT_PAD = 40;
const CLICK_SLOP = 4; // px of pointer movement still counted as a click, not a drag

export function NotesGraph({
  notes,
  activeTag,
  query,
  onToggleTag,
  onOpenNote,
}: {
  notes: Note[];
  activeTag: string | undefined;
  query: string;
  onToggleTag: (tag: string) => void;
  onOpenNote: (note: Note) => void;
}) {
  const { t } = useI18n();
  const needle = query.trim().toLowerCase();
  // Search dims non-matching notes instead of removing them, so typing never
  // reshuffles the layout.
  const matches = (note: Note) =>
    (!activeTag || note.tags.includes(activeTag)) &&
    (!needle ||
      note.title.toLowerCase().includes(needle) ||
      note.body.toLowerCase().includes(needle) ||
      note.tags.some((tag) => tag.toLowerCase().includes(needle)));
  const hasNotes = notes.length > 0;
  const boxRef = useRef<HTMLDivElement>(null);
  const nodeEls = useRef(new Map<string, HTMLButtonElement>());
  const lineEls = useRef(new Map<string, SVGLineElement>());
  const [focused, setFocused] = useState<string | null>(null);
  const [view, setView] = useState<View>({ x: 0, y: 0, k: 1 });
  // Once the user takes the camera into their own hands (wheel zoom, +/-
  // buttons, or dragging the background), the live auto-fit below backs off
  // so it never fights their pan/zoom; the "Fit" button still works on demand.
  const userAdjustedView = useRef(false);
  const dragging = useRef<{ node: GNode; moved: boolean; startX: number; startY: number } | null>(
    null,
  );

  const { nodes, edges } = useMemo(() => buildGraph(notes), [notes]);
  const size = useMemo(() => estimateCanvasSize(nodes.length), [nodes.length]);
  const byId = useMemo(() => new Map(nodes.map((n) => [n.id, n])), [nodes]);
  const index = useMemo(() => new Map(nodes.map((n, i) => [n.id, i])), [nodes]);

  const alphaRef = useRef(1);
  const frameRef = useRef<number | null>(null);
  // Last known position per node id, kept across rebuilds so a genuinely new
  // note (one more node) doesn't reshuffle everyone else's spot — only the
  // new node gets freshly seeded.
  const posCache = useRef(new Map<string, GPos>());

  const writeDom = () => {
    for (const n of nodes) {
      posCache.current.set(n.id, { x: n.x, y: n.y, vx: n.vx, vy: n.vy });
      const el = nodeEls.current.get(n.id);
      if (el) el.style.transform = `translate(${n.x}px, ${n.y}px) translate(-50%, -50%)`;
    }
    for (const e of edges) {
      const line = lineEls.current.get(`${e.a}>${e.b}`);
      const a = byId.get(e.a);
      const b = byId.get(e.b);
      if (line && a && b) {
        line.setAttribute('x1', String(a.x));
        line.setAttribute('y1', String(a.y));
        line.setAttribute('x2', String(b.x));
        line.setAttribute('y2', String(b.y));
      }
    }
  };

  const ensureRunning = () => {
    if (frameRef.current !== null) return;
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      if (dragging.current) {
        const node = dragging.current.node;
        node.x = node.fx ?? node.x;
        node.y = node.fy ?? node.y;
        writeDom();
      }
      return;
    }
    let frame = 0;
    const tick = () => {
      if (alphaRef.current <= 0.002) {
        frameRef.current = null;
        if (!userAdjustedView.current && !dragging.current) fit();
        return;
      }
      stepSimulation(nodes, edges, index, size.width, size.height, alphaRef.current);
      alphaRef.current *= 0.975;
      writeDom();
      if (++frame % 4 === 0 && !userAdjustedView.current && !dragging.current) fit();
      frameRef.current = requestAnimationFrame(tick);
    };
    frameRef.current = requestAnimationFrame(tick);
  };

  const reheat = (amount = 0.6) => {
    alphaRef.current = Math.max(alphaRef.current, amount);
    ensureRunning();
  };

  // Fits the view to whatever the layout actually occupies (not to the
  // nominal canvas, which is sized generously for the physics to have room
  // to work in and would leave a sparse graph looking lost in empty space).
  // A small fixed pad keeps a sliver of background grabbable for panning.
  const fit = () => {
    const box = boxRef.current;
    if (!box || nodes.length === 0) return;
    const { minX, minY, maxX, maxY } = contentBounds(nodes);
    const contentW = Math.max(1, maxX - minX);
    const contentH = Math.max(1, maxY - minY);
    const availW = box.clientWidth - FIT_PAD * 2;
    const availH = box.clientHeight - FIT_PAD_TOP - FIT_PAD;
    const k = Math.min(FIT_MAX_K, Math.max(MIN_K, Math.min(availW / contentW, availH / contentH)));
    const cx = (minX + maxX) / 2;
    const cy = (minY + maxY) / 2;
    setView({
      k,
      x: FIT_PAD + availW / 2 - cx * k,
      y: FIT_PAD_TOP + availH / 2 - cy * k,
    });
  };

  // Hydrate known nodes from their last position, seed only the genuinely
  // new ones, and drop cache entries for notes/tags that no longer exist —
  // this is also what makes a fresh graph visibly self-organize on open,
  // without reshuffling everything every time one note is added. Only
  // auto-fits the view once per mount, so adding a note later doesn't yank
  // the user's own pan/zoom out from under them.
  useLayoutEffect(() => {
    const ids = new Set(nodes.map((n) => n.id));
    for (const id of posCache.current.keys()) {
      if (!ids.has(id)) posCache.current.delete(id);
    }
    const fresh = hydratePositions(nodes, posCache.current);
    if (fresh.length > 0) seedPositions(fresh, size.width, size.height);
    alphaRef.current = Math.max(alphaRef.current, fresh.length === nodes.length ? 1 : 0.5);
    writeDom();
    if (!userAdjustedView.current) fit();
    ensureRunning();
    const resize = new ResizeObserver(() => {
      if (!userAdjustedView.current) fit();
    });
    if (boxRef.current) resize.observe(boxRef.current);
    return () => {
      resize.disconnect();
      if (frameRef.current !== null) cancelAnimationFrame(frameRef.current);
      frameRef.current = null;
      dragging.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [nodes, edges, size]);

  useEffect(() => {
    const el = boxRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      userAdjustedView.current = true;
      const rect = el.getBoundingClientRect();
      const px = e.clientX - rect.left;
      const py = e.clientY - rect.top;
      setView((v) => {
        const k = Math.min(MAX_K, Math.max(MIN_K, v.k * Math.exp(-e.deltaY * 0.0015)));
        const r = k / v.k;
        return { k, x: px - (px - v.x) * r, y: py - (py - v.y) * r };
      });
    };
    el.addEventListener('wheel', onWheel, { passive: false });
    return () => el.removeEventListener('wheel', onWheel);
  }, [hasNotes]);

  const zoomBy = (f: number) => {
    const box = boxRef.current;
    if (!box) return;
    userAdjustedView.current = true;
    const px = box.clientWidth / 2;
    const py = box.clientHeight / 2;
    setView((v) => {
      const k = Math.min(MAX_K, Math.max(MIN_K, v.k * f));
      const r = k / v.k;
      return { k, x: px - (px - v.x) * r, y: py - (py - v.y) * r };
    });
  };

  // Canvas panning (background drag) — ignored once a node drag has started.
  const pan = useRef<{ x: number; y: number; vx: number; vy: number } | null>(null);
  const onPointerDown = (e: React.PointerEvent) => {
    if ((e.target as HTMLElement).closest('[data-node]')) return;
    userAdjustedView.current = true;
    pan.current = { x: e.clientX, y: e.clientY, vx: view.x, vy: view.y };
    e.currentTarget.setPointerCapture(e.pointerId);
  };
  const onPointerMove = (e: React.PointerEvent) => {
    const d = pan.current;
    if (d) setView((v) => ({ ...v, x: d.vx + e.clientX - d.x, y: d.vy + e.clientY - d.y }));
  };
  const onPointerUp = () => {
    pan.current = null;
  };

  // Per-node dragging: pins the node to the pointer (in graph space), which
  // keeps exerting its normal repulsion/spring forces on everything else, so
  // connected nodes visibly follow while it's held, then rejoin the live
  // simulation on release.
  const toGraphCoords = (clientX: number, clientY: number) => {
    const box = boxRef.current!.getBoundingClientRect();
    return { x: (clientX - box.left - view.x) / view.k, y: (clientY - box.top - view.y) / view.k };
  };
  const onNodePointerDown = (e: React.PointerEvent, n: GNode) => {
    e.stopPropagation();
    if (e.button !== 0) return;
    const { x, y } = toGraphCoords(e.clientX, e.clientY);
    n.fx = x;
    n.fy = y;
    dragging.current = { node: n, moved: false, startX: e.clientX, startY: e.clientY };
    reheat();
    e.currentTarget.setPointerCapture(e.pointerId);
  };
  const onNodePointerMove = (e: React.PointerEvent, n: GNode) => {
    const d = dragging.current;
    if (!d || d.node !== n) return;
    if (
      Math.abs(e.clientX - d.startX) > CLICK_SLOP ||
      Math.abs(e.clientY - d.startY) > CLICK_SLOP
    ) {
      d.moved = true;
    }
    const { x, y } = toGraphCoords(e.clientX, e.clientY);
    n.fx = x;
    n.fy = y;
    reheat(0.3);
  };
  const activate = (node: GNode) => {
    if (node.kind === 'tag') onToggleTag(node.label);
    else if (node.note) onOpenNote(node.note);
  };

  const onNodePointerUp = (e: React.PointerEvent, n: GNode) => {
    const d = dragging.current;
    dragging.current = null;
    n.fx = null;
    n.fy = null;
    reheat();
    if (e.type !== 'pointercancel' && d && !d.moved) activate(n);
    e.stopPropagation();
  };

  if (!hasNotes) {
    return (
      <div className="tb-map flex min-h-72 flex-1 items-center justify-center rounded-2xl border border-border text-sm text-text-muted">
        {t('notes.graph_empty')}
      </div>
    );
  }

  return (
    <div className="relative min-h-72 flex-1 overflow-hidden rounded-2xl border border-border">
      <div
        ref={boxRef}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
        className="tb-map absolute inset-0 cursor-grab active:cursor-grabbing"
        style={{ touchAction: 'none' }}
      >
        <div
          className="absolute left-0 top-0 origin-top-left"
          style={{ transform: `translate(${view.x}px, ${view.y}px) scale(${view.k})` }}
        >
          <svg
            className="pointer-events-none absolute left-0 top-0 overflow-visible"
            width={size.width}
            height={size.height}
            aria-hidden="true"
          >
            {edges.map((e) => {
              const a = byId.get(e.a);
              const b = byId.get(e.b);
              const dim =
                (a?.note && !matches(a.note)) ||
                (activeTag && b && b.label !== activeTag && b.kind === 'tag');
              const lit =
                (focused && (e.a === focused || e.b === focused)) || b?.label === activeTag;
              return (
                <line
                  key={`${e.a}>${e.b}`}
                  ref={(el) => {
                    if (el) lineEls.current.set(`${e.a}>${e.b}`, el);
                    else lineEls.current.delete(`${e.a}>${e.b}`);
                  }}
                  className="tb-graph-link"
                  stroke={b ? tagDotColor(b.label) : undefined}
                  strokeOpacity={dim ? 0.08 : lit ? 0.92 : 0.46}
                  strokeWidth={lit && !dim ? 2.8 : 1.6}
                />
              );
            })}
          </svg>
          {nodes.map((n) => (
            <GraphNode
              key={n.id}
              n={n}
              elRef={(el) => {
                if (el) nodeEls.current.set(n.id, el);
                else nodeEls.current.delete(n.id);
              }}
              dimmed={n.kind === 'note' && !!n.note && !matches(n.note)}
              active={n.kind === 'tag' && n.label === activeTag}
              onActivate={() => activate(n)}
              onHighlight={(highlight) => setFocused(highlight ? n.id : null)}
              onPointerDown={(e) => onNodePointerDown(e, n)}
              onPointerMove={(e) => onNodePointerMove(e, n)}
              onPointerUp={(e) => onNodePointerUp(e, n)}
            />
          ))}
        </div>
      </div>

      <div className="absolute bottom-3 right-3 flex flex-col gap-1 rounded-lg border border-border bg-surface/90 p-1 backdrop-blur">
        <GraphCtl label={t('map.zoom_in')} onClick={() => zoomBy(1.25)} icon={<Plus size={15} />} />
        <GraphCtl
          label={t('map.zoom_out')}
          onClick={() => zoomBy(0.8)}
          icon={<Minus size={15} />}
        />
        <GraphCtl
          label={t('map.fit')}
          onClick={() => {
            userAdjustedView.current = false;
            fit();
          }}
          icon={<Maximize2 size={15} />}
        />
      </div>
    </div>
  );
}

function GraphCtl({
  label,
  onClick,
  icon,
}: {
  label: string;
  onClick: () => void;
  icon: React.ReactNode;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      title={label}
      aria-label={label}
      className="inline-flex h-8 w-8 items-center justify-center rounded-md text-text-muted transition-colors hover:bg-surface-2 hover:text-primary"
    >
      {icon}
    </button>
  );
}

function GraphNode({
  n,
  elRef,
  dimmed,
  active,
  onActivate,
  onHighlight,
  onPointerDown,
  onPointerMove,
  onPointerUp,
}: {
  n: GNode;
  elRef: (el: HTMLButtonElement | null) => void;
  dimmed: boolean;
  active: boolean;
  onActivate: () => void;
  onHighlight: (highlight: boolean) => void;
  onPointerDown: (e: React.PointerEvent) => void;
  onPointerMove: (e: React.PointerEvent) => void;
  onPointerUp: (e: React.PointerEvent) => void;
}) {
  const accent = n.note?.tags.length === 0 ? 'var(--color-text-muted)' : `hsl(${n.hue} 70% 55%)`;
  const isTag = n.kind === 'tag';
  const Icon = isTag ? Hash : StickyNote;
  return (
    <button
      type="button"
      ref={elRef}
      data-node={n.kind}
      aria-label={n.label}
      aria-pressed={isTag ? active : undefined}
      title={n.label}
      onClick={(event) => {
        if (event.detail === 0) onActivate();
      }}
      onFocus={() => onHighlight(true)}
      onBlur={() => onHighlight(false)}
      onPointerEnter={() => onHighlight(true)}
      onPointerLeave={() => onHighlight(false)}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerUp}
      onPointerCancel={onPointerUp}
      style={{
        width: n.r * 2,
        borderColor: accent,
        background: `color-mix(in srgb, ${accent} ${active ? 27 : isTag ? 17 : 7}%, var(--color-surface))`,
        boxShadow: isTag ? `0 0 24px color-mix(in srgb, ${accent} 20%, transparent)` : undefined,
        opacity: dimmed ? 0.26 : 1,
      }}
      className={`tb-graph-node absolute left-0 top-0 flex min-h-10 cursor-grab touch-none select-none items-center gap-1.5 border px-2.5 py-1.5 text-left text-text shadow-sm transition-[opacity,background-color] hover:z-10 focus-visible:z-10 active:cursor-grabbing ${isTag ? 'rounded-full font-semibold' : 'rounded-xl border-l-[3px]'}`}
    >
      <Icon size={14} style={{ color: accent }} className="shrink-0" aria-hidden="true" />
      <span className={`min-w-0 flex-1 text-xs leading-tight ${isTag ? 'truncate' : 'line-clamp-2 break-words'}`}>
        {n.label}
      </span>
      {isTag && n.count ? (
        <span aria-hidden="true" className="shrink-0 text-[10px] tabular-nums text-text-muted">
          {n.count}
        </span>
      ) : null}
    </button>
  );
}
