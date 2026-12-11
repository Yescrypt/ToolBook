// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

'use client';

import Link from 'next/link';
import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import {
  Check,
  ChevronRight,
  Copy,
  ExternalLink,
  Info,
  Maximize2,
  Minimize2,
  Minus,
  Plus,
  Search,
  X,
} from 'lucide-react';
import { CommandInfo } from '@/components/CommandInfo';
import { ToolIcon } from '@/components/ToolIcon';
import { isVisibleSection, SECTION_ICONS } from '@/components/sectionIcons';
import { useToast } from '@/components/ui/Toast';
import { commandsQueryOptions } from '@/hooks/useCommands';
import { useSections, useTools } from '@/hooks/useTools';
import { useActiveTarget } from '@/hooks/useTargets';
import { usePlaceholderDefaults } from '@/hooks/useSettings';
import { apiGet, toQuery } from '@/lib/api';
import { useBleed } from '@/lib/bleed';
import { useI18n } from '@/lib/i18n';
import { langText } from '@/lib/labels';
import { fillCommand, valuesFor } from '@/lib/placeholders';
import type { Command, Page, ToolDetail, ToolListItem } from '@/lib/types';
import { NODE_H, layout, linkPath, type TNode } from './tree';

interface View {
  x: number;
  y: number;
  k: number;
}

const MIN_K = 0.25;
const MAX_K = 2;
const OVERVIEW_MAX_K = 1.08;

function hueOf(i: number): number {
  return (i * 47 + 28) % 360;
}

function mk(partial: Partial<TNode> & Pick<TNode, 'id' | 'kind' | 'label' | 'hue'>): TNode {
  return { expandable: false, open: false, children: [], depth: 0, x: 0, y: 0, w: 0, ...partial };
}

