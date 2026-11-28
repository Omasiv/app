import { useEffect, useMemo, useRef, useState, type RefObject } from "react";
import type { EntrySummary } from "@pressroom/bridge";

export interface Selection {
  selected: Set<string>;
  /** Replaces the selection (a CheckboxGroup's onChange). */
  set(paths: string[]): void;
  /** The row clicked last: the anchor for a shift-click range (pass it to CheckboxGroup). */
  anchor: RefObject<string | null>;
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
  const anchor = useRef<string | null>(null);
  const order = useMemo(() => rows.map((r) => r.ref.path), [rows]);

  useEffect(() => {
    setSelected(new Set());
    anchor.current = null;
  }, [resetKey]);
  // Rows that left the list (a sync, a delete) leave the selection.
  useEffect(() => {
    setSelected((cur) => {
      const keep = new Set(order);
      const next = new Set([...cur].filter((p) => keep.has(p)));
      return next.size === cur.size ? cur : next;
    });
  }, [order]);

  return {
    selected,
    anchor,
    set: (paths) => setSelected(new Set(paths)),
    has: (p) => selected.has(p),
    selectAll: () => setSelected(new Set(order)),
    keepOnly: (paths) => setSelected((cur) => new Set([...cur].filter((p) => paths.includes(p)))),
    clear: () => {
      setSelected(new Set());
      anchor.current = null;
    },
  };
}
