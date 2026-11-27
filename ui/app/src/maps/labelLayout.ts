/** One label to place, in screen pixels: its box centre, size and how much it matters. */
export interface LabelBox {
  key: string;
  x: number;
  y: number;
  w: number;
  h: number;
  priority: number;
}

const overlaps = (a: LabelBox, b: LabelBox, gap: number) =>
  Math.abs(a.x - b.x) * 2 < a.w + b.w + gap * 2 && Math.abs(a.y - b.y) * 2 < a.h + b.h + gap * 2;

/**
 * Chooses which labels to draw: the most important first, each kept only if it does not overlap
 * a label already kept. Greedy and deterministic (ties go by key), so a crowded map shows its
 * hubs and the selection's neighbourhood, and more labels appear as the zoom opens space.
 */
export function declutter(labels: LabelBox[], gap = 2, limit = Infinity): Set<string> {
  const order = [...labels].sort(
    (a, b) => b.priority - a.priority || (a.key < b.key ? -1 : a.key > b.key ? 1 : 0),
  );
  const kept: LabelBox[] = [];
  let counted = 0;
  for (const l of order) {
    const chosen = l.priority >= SELECTED;
    if (!chosen && counted >= limit) break;
    if (kept.some((k) => overlaps(l, k, gap))) continue;
    kept.push(l);
    if (!chosen) counted++;
  }
  return new Set(kept.map((l) => l.key));
}

/** A priority at or above this marks the selection and its neighbours: always labelled. */
export const SELECTED = 1e6;

/** How many labels a zoom has room for: few when zoomed out, more as it opens, then no cap. */
export function labelBudget(zoom: number): number {
  if (zoom < 0.15) return 12;
  if (zoom < 0.4) return 30;
  if (zoom < 0.8) return 80;
  return Infinity;
}

/** A cut label that is only a stub ("Cu…") says nothing: better none. */
export const isStub = (text: string) => text.endsWith("…") && [...text].length - 1 < 4;

/** How many links each node has, by key. */
export function degrees(edges: { from: string; to: string }[]): Map<string, number> {
  const d = new Map<string, number>();
  for (const e of edges) {
    d.set(e.from, (d.get(e.from) ?? 0) + 1);
    d.set(e.to, (d.get(e.to) ?? 0) + 1);
  }
  return d;
}
