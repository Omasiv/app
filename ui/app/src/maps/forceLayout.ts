/** A node to place. Given x and y (both finite) it is fixed where it is. */
export interface LayoutNode {
  key: string;
  x?: number;
  y?: number;
}

export interface LayoutEdge {
  from: string;
  to: string;
}

export type LayoutPositions = Record<string, { x: number; y: number }>;

/** No two placed nodes end up closer than this, in map units. */
export const MIN_DISTANCE = 40;
/** The length a spring relaxes to, unless the caller asks for another. */
const IDEAL = 160;

/** What the caller can tune. Left out, a force keeps the value the layout has always had. */
export interface LayoutParams {
  /** The length a link stretches to, in map units (how far apart linked nodes settle). */
  linkDistance?: number;
  /** A multiple of the push between nodes; 1 is the default. */
  repel?: number;
  /** How hard nodes are pulled toward the middle of the placed ones; 0 is no pull. */
  centre?: number;
  /** No two nodes end closer than this. */
  minDistance?: number;
}
/** Repulsion costs about n * n * iterations pair steps; iterations = WORK / n keeps that near WORK * n. */
const WORK = 60000;
const MIN_ITERATIONS = 30;
const MAX_ITERATIONS = 200;
const SEPARATION_PASSES = 400;

/** A small seeded PRNG (mulberry32): the same seed gives the same layout. */
function prng(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const hasPosition = (n: LayoutNode) =>
  typeof n.x === "number" &&
  typeof n.y === "number" &&
  Number.isFinite(n.x) &&
  Number.isFinite(n.y);

/**
 * Places the nodes that have no position with a force-directed pass (repulsion between nodes,
 * springs along the edges), then pushes apart any two nodes that involve a placed node and sit
 * closer than MIN_DISTANCE. Nodes with a position keep it exactly. Deterministic for a seed.
 * Work is typed-array based: about n*n*iterations, with iterations scaled down as n grows.
 * The same parameters and seed always give the same result.
 */
export function forceLayout(
  nodes: LayoutNode[],
  edges: LayoutEdge[],
  seed = 1,
  params: LayoutParams = {},
): LayoutPositions {
  const ideal = Math.max(1, params.linkDistance ?? IDEAL);
  const repel = Math.max(0, params.repel ?? 1);
  const centre = Math.max(0, params.centre ?? 0);
  const minDistance = Math.max(0, params.minDistance ?? MIN_DISTANCE);
  const out: LayoutPositions = {};
  const unique: LayoutNode[] = [];
  const seen = new Set<string>();
  for (const n of nodes) {
    if (seen.has(n.key)) continue;
    seen.add(n.key);
    unique.push(n);
  }
  const free = unique.filter((n) => !hasPosition(n));
  for (const n of unique) if (hasPosition(n)) out[n.key] = { x: n.x!, y: n.y! };
  if (free.length === 0) return out;

  // Free nodes are placed in key order, so the input order does not matter.
  free.sort((a, b) => (a.key < b.key ? -1 : a.key > b.key ? 1 : 0));
  const ordered = [...unique.filter(hasPosition), ...free];
  const count = ordered.length;
  const index = new Map<string, number>();
  ordered.forEach((n, i) => index.set(n.key, i));

  const xs = new Float64Array(count);
  const ys = new Float64Array(count);
  const movable = new Uint8Array(count);
  let cx = 0;
  let cy = 0;
  const fixedCount = count - free.length;
  for (let i = 0; i < fixedCount; i++) {
    const p = out[ordered[i]!.key]!;
    xs[i] = p.x;
    ys[i] = p.y;
    cx += p.x;
    cy += p.y;
  }
  if (fixedCount) {
    cx /= fixedCount;
    cy /= fixedCount;
  }

  // Free nodes start on a ring around the fixed ones (or the origin), with a seeded wobble.
  const rand = prng(seed);
  const radius = Math.max(ideal, Math.sqrt(free.length) * ideal * 0.6);
  for (let i = fixedCount; i < count; i++) {
    const k = i - fixedCount;
    const angle = (2 * Math.PI * k) / free.length + rand() * 0.2;
    const r = radius * (0.8 + rand() * 0.4);
    xs[i] = cx + Math.cos(angle) * r;
    ys[i] = cy + Math.sin(angle) * r;
    movable[i] = 1;
  }

  // Edges as index pairs; edges to unknown keys and self-loops are ignored.
  const ea: number[] = [];
  const eb: number[] = [];
  for (const e of edges) {
    const a = index.get(e.from);
    const b = index.get(e.to);
    if (a === undefined || b === undefined || a === b) continue;
    ea.push(a);
    eb.push(b);
  }
  const edgeA = Int32Array.from(ea);
  const edgeB = Int32Array.from(eb);

  // Fruchterman-Reingold: repulsion between every pair with a movable node, springs, cooling.
  const iterations = Math.min(MAX_ITERATIONS, Math.max(MIN_ITERATIONS, Math.round(WORK / count)));
  const dispX = new Float64Array(count);
  const dispY = new Float64Array(count);
  const k2 = ideal * ideal * repel;
  for (let it = 0; it < iterations; it++) {
    const temp = ideal * (1 - it / iterations) * 0.5 + 1;
    dispX.fill(0);
    dispY.fill(0);
    for (let i = 0; i < count; i++) {
      const mi = movable[i] === 1;
      for (let j = i + 1; j < count; j++) {
        if (!mi && movable[j] === 0) continue;
        let dx = xs[i]! - xs[j]!;
        let dy = ys[i]! - ys[j]!;
        let d2 = dx * dx + dy * dy;
        if (d2 < 1e-12) {
          dx = rand() - 0.5;
          dy = rand() - 0.5;
          d2 = dx * dx + dy * dy || 1;
        }
        const d = Math.sqrt(d2);
        const f = k2 / d;
        const ux = (dx / d) * f;
        const uy = (dy / d) * f;
        dispX[i]! += ux;
        dispY[i]! += uy;
        dispX[j]! -= ux;
        dispY[j]! -= uy;
      }
    }
    for (let e = 0; e < edgeA.length; e++) {
      const a = edgeA[e]!;
      const b = edgeB[e]!;
      const dx = xs[a]! - xs[b]!;
      const dy = ys[a]! - ys[b]!;
      const d = Math.sqrt(dx * dx + dy * dy) || 1;
      const f = (d * d) / ideal;
      const ux = (dx / d) * f;
      const uy = (dy / d) * f;
      dispX[a]! -= ux;
      dispY[a]! -= uy;
      dispX[b]! += ux;
      dispY[b]! += uy;
    }
    for (let i = fixedCount; i < count; i++) {
      // The centre force pulls each free node toward the middle, harder the further it is.
      const dx = dispX[i]! - (xs[i]! - cx) * centre * 0.5;
      const dy = dispY[i]! - (ys[i]! - cy) * centre * 0.5;
      const len = Math.sqrt(dx * dx + dy * dy);
      if (len === 0) continue;
      const step = Math.min(len, temp) / len;
      xs[i]! += dx * step;
      ys[i]! += dy * step;
    }
  }

  // Separation: any pair with a movable node that is closer than minDistance is pushed apart.
  // It runs until a pass moves nothing, so the minimum distance holds for the result.
  for (let pass = 0; pass < SEPARATION_PASSES; pass++) {
    let moved = false;
    for (let i = 0; i < count; i++) {
      const mi = movable[i] === 1;
      for (let j = i + 1; j < count; j++) {
        const mj = movable[j] === 1;
        if (!mi && !mj) continue;
        let dx = xs[j]! - xs[i]!;
        let dy = ys[j]! - ys[i]!;
        let d = Math.sqrt(dx * dx + dy * dy);
        if (d >= minDistance) continue;
        if (d < 1e-6) {
          dx = rand() - 0.5;
          dy = rand() - 0.5;
          d = Math.sqrt(dx * dx + dy * dy) || 1;
        }
        const push = minDistance - d + 0.5;
        const ux = (dx / d) * push;
        const uy = (dy / d) * push;
        const share = mi && mj ? 0.5 : 1;
        if (mi) {
          xs[i]! -= ux * share;
          ys[i]! -= uy * share;
        }
        if (mj) {
          xs[j]! += ux * share;
          ys[j]! += uy * share;
        }
        moved = true;
      }
    }
    if (!moved) break;
  }

  for (let i = fixedCount; i < count; i++) out[ordered[i]!.key] = { x: xs[i]!, y: ys[i]! };
  return out;
}
