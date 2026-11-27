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
export function declutter(labels: LabelBox[], gap = 2): Set<string> {
  const order = [...labels].sort(
    (a, b) => b.priority - a.priority || (a.key < b.key ? -1 : a.key > b.key ? 1 : 0),
  );
  const kept: LabelBox[] = [];
  for (const l of order) if (!kept.some((k) => overlaps(l, k, gap))) kept.push(l);
  return new Set(kept.map((l) => l.key));
}

/** How many links each node has, by key. */
export function degrees(edges: { from: string; to: string }[]): Map<string, number> {
  const d = new Map<string, number>();
  for (const e of edges) {
    d.set(e.from, (d.get(e.from) ?? 0) + 1);
    d.set(e.to, (d.get(e.to) ?? 0) + 1);
  }
  return d;
}
