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
  const [async, setAsync] = useState<{ key: string; bySource: Map<string, { source: PaletteSource; rows: Ranked[] }> }>({ key: "", bySource: new Map() });
  const key = `${prefix ?? ""}\u0000${text}`;

  useEffect(() => {
    const remote = active.filter((s) => typeof s.items === "function");
    if (remote.length === 0) return;
    let live = true;
    const timer = setTimeout(() => {
      for (const s of remote) {
        const search = s.items as (q: string) => Promise<PaletteItem[]>;
            // A source that throws at once counts as a failed one.
        new Promise<PaletteItem[]>((resolve) => resolve(search(text))).then(
          (items) => {
            if (!live) return; // a newer query took over
            setAsync((cur) => {
              const bySource = new Map(cur.key === key ? cur.bySource : []);
              bySource.set(s.id, { source: s, rows: rank(items, text, s.limit ?? 5) });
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
    // Rows kept only for this query and this very source (a replaced source, e.g. another site, starts empty).
    const asyncRows = (s: PaletteSource) => {
      const got = async.key === key ? async.bySource.get(s.id) : undefined;
      return got?.source === s ? got.rows : [];
    };
    const groups: ResultGroup[] = [];
    for (const s of active) {
      const rows = typeof s.items === "function" ? asyncRows(s) : rank(s.items, text, s.limit ?? 5);
      if (rows.length) groups.push({ source: s, rows });
    }
    return groups;
  }, [active, async, key, text]);
}
