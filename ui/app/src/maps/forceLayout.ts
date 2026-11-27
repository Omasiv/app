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
const MIN_DISTANCE = 40;
/** The length a spring relaxes to. */
const IDEAL = 160;
const ITERATIONS = 200;
const SEPARATION_PASSES = 200;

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

const isFinite2 = (n: LayoutNode) =>
  typeof n.x === "number" &&
  typeof n.y === "number" &&
  Number.isFinite(n.x) &&
  Number.isFinite(n.y);

/**
 * Places the nodes that have no position with a force-directed pass (repulsion between all
 * nodes, springs along the edges), then pushes apart any two placed nodes that sit closer than
 * MIN_DISTANCE. Nodes with a position keep it exactly. Deterministic for a given seed.
 */
export function forceLayout(nodes: LayoutNode[], edges: LayoutEdge[], seed = 1): LayoutPositions {
  const rand = prng(seed);
  const out: LayoutPositions = {};
  const fixed: LayoutNode[] = [];
  const free: LayoutNode[] = [];
  const seen = new Set<string>();
  for (const n of nodes) {
    if (seen.has(n.key)) continue;
    seen.add(n.key);
    if (isFinite2(n)) {
      fixed.push(n);
      out[n.key] = { x: n.x!, y: n.y! };
    } else free.push(n);
  }
  if (free.length === 0) return out;

  // Free nodes are placed in key order, so the input order does not matter.
  free.sort((a, b) => (a.key < b.key ? -1 : a.key > b.key ? 1 : 0));

  // Start the free nodes on a ring around the fixed ones (or the origin).
  let cx = 0;
  let cy = 0;
  if (fixed.length) {
    for (const n of fixed) {
      cx += out[n.key]!.x;
      cy += out[n.key]!.y;
    }
    cx /= fixed.length;
    cy /= fixed.length;
  }
  const radius = Math.max(IDEAL, Math.sqrt(free.length) * IDEAL * 0.6);
  const pos = new Map<string, { x: number; y: number }>();
  free.forEach((n, i) => {
    const angle = (2 * Math.PI * i) / free.length + rand() * 0.2;
    const r = radius * (0.8 + rand() * 0.4);
    pos.set(n.key, { x: cx + Math.cos(angle) * r, y: cy + Math.sin(angle) * r });
  });
  for (const n of fixed) pos.set(n.key, out[n.key]!);

  const ends = edges
    .filter((e) => e.from !== e.to && pos.has(e.from) && pos.has(e.to))
    .map((e) => [e.from, e.to] as const);
  const movable = new Set(free.map((n) => n.key));
  const keys = [...pos.keys()];

  // Fruchterman-Reingold: repulsion between every pair, attraction along edges, cooling down.
  for (let it = 0; it < ITERATIONS; it++) {
    const temp = IDEAL * (1 - it / ITERATIONS) * 0.5 + 1;
    const disp = new Map<string, { x: number; y: number }>(keys.map((k) => [k, { x: 0, y: 0 }]));
    for (let i = 0; i < keys.length; i++) {
      for (let j = i + 1; j < keys.length; j++) {
        const a = pos.get(keys[i]!)!;
        const b = pos.get(keys[j]!)!;
        let dx = a.x - b.x;
        let dy = a.y - b.y;
        let d = Math.hypot(dx, dy);
        if (d < 1e-6) {
          dx = rand() - 0.5;
          dy = rand() - 0.5;
          d = Math.hypot(dx, dy) || 1;
        }
        const f = (IDEAL * IDEAL) / d;
        const da = disp.get(keys[i]!)!;
        const db = disp.get(keys[j]!)!;
        da.x += (dx / d) * f;
        da.y += (dy / d) * f;
        db.x -= (dx / d) * f;
        db.y -= (dy / d) * f;
      }
    }
    for (const [from, to] of ends) {
      const a = pos.get(from)!;
      const b = pos.get(to)!;
      const dx = a.x - b.x;
      const dy = a.y - b.y;
      const d = Math.hypot(dx, dy) || 1;
      const f = (d * d) / IDEAL;
      const da = disp.get(from)!;
      const db = disp.get(to)!;
      da.x -= (dx / d) * f;
      da.y -= (dy / d) * f;
      db.x += (dx / d) * f;
      db.y += (dy / d) * f;
    }
    for (const k of keys) {
      if (!movable.has(k)) continue;
      const d = disp.get(k)!;
      const len = Math.hypot(d.x, d.y);
      if (len === 0) continue;
      const step = Math.min(len, temp) / len;
      const p = pos.get(k)!;
      p.x += d.x * step;
      p.y += d.y * step;
    }
  }

  // Separation: push a movable node away from any node it is too close to.
  for (let pass = 0; pass < SEPARATION_PASSES; pass++) {
    let moved = false;
    for (let i = 0; i < keys.length; i++) {
      for (let j = i + 1; j < keys.length; j++) {
        const ki = keys[i]!;
        const kj = keys[j]!;
        const mi = movable.has(ki);
        const mj = movable.has(kj);
        if (!mi && !mj) continue;
        const a = pos.get(ki)!;
        const b = pos.get(kj)!;
        let dx = b.x - a.x;
        let dy = b.y - a.y;
        let d = Math.hypot(dx, dy);
        if (d >= MIN_DISTANCE) continue;
        if (d < 1e-6) {
          dx = rand() - 0.5;
          dy = rand() - 0.5;
          d = Math.hypot(dx, dy) || 1;
        }
        const push = MIN_DISTANCE - d + 0.5;
        const ux = dx / d;
        const uy = dy / d;
        const share = mi && mj ? 0.5 : 1;
        if (mi) {
          a.x -= ux * push * share;
          a.y -= uy * push * share;
        }
        if (mj) {
          b.x += ux * push * share;
          b.y += uy * push * share;
        }
        moved = true;
      }
    }
    if (!moved) break;
  }

  for (const n of free) out[n.key] = pos.get(n.key)!;
  return out;
}
