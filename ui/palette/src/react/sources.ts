import type { PaletteSource } from "../search";

/** The palette's sources by context; a higher rank (later first render) wins an id. */
export interface SourceStore {
  nextRank(): number;
  set(key: number, rank: number, source: PaletteSource): void;
  remove(key: number): void;
  /** One per id (highest rank), in rank order. */
  list(): PaletteSource[];
  version(): number;
  subscribe(fn: () => void): () => void;
}

export function createSourceStore(): SourceStore {
  const entries = new Map<number, { rank: number; source: PaletteSource }>();
  const listeners = new Set<() => void>();
  let ranks = 0;
  let ver = 0;
  let cached: { ver: number; list: PaletteSource[] } | null = null;
  const notify = () => {
    ver++;
    listeners.forEach((f) => f());
  };
  return {
    nextRank: () => ranks++,
    set(key, rank, source) {
      entries.set(key, { rank, source });
      notify();
    },
    remove(key) {
      if (entries.delete(key)) notify();
    },
    list() {
      if (cached?.ver === ver) return cached.list;
      const byId = new Map<string, { rank: number; source: PaletteSource }>();
      for (const e of entries.values()) {
        const cur = byId.get(e.source.id);
        if (!cur || e.rank > cur.rank) byId.set(e.source.id, e);
      }
      const list = [...byId.values()].sort((a, b) => a.rank - b.rank).map((e) => e.source);
      cached = { ver, list };
      return list;
    },
    version: () => ver,
    subscribe(fn) {
      listeners.add(fn);
      return () => void listeners.delete(fn);
    },
  };
}
