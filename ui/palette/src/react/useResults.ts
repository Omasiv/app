import { useEffect, useMemo, useState } from "react";
import { parseQuery, rank, visibleWhenEmpty, wanted, type PaletteItem, type PaletteSource, type Ranked } from "../search";

export interface ResultGroup {
  source: PaletteSource;
  rows: Ranked[];
}

const DEBOUNCE = 80;

/** Ranked groups for a query; async sources answer after a short pause, and only for the latest query. */
export function useResults(query: string, sources: PaletteSource[]): ResultGroup[] {
  const { prefix, text } = useMemo(() => parseQuery(query), [query]);
  const active = useMemo(() => sources.filter((s) => wanted(s, prefix) && visibleWhenEmpty(s, text)), [sources, prefix, text]);
  const [async, setAsync] = useState<{ key: string; bySource: Map<string, Ranked[]> }>({ key: "", bySource: new Map() });
  const key = `${prefix ?? ""}\u0000${text}`;

  useEffect(() => {
    const remote = active.filter((s) => typeof s.items === "function");
    if (remote.length === 0) return;
    let live = true;
    const timer = setTimeout(() => {
      for (const s of remote) {
        const search = s.items as (q: string) => Promise<PaletteItem[]>;
            search(text).then(
          (items) => {
            if (!live) return; // a newer query took over
            setAsync((cur) => {
              const bySource = new Map(cur.key === key ? cur.bySource : []);
              bySource.set(s.id, rank(items, text, s.limit ?? 5));
              return { key, bySource };
            });
          },
          () => {
            // A failing source shows nothing; the others still answer.
          },
        );
      }
    }, DEBOUNCE);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [active, text, key]);

  return useMemo(() => {
    const groups: ResultGroup[] = [];
    for (const s of active) {
      const rows = typeof s.items === "function" ? (async.key === key ? async.bySource.get(s.id) : undefined) ?? [] : rank(s.items, text, s.limit ?? 5);
      if (rows.length) groups.push({ source: s, rows });
    }
    return groups;
  }, [active, async, key, text]);
}
