import fuzzysort from "fuzzysort";
import type { PaletteItem, Ranked } from "./types";

/** Merges matched indexes into [start, end) ranges. */
function ranges(indexes: ReadonlyArray<number>): [number, number][] {
  const out: [number, number][] = [];
  for (const i of [...indexes].sort((a, b) => a - b)) {
    const last = out[out.length - 1];
    if (last && last[1] === i) last[1] = i + 1;
    else out.push([i, i + 1]);
  }
  return out;
}

/** Best fuzzy matches on the title, at most `limit`; with no text, the first items as they are. */
export function rank(items: PaletteItem[], text: string, limit: number): Ranked[] {
  if (!text) return items.slice(0, limit).map((item) => ({ item, highlight: [] }));
  return fuzzysort
    .go(text, items, { key: "title", limit })
    .map((r) => ({ item: r.obj, highlight: ranges(r.indexes) }));
}
