// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import type { Command } from '@/lib/types';

export type Kind = 'root' | 'section' | 'tool' | 'cat' | 'cmd' | 'more' | 'wait' | 'retry';

export interface TNode {
  id: string;
  kind: Kind;
  label: string;
  sub?: string;
  hue: number;
  slug?: string; // tool slug for icons and links
  cmd?: Command;
  expandable: boolean;
  open: boolean;
  children: TNode[];
  // filled by layout()
  depth: number;
  x: number;
  y: number;
  w: number;
}

export const ROW_H = 46;
export const NODE_H = 36;
export const GAP_X = 56;
export const WIDTHS: Record<Kind, number> = {
  root: 150,
  section: 230,
  tool: 220,
  cat: 220,
  cmd: 480,
  more: 220,
  wait: 120,
  retry: 120,
};

/**
 * Row-based tidy layout: every visible leaf owns one row, an inner node sits at
 * the middle of its children. Columns have fixed widths per depth, so nodes can
 * never overlap however many branches are open.
 */
export function layout(root: TNode): { nodes: TNode[]; width: number; height: number } {
  const nodes: TNode[] = [];
  const colW: number[] = [];
  let row = 0;
  const walk = (n: TNode, depth: number) => {
    colW[depth] = Math.max(colW[depth] ?? 0, WIDTHS[n.kind]);
    nodes.push(n);
    if (!n.open || n.children.length === 0) {
      n.y = row++ * ROW_H;
    } else {
      for (const c of n.children) walk(c, depth + 1);
      const first = n.children[0]!;
      const last = n.children[n.children.length - 1]!;
      n.y = (first.y + last.y) / 2;
    }
    n.depth = depth;
  };
  walk(root, 0);
  const xs: number[] = [];
  let x = 0;
  for (let i = 0; i < colW.length; i++) {
    xs[i] = x;
    x += (colW[i] ?? 0) + GAP_X;
  }
  for (const n of nodes) {
    n.x = xs[n.depth] ?? 0;
    n.w = colW[n.depth] ?? 0;
  }
  return { nodes, width: x - GAP_X, height: Math.max(row, 1) * ROW_H };
}

/** Smooth horizontal link from a parent's right edge to a child's left edge. */
export function linkPath(p: TNode, c: TNode): string {
  const x1 = p.x + p.w;
  const y1 = p.y + NODE_H / 2;
  const x2 = c.x;
  const y2 = c.y + NODE_H / 2;
  const mx = (x1 + x2) / 2;
  return `M${x1},${y1} C${mx},${y1} ${mx},${y2} ${x2},${y2}`;
}