export function MapPageClient() {
  useBleed(true);
  const { t, lang } = useI18n();
  const { show, error } = useToast();
  const qc = useQueryClient();
  const sections = useSections();
  const activeTarget = useActiveTarget();
  const defaults = usePlaceholderDefaults();
  const values = useMemo(() => valuesFor(activeTarget, defaults), [activeTarget, defaults]);

  const [open, setOpen] = useState<Set<string>>(() => new Set());
  const [toolsBySection, setToolsBySection] = useState<Record<string, ToolListItem[]>>({});
  const [details, setDetails] = useState<Record<string, ToolDetail>>({});
  const [cmds, setCmds] = useState<Record<string, Page<Command>>>({});
  const [failedNodes, setFailedNodes] = useState<Record<string, boolean>>({});
  const [view, setView] = useState<View>({ x: 40, y: 40, k: 1 });
  const [copied, setCopied] = useState('');
  const [q, setQ] = useState('');
  const [info, setInfo] = useState<Command | null>(null);
  const boxRef = useRef<HTMLDivElement>(null);
  const toolbarRef = useRef<HTMLDivElement>(null);
  const anchor = useRef<{ id: string; sx: number; sy: number } | null>(null);
  const focusId = useRef<string | null>(null);
  const autoFit = useRef(true);
  const viewRef = useRef(view);
  useEffect(() => {
    viewRef.current = view;
  }, [view]);

  const results = useTools('', q.trim(), 1, q.trim().length > 1);

  const root = useMemo<TNode>(() => {
    const secs = (sections.data ?? []).filter((s) => isVisibleSection(s.slug));
    const r = mk({
      id: 'root',
      kind: 'root',
      label: 'ToolBook',
      hue: 38,
      expandable: true,
      open: true,
    });
    r.children = secs.map((s, si) => {
      const hue = hueOf(si);
      const sid = `s:${s.slug}`;
      const sOpen = open.has(sid);
      const sec = mk({
        id: sid,
        kind: 'section',
        label: lang === 'uz' ? s.uz : s.en,
        sub: String(s.tool_count),
        slug: s.slug,
        hue,
        expandable: true,
        open: sOpen,
      });
      if (!sOpen) return sec;
      const tools = toolsBySection[s.slug];
      if (!tools) {
        sec.children = [mk({ id: `w:${sid}`, kind: failedNodes[sid] ? 'retry' : 'wait', label: failedNodes[sid] ? t('error.retry') : '…', hue })];
        return sec;
      }
      sec.children = tools.map((tl) => {
        const tid = `t:${tl.slug}`;
        const tOpen = open.has(tid);
        const tn = mk({
          id: tid,
          kind: 'tool',
          label: tl.name,
          sub: String(tl.command_count),
          slug: tl.slug,
          hue,
          expandable: true,
          open: tOpen,
        });
        if (!tOpen) return tn;
        const d = details[tl.slug];
        if (!d) {
          tn.children = [mk({ id: `w:${tid}`, kind: failedNodes[tid] ? 'retry' : 'wait', label: failedNodes[tid] ? t('error.retry') : '…', hue })];
          return tn;
        }
        tn.children = d.categories.map((c) => {
          const cid = `c:${tl.slug}:${c.slug}`;
          const cOpen = open.has(cid);
          const cn = mk({
            id: cid,
            kind: 'cat',
            label: langText(c.name, lang) || c.slug,
            sub: String(c.command_count),
            slug: tl.slug,
            hue,
            expandable: true,
            open: cOpen,
          });
          if (!cOpen) return cn;
          const page = cmds[`${tl.slug}:${c.slug}`];
          if (!page) {
            cn.children = [mk({ id: `w:${cid}`, kind: failedNodes[cid] ? 'retry' : 'wait', label: failedNodes[cid] ? t('error.retry') : '…', hue })];
            return cn;
          }
          cn.children = page.items.map((cm) =>
            mk({
              id: `m:${cm.id}`,
              kind: 'cmd',
              label: langText(cm.title, lang),
              // show what Copy will put on the clipboard: the active target filled in
              sub: fillCommand(cm.command, values).filled,
              cmd: cm,
              slug: tl.slug,
              hue,
            }),
          );
          if (page.total > page.items.length) {
            cn.children.push(
              mk({
                id: `more:${cid}`,
                kind: 'more',
                label: `+${page.total - page.items.length}`,
                slug: tl.slug,
                hue,
              }),
            );
          }
          return cn;
        });
        return tn;
      });
      return sec;
    });
    return r;
  }, [sections.data, open, toolsBySection, details, cmds, lang, values, failedNodes, t]);

  const lay = useMemo(() => layout(root), [root]);

  const fit = useCallback(() => {
    const box = boxRef.current;
    const toolbar = toolbarRef.current;
    if (!box || !toolbar || !box.clientWidth || !box.clientHeight) return;
    const pad = 24;
    const left = Math.min(128, Math.max(pad, box.clientWidth * 0.08));
    const top = toolbar.offsetTop + toolbar.offsetHeight + 20;
    const width = box.clientWidth - left - pad;
    const height = box.clientHeight - top - pad;
    const k = Math.min(
      OVERVIEW_MAX_K,
      Math.max(MIN_K, Math.min(width / lay.width, height / lay.height)),
    );
    setView({
      k,
      x: left,
      y: top + Math.max(0, (height - lay.height * k) / 2),
    });
  }, [lay.width, lay.height]);

  // Cached sections can render before AppShell expands the canvas to full height.
  // Refit when its size settles, until the user takes control of the view.
  useLayoutEffect(() => {
    const box = boxRef.current;
    const toolbar = toolbarRef.current;
    if (!box || !toolbar) return;
    const observer = new ResizeObserver(() => {
      if (autoFit.current) fit();
    });
    observer.observe(box);
    observer.observe(toolbar);
    return () => observer.disconnect();
  }, [fit]);

  // keep the clicked node where it was on screen, or center a searched node
  useLayoutEffect(() => {
    const box = boxRef.current;
    if (!box) return;
    if (autoFit.current) {
      fit();
      return;
    }
    if (focusId.current) {
      const n = lay.nodes.find((x) => x.id === focusId.current);
      if (n && !n.id.startsWith('w:')) {
        const k = Math.max(viewRef.current.k, 0.9);
        setView({
          k,
          x: box.clientWidth / 3 - n.x * k,
          y: box.clientHeight / 2 - (n.y + NODE_H / 2) * k,
        });
        focusId.current = null;
      }
      return;
    }
    const a = anchor.current;
    if (a) {
      const n = lay.nodes.find((x) => x.id === a.id);
      if (n) setView((v) => ({ ...v, x: a.sx - n.x * v.k, y: a.sy - n.y * v.k }));
      anchor.current = null;
    }
  }, [lay, fit]);

  // wheel zoom around the cursor (needs a non-passive listener)
  useEffect(() => {
    const el = boxRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      autoFit.current = false;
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
    autoFit.current = false;
    const px = box.clientWidth / 2;
    const py = box.clientHeight / 2;
    setView((v) => {
      const k = Math.min(MAX_K, Math.max(MIN_K, v.k * f));
      const r = k / v.k;
      return { k, x: px - (px - v.x) * r, y: py - (py - v.y) * r };
    });
  };

  // drag to pan
  const drag = useRef<{ x: number; y: number; vx: number; vy: number } | null>(null);
  const onPointerDown = (e: React.PointerEvent) => {
    if ((e.target as HTMLElement).closest('[data-node]')) return;
    drag.current = { x: e.clientX, y: e.clientY, vx: view.x, vy: view.y };
    e.currentTarget.setPointerCapture(e.pointerId);
  };
  const onPointerMove = (e: React.PointerEvent) => {
    const d = drag.current;
    if (!d) return;
    autoFit.current = false;
    setView((v) => ({ ...v, x: d.vx + e.clientX - d.x, y: d.vy + e.clientY - d.y }));
  };
  const onPointerUp = () => {
    drag.current = null;
  };

  const loadSection = useCallback(
    async (slug: string) => {
      const out: ToolListItem[] = [];
      for (let page = 1; page < 20; page++) {
        const p = await qc.fetchQuery({
          queryKey: ['tools', slug, '', page],
          queryFn: () =>
            apiGet<Page<ToolListItem>>(`/tools${toQuery({ section: slug, q: '', page })}`),
          staleTime: 30_000,
        });
        out.push(...p.items);
        if (out.length >= p.total) break;
      }
      setToolsBySection((m) => ({ ...m, [slug]: out }));
    },
    [qc],
  );
  const loadTool = useCallback(
    async (slug: string) => {
      const d = await qc.fetchQuery({
        queryKey: ['tool', slug],
        queryFn: () => apiGet<ToolDetail>(`/tools/${encodeURIComponent(slug)}`),
        staleTime: 30_000,
      });
      setDetails((m) => ({ ...m, [slug]: d }));
    },
    [qc],
  );
  const loadCmds = useCallback(
    async (tool: string, cat: string) => {
      const o = commandsQueryOptions(tool, { category: cat }, 1);
      const p = await qc.fetchQuery({ ...o, staleTime: 15_000 });
      setCmds((m) => ({ ...m, [`${tool}:${cat}`]: p }));
    },
    [qc],
  );

  const ensure = async (id: string) => {
    const [kind, slug = '', category = ''] = id.split(':');
    setFailedNodes((nodes) => ({ ...nodes, [id]: false }));
    try {
      if (kind === 's' && !toolsBySection[slug]) await loadSection(slug);
      if (kind === 't' && !details[slug]) await loadTool(slug);
      if (kind === 'c' && !cmds[`${slug}:${category}`]) await loadCmds(slug, category);
    } catch {
      setFailedNodes((nodes) => ({ ...nodes, [id]: true }));
      error(t('error.load_failed'));
    }
  };

  const toggle = (n: TNode) => {
    autoFit.current = false;
    const v = viewRef.current;
    anchor.current = { id: n.id, sx: n.x * v.k + v.x, sy: n.y * v.k + v.y };
    setOpen((previous) => {
      const next = new Set(previous);
      if (next.has(n.id)) next.delete(n.id);
      else next.add(n.id);
      return next;
    });
    if (!open.has(n.id)) void ensure(n.id);
  };

  const reveal = async (tl: ToolListItem) => {
    try {
      await Promise.all([
        toolsBySection[tl.section] ? null : loadSection(tl.section),
        details[tl.slug] ? null : loadTool(tl.slug),
      ]);
    } catch {
      error(t('error.load_failed'));
      return;
    }
    autoFit.current = false;
    setQ('');
    focusId.current = `t:${tl.slug}`;
    setOpen((s) => new Set(s).add(`s:${tl.section}`).add(`t:${tl.slug}`));
  };

  const collapseAll = () => {
    autoFit.current = true;
    setOpen(new Set());
  };

  async function copy(n: TNode) {
    if (!n.cmd) return;
    const { filled } = fillCommand(n.cmd.command, values);
    try {
      await navigator.clipboard.writeText(filled);
      setCopied(n.id);
      show(t('map.copied'));
      setTimeout(() => setCopied((c) => (c === n.id ? '' : c)), 1400);
    } catch {
      error(t('map.copy_failed'));
    }
  }

  return (
    <div className="relative min-h-[420px] flex-1">
      <div
        ref={toolbarRef}
        className="pointer-events-none absolute left-3 right-3 top-3 z-20 flex flex-wrap items-start gap-3"
      >
        <div className="pointer-events-auto min-w-0 rounded-xl border border-border bg-surface/80 px-3 py-2 backdrop-blur-md">
          <h1 className="text-base font-semibold leading-tight">{t('map.title')}</h1>
          <p className="max-w-md text-xs text-text-muted">{t('map.hint')}</p>
        </div>
        <div className="pointer-events-auto relative ml-auto w-full max-w-xs">
          <Search
            size={14}
            className="pointer-events-none absolute left-2.5 top-2.5 text-text-muted"
            aria-hidden="true"
          />
          <input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder={t('map.search')}
            className="h-9 w-full rounded-lg border border-border bg-surface pl-8 pr-2 text-sm outline-none focus:border-primary"
          />
          {q.trim().length > 1 && (results.data?.items.length ?? 0) > 0 && (
            <ul className="absolute z-30 mt-1 max-h-64 w-full overflow-auto rounded-lg border border-border bg-surface p-1 shadow-lg tb-scroll">
              {results.data!.items.slice(0, 10).map((tl) => (
                <li key={tl.slug}>
                  <button
                    type="button"
                    onClick={() => void reveal(tl)}
                    className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-surface-2"
                  >
                    <ToolIcon slug={tl.slug} name={tl.name} size={18} />
                    <span className="truncate">{tl.name}</span>
                    <span className="ml-auto text-xs text-text-muted">{tl.section}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>

      <div
        ref={boxRef}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
        className="tb-map absolute inset-0 cursor-grab overflow-hidden active:cursor-grabbing"
        style={{ touchAction: 'none' }}
      >
        <div
          className="absolute left-0 top-0 origin-top-left"
          style={{
            transform: `translate(${view.x}px, ${view.y}px) scale(${view.k})`,
            width: lay.width,
            height: lay.height,
          }}
        >
          <svg
            className="pointer-events-none absolute left-0 top-0 overflow-visible"
            width={lay.width}
            height={lay.height}
            aria-hidden="true"
          >
            {lay.nodes.flatMap((p) =>
              p.open
                ? p.children.map((c) => (
                    <path
                      key={`${p.id}>${c.id}`}
                      d={linkPath(p, c)}
                      fill="none"
                      stroke={`hsl(${c.hue} 65% 58%)`}
                      strokeOpacity={0.55}
                      strokeWidth={1.6}
                      className="tb-map-link"
                    />
                  ))
                : [],
            )}
          </svg>
          {lay.nodes.map((n) => (
            <MapNode
              key={n.id}
              n={n}
              copied={copied === n.id}
              onToggle={toggle}
              onRetry={(id) => void ensure(id.slice(2))}
              onCopy={copy}
              onInfo={(c) => setInfo(c)}
              labels={{ open: t('map.open_tool'), info: t('map.info'), copy: t('map.copy') }}
            />
          ))}
        </div>

        {info && (
          <aside
            data-node
            className="absolute bottom-4 right-16 top-24 z-20 w-[min(26rem,calc(100%-6rem))] overflow-y-auto rounded-xl border border-border bg-surface/90 shadow-xl backdrop-blur-md tb-scroll"
          >
            <div className="flex items-start gap-2 px-4 py-3">
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium">{langText(info.title, lang) || info.id}</p>
                <code className="mt-1 block break-all font-mono text-xs text-text-muted">
                  {fillCommand(info.command, values).filled}
                </code>
              </div>
              <button
                type="button"
                onClick={() => setInfo(null)}
                aria-label={t('map.close')}
                className="shrink-0 rounded-md p-1 text-text-muted hover:bg-surface-2 hover:text-text"
              >
                <X size={16} aria-hidden="true" />
              </button>
            </div>
            {info.explanation.uz || info.explanation.en ? (
              <CommandInfo command={info} />
            ) : (
              <p className="border-t border-border px-4 py-3 text-sm text-text-muted">
                {t('map.no_info')}
              </p>
            )}
          </aside>
        )}

        <div
          data-node
          className="absolute bottom-4 right-4 z-10 flex flex-col gap-1 rounded-lg border border-border bg-surface/90 p-1 backdrop-blur"
        >
          <CtlBtn label={t('map.zoom_in')} onClick={() => zoomBy(1.25)} icon={<Plus size={15} />} />
          <CtlBtn
            label={t('map.zoom_out')}
            onClick={() => zoomBy(0.8)}
            icon={<Minus size={15} />}
          />
          <CtlBtn label={t('map.fit')} onClick={fit} icon={<Maximize2 size={15} />} />
          <CtlBtn label={t('map.collapse')} onClick={collapseAll} icon={<Minimize2 size={15} />} />
        </div>
      </div>
    </div>
  );
}

function CtlBtn({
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

function MapNode({
  n,
  copied,
  onToggle,
  onRetry,
  onCopy,
  onInfo,
  labels,
}: {
  n: TNode;
  copied: boolean;
  onToggle: (n: TNode) => void;
  onRetry: (id: string) => void;
  onCopy: (n: TNode) => void;
  onInfo: (c: Command) => void;
  labels: { open: string; info: string; copy: string };
}) {
  const color = `hsl(${n.hue} 65% 58%)`;
  const style: React.CSSProperties = {
    transform: `translate(${n.x}px, ${n.y}px)`,
    width: n.w,
    height: NODE_H,
    borderLeftColor: color,
    background: n.open ? `hsl(${n.hue} 65% 58% / 0.14)` : undefined,
  };
  const base =
    'tb-map-node absolute left-0 top-0 flex items-center gap-2 rounded-lg border border-border border-l-[3px] bg-surface/95 px-2.5 text-sm shadow-sm transition-[transform,background-color,border-color] duration-300 ease-out hover:border-primary';
  if (n.kind === 'retry') {
    return (
      <button type="button" data-node style={style} className={`${base} text-risk-attack`} onClick={() => onRetry(n.id)}>
        {n.label}
      </button>
    );
  }
  if (n.kind === 'wait') {
    return (
      <div data-node style={style} className={`${base} text-text-muted`}>
        <span className="tb-map-pulse">…</span>
      </div>
    );
  }
  if (n.kind === 'more') {
    return (
      <Link
        data-node
        href={`/tool?slug=${n.slug}`}
        style={style}
        className={`${base} text-text-muted`}
      >
        <span className="truncate">{n.label}</span>
        <ExternalLink size={13} className="ml-auto shrink-0" aria-hidden="true" />
      </Link>
    );
  }
  if (n.kind === 'cmd') {
    return (
      <div data-node style={style} title={n.label} className={`${base} font-mono text-xs`}>
        <button
          type="button"
          onClick={() => onCopy(n)}
          className="min-w-0 flex-1 truncate text-left"
        >
          {n.sub}
        </button>
        {n.cmd && (
          <button
            type="button"
            onClick={() => n.cmd && onInfo(n.cmd)}
            title={labels.info}
            aria-label={labels.info}
            className="shrink-0 rounded p-1 text-text-muted hover:bg-surface-2 hover:text-primary"
          >
            <Info size={14} aria-hidden="true" />
          </button>
        )}
        <button
          type="button"
          onClick={() => onCopy(n)}
          title={labels.copy}
          aria-label={labels.copy}
          className="shrink-0 rounded p-1 text-text-muted hover:bg-surface-2 hover:text-primary"
        >
          {copied ? (
            <Check size={14} className="text-primary" aria-hidden="true" />
          ) : (
            <Copy size={14} aria-hidden="true" />
          )}
        </button>
      </div>
    );
  }
  const Icon = n.kind === 'section' && n.slug ? SECTION_ICONS[n.slug] : undefined;
  return (
    <div
      data-node
      role="button"
      tabIndex={0}
      onClick={() => n.expandable && n.kind !== 'root' && onToggle(n)}
      onKeyDown={(e) => {
        if ((e.key === 'Enter' || e.key === ' ') && n.expandable && n.kind !== 'root') {
          e.preventDefault();
          onToggle(n);
        }
      }}
      style={style}
      className={`${base} cursor-pointer ${n.kind === 'root' ? 'justify-center font-semibold' : ''}`}
    >
      {n.kind === 'tool' && n.slug && <ToolIcon slug={n.slug} name={n.label} size={20} />}
      {Icon && <Icon size={16} style={{ color }} aria-hidden="true" />}
      <span className={`truncate ${n.kind === 'cat' ? 'text-text-muted' : ''}`}>{n.label}</span>
      {n.sub && (
        <span className="ml-auto shrink-0 rounded bg-surface-2 px-1.5 text-[11px] text-text-muted">
          {n.sub}
        </span>
      )}
      {n.kind === 'tool' && (
        <Link
          href={`/tool?slug=${n.slug}`}
          onClick={(e) => e.stopPropagation()}
          title={labels.open}
          aria-label={labels.open}
          className="shrink-0 text-text-muted hover:text-primary"
        >
          <ExternalLink size={13} aria-hidden="true" />
        </Link>
      )}
      {n.expandable && n.kind !== 'root' && (
        <ChevronRight
          size={14}
          className={`shrink-0 text-text-muted transition-transform ${n.open ? 'rotate-90' : ''}`}
          aria-hidden="true"
        />
      )}
    </div>
  );
}
