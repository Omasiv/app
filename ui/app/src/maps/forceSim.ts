import type { LayoutEdge, LayoutParams, LayoutPositions } from "./forceLayout";
import { MIN_DISTANCE } from "./forceLayout";

/** What a tick leaves: alpha below this stops the simulation. */
export const ALPHA_MIN = 0.01;
/** A change of forces restarts the simulation warm, at this alpha (a fresh layout starts at 1). */
export const WARM_ALPHA = 0.5;
const ALPHA_DECAY = 0.045;
const VELOCITY_DECAY = 0.55;

export interface ForceSim {
  /** The positions now. */
  positions(): LayoutPositions;
  /** Moves the nodes one step toward equilibrium. Returns false once the simulation has cooled. */
  tick(): boolean;
  /** Takes new forces and restarts warm: the nodes glide from where they are. */
  setParams(params: LayoutParams): void;
  reheat(alpha?: number): void;
  alpha(): number;
}

/** A small seeded PRNG (mulberry32), used only to part nodes that sit on the same spot. */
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

/**
 * An incremental force simulation, in steps a caller runs once per animation frame. It cools like
 * d3-force: each step scales the forces by alpha, which decays toward 0. Nodes in `fixed` never
 * move but still push and pull the rest. Repulsion looks only at nearby nodes (a grid), so a
 * step is cheap for hundreds of nodes. Deterministic for the same start, edges, params and seed.
 */
