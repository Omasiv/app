import {
  forceLayout,
  type LayoutEdge,
  type LayoutNode,
  type LayoutParams,
  type LayoutPositions,
} from "./forceLayout";

/** Connected components, each a sorted list of keys; the largest first, ties by first key. */
export function componentsOf(keys: string[], edges: LayoutEdge[]): string[][] {
  const parent = new Map<string, string>(keys.map((k) => [k, k]));
  const find = (k: string): string => {
    let r = k;
    while (parent.get(r) !== r) r = parent.get(r)!;
    let c = k;
    while (parent.get(c) !== r) {
      const next = parent.get(c)!;
      parent.set(c, r);
      c = next;
    }
    return r;
  };
  for (const e of edges) {
    if (!parent.has(e.from) || !parent.has(e.to)) continue;
    const a = find(e.from);
    const b = find(e.to);
    if (a !== b) parent.set(a < b ? b : a, a < b ? a : b);
  }
  const groups = new Map<string, string[]>();
  for (const k of keys) {
    const r = find(k);
    const g = groups.get(r);
    if (g) g.push(k);
    else groups.set(r, [k]);
  }
  return [...groups.values()]
    .map((g) => g.sort())
    .sort((a, b) => b.length - a.length || (a[0]! < b[0]! ? -1 : 1));
}

interface Box {
  minX: number;
  minY: number;
  maxX: number;
  maxY: number;
}

function boxOf(pos: LayoutPositions, keys: string[]): Box {
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  for (const k of keys) {
    const p = pos[k]!;
    minX = Math.min(minX, p.x);
    maxX = Math.max(maxX, p.x);
    minY = Math.min(minY, p.y);
    maxY = Math.max(maxY, p.y);
  }
  return { minX, minY, maxX, maxY };
}

/** Space left around each packed component, in map units. */
const GAP = 120;

/**
 * Lays the graph out one connected component at a time, then packs them: components that hold a
 * placed node stay where their nodes are; otherwise the largest sits at the middle; the rest
 * (small groups and single nodes) are shelf-packed in tidy rows below, widest-row-limited and in
 * a fixed order. Deterministic for the same input, seed and params. Placed nodes never move.
 */
export function packedLayout(
  nodes: LayoutNode[],
  edges: LayoutEdge[],
  seed = 1,
  params: LayoutParams = {},
): LayoutPositions {
  const byKey = new Map(nodes.map((n) => [n.key, n]));
  const placed = (n: LayoutNode) =>
    typeof n.x === "number" && typeof n.y === "number" && Number.isFinite(n.x + n.y);
  const comps = componentsOf([...byKey.keys()], edges);
  const out: LayoutPositions = {};
  const anchored: string[][] = [];
  const loose: { keys: string[]; pos: LayoutPositions; box: Box }[] = [];
  for (const keys of comps) {
    const inside = new Set(keys);
    const pos = forceLayout(
      keys.map((k) => byKey.get(k)!),
      edges.filter((e) => inside.has(e.from) && inside.has(e.to)),
      seed,
      params,
    );
    if (keys.some((k) => placed(byKey.get(k)!))) {
      Object.assign(out, pos);
      anchored.push(keys);
    } else {
      // Centre it on the origin before packing.
      const b = boxOf(pos, keys);
      const cx = (b.minX + b.maxX) / 2;
      const cy = (b.minY + b.maxY) / 2;
      const moved: LayoutPositions = {};
      for (const k of keys) moved[k] = { x: pos[k]!.x - cx, y: pos[k]!.y - cy };
      loose.push({ keys, pos: moved, box: boxOf(moved, keys) });
    }
  }
  if (loose.length === 0) return out;

  // The largest loose component is the core when nothing is anchored.
  let occupied: Box | null = anchored.length
    ? anchored.map((k) => boxOf(out, k)).reduce(union)
    : null;
  if (!occupied) {
    const core = loose.shift()!;
    Object.assign(out, core.pos);
    occupied = core.box;
  }
  const rowWidth = Math.max(occupied.maxX - occupied.minX, 900);
  let x = occupied.minX;
  let y = occupied.maxY + GAP;
  let rowH = 0;
  // Biggest first, so each row is of like sizes; ties keep component order (by first key).
  const rest = loose
    .map((c, i) => ({ c, i }))
    .sort((a, b) => b.c.keys.length - a.c.keys.length || a.i - b.i)
    .map((r) => r.c);
  for (const c of rest) {
    const w = c.box.maxX - c.box.minX;
    const h = c.box.maxY - c.box.minY;
    if (x > occupied.minX && x + w > occupied.minX + rowWidth) {
      x = occupied.minX;
      y += rowH + GAP / 2;
      rowH = 0;
    }
    for (const k of c.keys)
      out[k] = { x: x - c.box.minX + c.pos[k]!.x, y: y - c.box.minY + c.pos[k]!.y };
    x += w + GAP / 2;
    rowH = Math.max(rowH, h);
  }
  return out;
}

function union(a: Box, b: Box): Box {
  return {
    minX: Math.min(a.minX, b.minX),
    minY: Math.min(a.minY, b.minY),
    maxX: Math.max(a.maxX, b.maxX),
    maxY: Math.max(a.maxY, b.maxY),
  };
}

/**
 * The bounds of the core cluster: the largest component when it holds a fair share of the nodes
 * (at least 3 nodes), else everything. Far-off small groups and orphans are left out, so a fit
 * frames what matters. Returns the keys.
 */
export function coreKeys(keys: string[], edges: LayoutEdge[]): string[] {
  const comps = componentsOf(keys, edges);
  const main = comps[0];
  return main && main.length >= 3 ? main : keys;
}
