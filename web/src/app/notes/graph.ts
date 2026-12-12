// ToolBook — https://github.com/Yescrypt/ToolBook
// Copyright (c) 2026/2027 Omadbek Xusanboyev (oultris). MIT License.

import type { Note } from '@/lib/types';
import { tagHue } from '@/lib/tagColor';

export type GKind = 'tag' | 'note';

export interface GNode {
  id: string;
  kind: GKind;
  label: string;
  hue: number;
  r: number;
  note?: Note;
  count?: number; // tag nodes: how many notes carry it
  x: number;
  y: number;
  vx: number;
  vy: number;
  fx: number | null; // pinned position while the user is dragging this node
  fy: number | null;
}

export interface GEdge {
  a: string; // note id
  b: string; // tag id
}

const TAG_R = 64;
const NOTE_R = 68;
const NEUTRAL_HUE = 222;

/** One hub node per tag, one satellite node per note, an edge per (note, tag) pair. */
export function buildGraph(notes: Note[]): { nodes: GNode[]; edges: GEdge[] } {
  const tagNodes = new Map<string, GNode>();
  const nodes: GNode[] = [];
  const edges: GEdge[] = [];

  for (const note of notes) {
    const noteId = `note:${note.id}`;
    const hue = note.tags.length > 0 ? tagHue(note.tags[0]!) : NEUTRAL_HUE;
    nodes.push({
      id: noteId,
      kind: 'note',
      label: note.title,
      hue,
      r: NOTE_R,
      note,
      x: 0,
      y: 0,
      vx: 0,
      vy: 0,
      fx: null,
      fy: null,
    });
    for (const tag of note.tags) {
      const tagId = `tag:${tag}`;
      let tagNode = tagNodes.get(tagId);
      if (!tagNode) {
        tagNode = {
          id: tagId,
          kind: 'tag',
          label: tag,
          hue: tagHue(tag),
          r: TAG_R,
          count: 0,
          x: 0,
          y: 0,
          vx: 0,
          vy: 0,
          fx: null,
          fy: null,
        };
        tagNodes.set(tagId, tagNode);
        nodes.push(tagNode);
      }
      tagNode.count = (tagNode.count ?? 0) + 1;
      edges.push({ a: noteId, b: tagId });
    }
  }
  return { nodes, edges };
}

/** A canvas big enough for the node count to spread out in, independent of
 * the live simulation (which never stops moving), so `fit()` has something
 * stable to target. */
export function estimateCanvasSize(nodeCount: number): { width: number; height: number } {
  const side = Math.max(560, Math.sqrt(Math.max(1, nodeCount)) * 230);
  return { width: side, height: side * 0.7 };
}

/** Bounding box of every node's circle, in graph space — used to zoom/pan
 * the view to whatever the layout actually occupies, rather than to an
 * oversized nominal canvas that leaves a sparse graph looking lost. */
export function contentBounds(nodes: GNode[]) {
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  for (const n of nodes) {
    minX = Math.min(minX, n.x - n.r);
    maxX = Math.max(maxX, n.x + n.r);
    minY = Math.min(minY, n.y - n.r);
    maxY = Math.max(maxY, n.y + n.r);
  }
  return { minX, minY, maxX, maxY };
}

export interface GPos {
  x: number;
  y: number;
  vx: number;
  vy: number;
}

/** Copies each node's last known position in from `cache` (by id) and
 * returns the subset that had no cached entry, so the caller can seed only
 * those — keeps an existing layout stable when one note/tag is added or
 * removed instead of reshuffling everything. */
export function hydratePositions(nodes: GNode[], cache: Map<string, GPos>): GNode[] {
  const fresh: GNode[] = [];
  for (const n of nodes) {
    const cached = cache.get(n.id);
    if (cached) {
      n.x = cached.x;
      n.y = cached.y;
      n.vx = cached.vx;
      n.vy = cached.vy;
    } else {
      fresh.push(n);
    }
  }
  return fresh;
}

