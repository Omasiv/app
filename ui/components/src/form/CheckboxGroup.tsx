import { useEffect, useLayoutEffect, useMemo, useRef, type ReactNode, type RefObject } from "react";
import { Checkbox } from "./Checkbox";

export interface CheckboxGroupItem {
  id: string;
  /** The box's accessible name; also its visible label in the default rows. */
  label: string;
  disabled?: boolean;
}

export interface CheckboxGroupRows {
  checked(id: string): boolean;
  /**
   * The native box for one item, placed by the caller (e.g. inside its own row). `className` goes
   * on the input. Shift is read on the click, for range selection.
   */
  box(item: CheckboxGroupItem, className?: string): ReactNode;
}

/**
 * The selection after a click on `id`. With `range` and an anchor (the item clicked last) still
 * in `items`, every enabled item from the anchor to `id` is added, in list order; otherwise the
 * item is flipped. Items already selected keep their place in `value`.
 */
export function rangeSelection(
  items: CheckboxGroupItem[],
  value: string[],
  id: string,
  range: boolean,
  anchor: string | null,
): string[] {
  const from = range && anchor ? items.findIndex((i) => i.id === anchor) : -1;
  const to = items.findIndex((i) => i.id === id);
  if (from >= 0 && to >= 0) {
    const [lo, hi] = [Math.min(from, to), Math.max(from, to)];
    const span = items
      .slice(lo, hi + 1)
      .filter((i) => !i.disabled)
      .map((i) => i.id);
    return [...value, ...span.filter((p) => !value.includes(p))];
  }
  return value.includes(id) ? value.filter((v) => v !== id) : [...value, id];
}

const noop = () => {};

export interface CheckboxGroupProps {
  items: CheckboxGroupItem[];
  /** The selected item ids. */
  value: string[];
  onChange(next: string[]): void;
  "aria-label": string;
  /** Adds a select-all box above the rows, labelled with this text; it selects or clears every enabled item. */
  selectAllLabel?: string;
  /**
   * The anchor for shift-click ranges (the id clicked last). Pass one to share it with other
   * clicks on the same list (e.g. a tile's own modifier click); omit it to keep one here.
   */
  anchor?: RefObject<string | null>;
  /**
   * Lays out the rows yourself: `box(item)` gives the native box for each item. Without it the
   * group renders a labelled Checkbox per item.
   */
  children?: (rows: CheckboxGroupRows) => ReactNode;
}

/**
 * A group of checkboxes over a controlled selection, with shift-click range selection. The
 * group has no box of its own: `display: contents` keeps the rows where the caller put them.
 */
export function CheckboxGroup({
  items,
  value,
  onChange,
  "aria-label": label,
  selectAllLabel,
  anchor,
  children,
}: CheckboxGroupProps) {
  const ownAnchor = useRef<string | null>(null);
  const last = anchor ?? ownAnchor;
  const selected = useMemo(() => new Set(value), [value]);
  // The selection as of the last change this group made. A second click before the parent has
  // re-rendered (two in one tick) builds on it, not on the stale `value` prop.
  const current = useRef(value);
  useLayoutEffect(() => {
    current.current = value;
  });
  // A cleared selection starts a fresh range.
  useEffect(() => {
    if (value.length === 0) last.current = null;
  }, [value.length, last]);

  const emit = (next: string[]) => {
    current.current = next;
    onChange(next);
  };
  const commit = (id: string, range: boolean) => {
    const next = rangeSelection(items, current.current, id, range, last.current);
    last.current = id;
    emit(next);
  };
  const rows: CheckboxGroupRows = {
    checked: (id) => selected.has(id),
    box: (item, className) => (
      <input
        type="checkbox"
        className={className}
        checked={selected.has(item.id)}
        disabled={item.disabled ?? false}
        aria-label={item.label}
        onChange={noop}
        onClick={(e) => commit(item.id, e.shiftKey)}
      />
    ),
  };

  const enabled = items.filter((i) => !i.disabled).map((i) => i.id);
  const allOn = enabled.length > 0 && enabled.every((id) => selected.has(id));

  return (
    <div role="group" aria-label={label} style={{ display: "contents" }}>
      {selectAllLabel !== undefined && (
        <Checkbox
          label={selectAllLabel}
          checked={allOn}
          onChange={(on) => {
            const cur = current.current;
            emit(
              on
                ? [...cur, ...enabled.filter((id) => !cur.includes(id))]
                : cur.filter((v) => !enabled.includes(v)),
            );
          }}
        />
      )}
      {children
        ? children(rows)
        : items.map((item) => (
            <Checkbox
              key={item.id}
              label={item.label}
              checked={selected.has(item.id)}
              disabled={item.disabled}
              onChange={noop}
              onClick={(e) => commit(item.id, e.shiftKey)}
            />
          ))}
    </div>
  );
}
