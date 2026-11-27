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

/** Best fuzzy matches on the title or an alias, at most `limit`; with no text, the first items as they are. */
export function rank(items: PaletteItem[], text: string, limit: number): Ranked[] {
  if (!text) return items.slice(0, limit).map((item) => ({ item, highlight: [] }));
  const hits: Ranked[] = [];
  for (const item of items) {
    // A loose fuzzy hit (letters scattered over the title) counts for less than a word in it.
    const title = fuzzysort.single(text, item.title);
    let best: Ranked | null = title
      ? {
          item,
          highlight: ranges(title.indexes),
          score: title.score * (literalScore(item.title, text) || 0.6),
        }
      : null;
    for (const alias of item.aliases ?? []) {
      const hit = fuzzysort.single(text, alias);
      if (!hit) continue;
      // An alias find marks nothing in the title, and ranks just under a title find.
      const score = hit.score * (literalScore(alias, text) || 0.6) * 0.95;
      if (!best || score > (best.score ?? 0)) best = { item, highlight: [], score };
    }
    if (best) hits.push(best);
  }
  return hits.sort((a, b) => (b.score ?? 0) - (a.score ?? 0)).slice(0, limit);
}

const words = (text: string) => text.toLowerCase().split(/\s+/).filter(Boolean);

/** Every place a query word occurs in the text, as merged ranges. */
export function occurrences(text: string, query: string): [number, number][] {
  const low = text.toLowerCase();
  const marks: number[] = [];
  for (const w of words(query)) {
    for (let at = low.indexOf(w); at >= 0; at = low.indexOf(w, at + w.length))
      for (let i = at; i < at + w.length; i++) marks.push(i);
  }
  return ranges([...new Set(marks)]);
}

/** How a title holds the query: 1 starts with it, 0.9 a word starts with it, 0.75 contains every
 * word, 0 none of that. */
export function literalScore(title: string, query: string): number {
  const t = title.toLowerCase();
  const q = query.trim().toLowerCase();
  if (!q) return 0;
  if (t.startsWith(q)) return 1;
  if (new RegExp(`(^|[^\\p{L}\\p{N}])${q.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}`, "u").test(t))
    return 0.9;
  return words(q).every((w) => t.includes(w)) ? 0.75 : 0;
}

/** One line of the text around its first match, at most `max` characters. */
export function excerpt(text: string, query: string, max = 110): string {
  const flat = text.replace(/\s+/g, " ").trim();
  if (flat.length <= max) return flat;
  const low = flat.toLowerCase();
  const first = words(query)
    .map((w) => low.indexOf(w))
    .filter((i) => i >= 0)
    .sort((a, b) => a - b)[0];
  if (first === undefined || first < max * 0.6) return flat.slice(0, max).trimEnd() + "…";
  const start = Math.max(0, first - Math.floor(max * 0.3));
  const cut = flat.slice(start, start + max).trim();
  return "…" + cut + (start + max < flat.length ? "…" : "");
}

/**
 * Rows a source already ranked (a full-text search): titles that hold the query go first, then
 * the ones that match only in the text; every row gets its matches marked.
 */
export function mark(items: PaletteItem[], text: string, limit: number): Ranked[] {
  return items
    .map((item, i) => {
      const lit = text ? literalScore(item.title, text) : 0;
      const sub = item.subtitle ? excerpt(item.subtitle, text) : undefined;
      return {
        i,
        r: {
          item,
          highlight: text ? occurrences(item.title, text) : [],
          // A hit only in the body is still a hit, just a weaker one than a command's title.
          score: text ? (lit ? 0.5 + lit * 0.45 : 0.3) : 0,
          sub: sub ? { text: sub, highlight: text ? occurrences(sub, text) : [] } : undefined,
        } satisfies Ranked,
      };
    })
    .sort((a, b) => b.r.score - a.r.score || a.i - b.i)
    .slice(0, limit)
    .map((x) => x.r);
}
