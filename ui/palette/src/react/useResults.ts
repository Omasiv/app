import { useEffect, useMemo, useState } from "react";
import {
  mark,
  parseQuery,
  rank,
  visibleWhenEmpty,
  wanted,
  type PaletteItem,
  type PaletteSource,
  type Ranked,
} from "../search";

export interface ResultGroup {
  source: PaletteSource;
  rows: Ranked[];
  notice?: string;
}

const DEBOUNCE = 80;

/** Ranked groups for a query; async sources answer after a short pause, and only for the latest query. */
export function useResults(query: string, sources: PaletteSource[]): ResultGroup[] {
  const { prefix, text } = useMemo(() => parseQuery(query), [query]);
  const active = useMemo(
    () => sources.filter((s) => wanted(s, prefix) && visibleWhenEmpty(s, text)),
    [sources, prefix, text],
  );
  const [async, setAsync] = useState<{
    key: string;
    bySource: Map<string, { source: PaletteSource; rows: Ranked[]; notice?: string }>;
  }>({ key: "", bySource: new Map() });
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
              const notice = items.find((item) => item.status)?.title;
              const selectable = items.filter((item) => !item.status);
              bySource.set(s.id, {
                source: s,
                notice,
                rows: s.ranked
                  ? mark(selectable, text, s.limit ?? 5)
                  : rank(selectable, text, s.limit ?? 5),
              });
              return { key, bySource };
            });
          },
          () => {
            if (!live || !s.ranked) return;
            setAsync((cur) => {
              const bySource = new Map(cur.key === key ? cur.bySource : []);
              bySource.set(s.id, { source: s, rows: [], notice: "Search unavailable. Try again." });
              return { key, bySource };
            });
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
      const got = async.key === key ? async.bySource.get(s.id) : undefined;
      const notice = got?.source === s ? got.notice : undefined;
      if (rows.length || notice) groups.push({ source: s, rows, notice });
    }
    if (!text) return groups;
    // A group tied to what had focus leads; then the best match; ties keep the sources' order.
    const best = (g: ResultGroup) => (g.source.priority ? 2 : 0) + (g.rows[0]?.score ?? 0);
    return groups
      .map((g, i) => ({ g, i }))
      .sort((a, b) => best(b.g) - best(a.g) || a.i - b.i)
      .map((x) => x.g);
  }, [active, async, key, text]);
}
