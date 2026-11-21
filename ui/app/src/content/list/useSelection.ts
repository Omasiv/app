import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { EntrySummary } from "@pressroom/bridge";

export interface Selection {
  selected: Set<string>;
  /** Flips one row; `range` selects every row between the last one toggled and this one. */
  toggle(path: string, opts?: { range?: boolean }): void;
  /** Selects every row given to the hook. */
  selectAll(): void;
  clear(): void;
  /** Drops every selected row not in `paths`. */
  keepOnly(paths: string[]): void;
  has(path: string): boolean;
}

/** The selected rows (by file path) of the rows currently shown; cleared when `resetKey` changes. */
export function useSelection(rows: EntrySummary[], resetKey: string): Selection {
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const last = useRef<string | null>(null);
  const order = useMemo(() => rows.map((r) => r.ref.path), [rows]);

  useEffect(() => {
    setSelected(new Set());
    last.current = null;
  }, [resetKey]);
  // Rows that left the list (a sync, a delete) leave the selection.
  useEffect(() => {
    setSelected((cur) => {
      const keep = new Set(order);
      const next = new Set([...cur].filter((p) => keep.has(p)));
      return next.size === cur.size ? cur : next;
    });
  }, [order]);

  const toggle = useCallback(
    (path: string, opts?: { range?: boolean }) => {
      // Read before the update runs: it may run after `last` has moved on.
      const from = opts?.range && last.current ? order.indexOf(last.current) : -1;
      const to = order.indexOf(path);
      setSelected((cur) => {
        const next = new Set(cur);
        if (from >= 0 && to >= 0) {
          for (const p of order.slice(Math.min(from, to), Math.max(from, to) + 1)) next.add(p);
        } else if (next.has(path) && !opts?.range) next.delete(path);
        else next.add(path);
        return next;
      });
      last.current = path;
    },
    [order],
  );

  return {
    selected,
    toggle,
    has: (p) => selected.has(p),
    selectAll: () => setSelected(new Set(order)),
    keepOnly: (paths) => setSelected((cur) => new Set([...cur].filter((p) => paths.includes(p)))),
    clear: () => {
      setSelected(new Set());
      last.current = null;
    },
  };
}
