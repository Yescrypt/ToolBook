// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (Yescrypt). MIT License.

'use client';

import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { Maximize2, Minus, Plus } from 'lucide-react';
import type { Note } from '@/lib/types';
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
// Auto-fit stops well short of MAX_K so a 2-3 node graph reads as a graph,
// not as a couple of giant circles; manual zoom can still go further.
const FIT_MAX_K = 1.8;
// Room left for the floating header card over the canvas' top edge.
const FIT_PAD_TOP = 96;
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
  const boxRef = useRef<HTMLDivElement>(null);
  const nodeEls = useRef(new Map<string, HTMLButtonElement>());
  const lineEls = useRef(new Map<string, SVGLineElement>());
  const [view, setView] = useState<View>({ x: 0, y: 0, k: 1 });
  // Once the user takes the camera into their own hands (wheel zoom, +/-
  // buttons, or dragging the background), the live auto-fit below backs off
  // so it never fights their pan/zoom; the "Fit" button still works on demand.
  const userAdjustedView = useRef(false);
  const dragging = useRef<{ node: GNode; moved: boolean; startX: number; startY: number } | null>(
    null,
  );

  // react-query hands back a brand-new `notes` array reference on every
  // background refetch (window focus, remount, staleTime elapsing) even when
  // the content is identical. Rebuilding the graph on that reference change
  // would hand out all-new node objects while a drag (or the running
  // simulation) still points at the old ones — the old objects keep
  // animating invisibly while new DOM clicks/drags mutate orphaned objects
  // nothing reads, which looks exactly like "dragging does nothing". Keying
  // the rebuild off the actual content instead of the array reference keeps
  // node identity (and any in-progress drag/animation) stable across
  // no-op refetches, and only perturbs the graph when notes truly changed.
  const notesKey = useMemo(
    () =>
      notes
        .map((n) => `${n.id}:${n.title}:${n.tags.join(',')}`)
        .sort()
        .join('|'),
    [notes],
  );
  const { nodes, edges } = useMemo(
    () => buildGraph(notes),
    // Recompute only when the content actually changed, not merely when
    // react-query hands back a new (but equal) array reference.
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [notesKey],
  );
  const size = useMemo(() => estimateCanvasSize(nodes.length), [nodes.length]);
  const byId = useMemo(() => new Map(nodes.map((n) => [n.id, n])), [nodes]);
  const index = useMemo(() => new Map(nodes.map((n, i) => [n.id, i])), [nodes]);

  const alphaRef = useRef(1);
  const runningRef = useRef(false);
  // Last known position per node id, kept across rebuilds so a genuinely new
  // note (one more node) doesn't reshuffle everyone else's spot — only the
  // new node gets freshly seeded.
  const posCache = useRef(new Map<string, GPos>());

  const writeDom = () => {
    for (const n of nodes) {
      posCache.current.set(n.id, { x: n.x, y: n.y, vx: n.vx, vy: n.vy });
      const el = nodeEls.current.get(n.id);
      if (el) el.style.transform = `translate(${n.x - n.r}px, ${n.y - n.r}px)`;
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
    if (runningRef.current) return;
    runningRef.current = true;
    const tick = () => {
      if (alphaRef.current > 0.002) {
        stepSimulation(nodes, edges, index, size.width, size.height, alphaRef.current);
        alphaRef.current *= 0.985;
        writeDom();
        // Keep the camera framed to the layout while it's still settling —
        // seed-time positions are a rough circle that the physics then
        // contracts/rearranges, so a one-time fit at seed time would target
        // a shape the nodes no longer match a few frames later.
        // Paused mid-drag: re-zooming under the pointer would move the very
        // node being held and send it flying off-screen.
        if (!userAdjustedView.current && !dragging.current) fit();
        requestAnimationFrame(tick);
      } else {
        runningRef.current = false;
      }
    };
    requestAnimationFrame(tick);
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
  }, []);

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
  const onNodePointerUp = (e: React.PointerEvent, n: GNode) => {
    const d = dragging.current;
    dragging.current = null;
    n.fx = null;
    n.fy = null;
    reheat();
    if (d && !d.moved) {
      if (n.kind === 'tag') onToggleTag(n.label);
      else if (n.note) onOpenNote(n.note);
    }
    e.stopPropagation();
  };

  const tagCount = nodes.filter((n) => n.kind === 'tag').length;
  if (notes.length === 0 || tagCount === 0) {
    return (
      <div className="tb-map absolute inset-0 flex items-center justify-center text-sm text-text-muted">
        {t('notes.graph_empty')}
      </div>
    );
  }

  return (
    <div className="absolute inset-0 overflow-hidden">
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
              return (
                <line
                  key={`${e.a}>${e.b}`}
                  ref={(el) => {
                    if (el) lineEls.current.set(`${e.a}>${e.b}`, el);
                    else lineEls.current.delete(`${e.a}>${e.b}`);
                  }}
                  className="tb-graph-link"
                  stroke={b ? `hsl(${b.hue} 65% 58%)` : undefined}
                  strokeOpacity={dim ? 0.1 : 0.45}
                  strokeWidth={1.5}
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
        <GraphCtl label={t('map.fit')} onClick={fit} icon={<Maximize2 size={15} />} />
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
  onPointerDown,
  onPointerMove,
  onPointerUp,
}: {
  n: GNode;
  elRef: (el: HTMLButtonElement | null) => void;
  dimmed: boolean;
  active: boolean;
  onPointerDown: (e: React.PointerEvent) => void;
  onPointerMove: (e: React.PointerEvent) => void;
  onPointerUp: (e: React.PointerEvent) => void;
}) {
  const color = `hsl(${n.hue} 65% 58%)`;
  const size = n.r * 2;
  const isTag = n.kind === 'tag';
  return (
    <button
      type="button"
      ref={elRef}
      data-node
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={onPointerUp}
      onPointerCancel={onPointerUp}
      style={{
        width: size,
        height: size,
        touchAction: 'none',
        borderColor: color,
        background: isTag
          ? `hsl(${n.hue} 65% 58% / ${active ? 0.3 : 0.14})`
          : 'var(--color-surface)',
        opacity: dimmed ? 0.25 : 1,
      }}
      className="tb-graph-node absolute left-0 top-0 flex cursor-grab select-none flex-col items-center justify-center gap-0.5 rounded-full border-2 px-1 text-center shadow-sm transition-[opacity,background-color] duration-200 hover:z-10 active:cursor-grabbing"
    >
      <span
        className={`line-clamp-2 break-words leading-tight ${isTag ? 'text-xs font-semibold' : 'text-[10px]'}`}
      >
        {n.label}
      </span>
      {isTag && n.count ? <span className="text-[10px] text-text-muted">{n.count}</span> : null}
    </button>
  );
}