export function createForceSim(
  start: LayoutPositions,
  fixed: ReadonlySet<string>,
  edges: LayoutEdge[],
  initial: LayoutParams,
  seed = 1,
  /** The component of each node: repulsion and the centre pull work within a component, so a
   * packed layout keeps its shelves. Left out, the whole graph is one group. */
  groups?: ReadonlyMap<string, number>,
): ForceSim {
  const keys = Object.keys(start).sort();
  const n = keys.length;
  const index = new Map(keys.map((k, i) => [k, i]));
  const xs = new Float64Array(n);
  const ys = new Float64Array(n);
  const vx = new Float64Array(n);
  const vy = new Float64Array(n);
  const pinned = new Uint8Array(n);
  keys.forEach((k, i) => {
    xs[i] = start[k]!.x;
    ys[i] = start[k]!.y;
    pinned[i] = fixed.has(k) ? 1 : 0;
  });
  const grp = new Int32Array(n);
  keys.forEach((k, i) => (grp[i] = groups?.get(k) ?? 0));
  const groupCount = n ? Math.max(...grp) + 1 : 0;
  const ea: number[] = [];
  const eb: number[] = [];
  for (const e of edges) {
    const a = index.get(e.from);
    const b = index.get(e.to);
    if (a !== undefined && b !== undefined && a !== b) {
      ea.push(a);
      eb.push(b);
    }
  }
  const rand = prng(seed);
  let params = initial;
  let alpha = 0;

  const grid = new Map<number, number[]>();
  const cellKey = (cx: number, cy: number) => cx * 73856093 + cy * 19349663;

  const tick = (): boolean => {
    if (alpha < ALPHA_MIN) return false;
    alpha += (0 - alpha) * ALPHA_DECAY;
    const ideal = Math.max(1, params.linkDistance ?? 160);
    const repel = Math.max(0, params.repel ?? 1);
    const centre = Math.max(0, params.centre ?? 0);
    const minD = Math.max(0, params.minDistance ?? MIN_DISTANCE);
    const reach = Math.max(ideal * 3, minD * 2);

    // The centre force pulls each node toward the middle of its own component.
    const gx = new Float64Array(groupCount);
    const gy = new Float64Array(groupCount);
    const gn = new Float64Array(groupCount);
    for (let i = 0; i < n; i++) {
      gx[grp[i]!]! += xs[i]!;
      gy[grp[i]!]! += ys[i]!;
      gn[grp[i]!]! += 1;
    }

    grid.clear();
    for (let i = 0; i < n; i++) {
      const k = cellKey(Math.floor(xs[i]! / reach), Math.floor(ys[i]! / reach));
      const cell = grid.get(k);
      if (cell) cell.push(i);
      else grid.set(k, [i]);
    }
    const k2 = ideal * ideal * repel;
    for (let i = 0; i < n; i++) {
      const gx = Math.floor(xs[i]! / reach);
      const gy = Math.floor(ys[i]! / reach);
      for (let ox = -1; ox <= 1; ox++) {
        for (let oy = -1; oy <= 1; oy++) {
          const cell = grid.get(cellKey(gx + ox, gy + oy));
          if (!cell) continue;
          for (const j of cell) {
            if (j <= i) continue;
            if (pinned[i] === 1 && pinned[j] === 1) continue;
            if (grp[i] !== grp[j]) continue;
            let dx = xs[i]! - xs[j]!;
            let dy = ys[i]! - ys[j]!;
            let d2 = dx * dx + dy * dy;
            if (d2 > reach * reach) continue;
            if (d2 < 1e-9) {
              dx = rand() - 0.5;
              dy = rand() - 0.5;
              d2 = dx * dx + dy * dy || 1;
            }
            const d = Math.sqrt(d2);
            const f = (k2 / d) * alpha * 0.1;
            const ux = (dx / d) * f;
            const uy = (dy / d) * f;
            vx[i]! += ux;
            vy[i]! += uy;
            vx[j]! -= ux;
            vy[j]! -= uy;
          }
        }
      }
    }
    for (let e = 0; e < ea.length; e++) {
      const a = ea[e]!;
      const b = eb[e]!;
      const dx = xs[b]! - xs[a]!;
      const dy = ys[b]! - ys[a]!;
      const d = Math.sqrt(dx * dx + dy * dy) || 1;
      const f = (d - ideal) * 0.3 * alpha;
      const ux = (dx / d) * f;
      const uy = (dy / d) * f;
      vx[a]! += ux;
      vy[a]! += uy;
      vx[b]! -= ux;
      vy[b]! -= uy;
    }
    for (let i = 0; i < n; i++) {
      if (pinned[i] === 1) continue;
      const g = grp[i]!;
      vx[i]! -= (xs[i]! - gx[g]! / gn[g]!) * centre * 0.1 * alpha;
      vy[i]! -= (ys[i]! - gy[g]! / gn[g]!) * centre * 0.1 * alpha;
      vx[i]! *= VELOCITY_DECAY;
      vy[i]! *= VELOCITY_DECAY;
      xs[i]! += vx[i]!;
      ys[i]! += vy[i]!;
    }
    // Collision: nodes closer than minDistance are parted, whatever alpha is.
    if (minD > 0) {
      for (let i = 0; i < n; i++) {
        const gx = Math.floor(xs[i]! / reach);
        const gy = Math.floor(ys[i]! / reach);
        for (let ox = -1; ox <= 1; ox++) {
          for (let oy = -1; oy <= 1; oy++) {
            const cell = grid.get(cellKey(gx + ox, gy + oy));
            if (!cell) continue;
            for (const j of cell) {
              if (j <= i || (pinned[i] === 1 && pinned[j] === 1)) continue;
              const dx = xs[j]! - xs[i]!;
              const dy = ys[j]! - ys[i]!;
              const d = Math.sqrt(dx * dx + dy * dy);
              if (d >= minD || d < 1e-6) continue;
              const push = (minD - d) / 2;
              const ux = (dx / d) * push;
              const uy = (dy / d) * push;
              const share = pinned[i] === 1 || pinned[j] === 1 ? 2 : 1;
              if (pinned[i] === 0) {
                xs[i]! -= ux * share;
                ys[i]! -= uy * share;
              }
              if (pinned[j] === 0) {
                xs[j]! += ux * share;
                ys[j]! += uy * share;
              }
            }
          }
        }
      }
    }
    return alpha >= ALPHA_MIN;
  };

  return {
    positions() {
      const out: LayoutPositions = {};
      for (let i = 0; i < n; i++) out[keys[i]!] = { x: xs[i]!, y: ys[i]! };
      return out;
    },
    tick,
    setParams(p) {
      params = p;
      alpha = Math.max(alpha, WARM_ALPHA);
    },
    reheat(a = WARM_ALPHA) {
      alpha = Math.max(alpha, a);
    },
    alpha: () => alpha,
  };
}