export function seedPositions(nodes: GNode[], width: number, height: number) {
  const cx = width / 2;
  const cy = height / 2;
  const seedR = Math.min(width, height) * 0.35;
  nodes.forEach((n, i) => {
    const a = (i / nodes.length) * Math.PI * 2;
    n.x = cx + Math.cos(a) * seedR;
    n.y = cy + Math.sin(a) * seedR;
    n.vx = 0;
    n.vy = 0;
  });
}

const REPEL = 2600;
const SPRING = 0.08;
const SPRING_LEN = 188;
const CENTER = 0.008;
const DAMP = 0.86;
const LARGE_GRAPH = 350;
const REPEL_RANGE = 300;

function repel(first: GNode, second: GNode, alpha: number, maxDistanceSquared: number) {
  const dx = first.x - second.x;
  const dy = first.y - second.y;
  const squared = dx * dx + dy * dy || 0.01;
  if (squared > maxDistanceSquared) return;
  const distance = Math.sqrt(squared);
  const separation = first.r + second.r + 18;
  const collision = Math.max(0, separation - distance) * 0.14;
  const force = ((REPEL / squared + collision) * alpha) / distance;
  first.vx += dx * force;
  first.vy += dy * force;
  second.vx -= dx * force;
  second.vy -= dy * force;
}

function repelNearby(nodes: GNode[], alpha: number) {
  // At this distance pairwise force is under 0.03 before cooling.
  const cells = new Map<string, number[]>();
  const cellFor = (x: number, y: number) => `${x},${y}`;
  const positions = nodes.map((node, i) => {
    const x = Math.floor(node.x / REPEL_RANGE);
    const y = Math.floor(node.y / REPEL_RANGE);
    const key = cellFor(x, y);
    const cell = cells.get(key);
    if (cell) cell.push(i);
    else cells.set(key, [i]);
    return { x, y };
  });
  positions.forEach(({ x, y }, i) => {
    for (let dx = -1; dx <= 1; dx++) {
      for (let dy = -1; dy <= 1; dy++) {
        const cell = cells.get(cellFor(x + dx, y + dy));
        if (!cell) continue;
        for (const j of cell) {
          if (j > i) repel(nodes[i]!, nodes[j]!, alpha, REPEL_RANGE ** 2);
        }
      }
    }
  });
}

/**
 * One tick of a small force simulation (repulsion + spring edges + a weak
 * pull to center), run every animation frame and scaled by a cooling
 * `alpha` so the graph settles instead of jittering forever. A node with
 * `fx`/`fy` set (being dragged) is pinned there but still pushes and pulls
 * everything connected to it, so the rest of the graph visibly follows.
 */
export function stepSimulation(
  nodes: GNode[],
  edges: GEdge[],
  index: Map<string, number>,
  width: number,
  height: number,
  alpha: number,
) {
  const cx = width / 2;
  const cy = height / 2;
  if (nodes.length > LARGE_GRAPH) {
    repelNearby(nodes, alpha);
  } else {
    for (let i = 0; i < nodes.length; i++) {
      for (let j = i + 1; j < nodes.length; j++) {
        repel(nodes[i]!, nodes[j]!, alpha, Infinity);
      }
    }
  }
  for (const e of edges) {
    const i = index.get(e.a);
    const j = index.get(e.b);
    if (i === undefined || j === undefined) continue;
    const ni = nodes[i]!;
    const nj = nodes[j]!;
    let dx = nj.x - ni.x;
    let dy = nj.y - ni.y;
    const d = Math.sqrt(dx * dx + dy * dy) || 0.01;
    const f = (d - SPRING_LEN) * SPRING * alpha;
    dx /= d;
    dy /= d;
    ni.vx += dx * f;
    ni.vy += dy * f;
    nj.vx -= dx * f;
    nj.vy -= dy * f;
  }
  for (const n of nodes) {
    if (n.fx !== null && n.fy !== null) {
      n.x = n.fx;
      n.y = n.fy;
      n.vx = 0;
      n.vy = 0;
      continue;
    }
    n.vx += (cx - n.x) * CENTER * alpha;
    n.vy += (cy - n.y) * CENTER * alpha;
    n.vx *= DAMP;
    n.vy *= DAMP;
    n.x += n.vx;
    n.y += n.vy;
  }
}
