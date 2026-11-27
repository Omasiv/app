import { useEffect, useRef, useState } from "react";
import type { EditorView } from "@codemirror/view";
import { blocks, inline, type EditAction } from "./actions";

export interface SelectionBarProps {
  view: EditorView | null;
  /** Bumped by the editor when the selection, focus or layout changes. */
  tick: number;
  /** While the mouse is still dragging out a selection, the bar waits. */
  dragging: boolean;
  /** Formats the selection already has. */
  active?: Set<string>;
}

const shown: EditAction[] = [
  ...inline,
  ...blocks.filter((a) => a.id === "h2" || a.id === "quote" || a.id === "list"),
];

/** Formatting for the selected text, floating just above it. */
export function SelectionBar({ view, tick, dragging, active }: SelectionBarProps) {
  const bar = useRef<HTMLDivElement>(null);
  const [at, setAt] = useState<{ x: number; y: number; below: boolean } | null>(null);
  useEffect(() => {
    if (!view || dragging) return setAt(null);
    const { from, to, empty } = view.state.selection.main;
    if (empty || !view.hasFocus) return setAt(null);
    const a = view.coordsAtPos(from);
    const b = view.coordsAtPos(to);
    const box = view.scrollDOM.getBoundingClientRect();
    if (!a || !b) return setAt(null);
    const top = Math.min(a.top, b.top);
    // Off the visible part of the text: nothing to point at.
    if (b.bottom < box.top || top > box.bottom) return setAt(null);
    const left = a.top === b.top ? (a.left + b.right) / 2 : (box.left + box.right) / 2;
    // Too close to the top (under the formatting pill): show it below the selection.
    const below = top - box.top < 96;
    setAt({ x: left, y: below ? Math.max(a.bottom, b.bottom) : top, below });
  }, [view, tick, dragging]);

  useEffect(() => {
    const el = bar.current;
    if (!at || !el) return;
    const r = el.getBoundingClientRect();
    const shift =
      r.left < 8
        ? 8 - r.left
        : r.right > window.innerWidth - 8
          ? window.innerWidth - 8 - r.right
          : 0;
    if (shift) setAt((current) => (current ? { ...current, x: current.x + shift } : current));
  }, [at]);

  if (!at || !view) return null;
  return (
    <div
      ref={bar}
      className={`pe-selbar${at.below ? " below" : ""}`}
      role="toolbar"
      aria-label="Format selection"
      style={{ left: at.x, top: at.y }}
      // Keep the selection: pressing a button mustn't move focus out of the text.
      onMouseDown={(e) => e.preventDefault()}
    >
      {shown.map((a, i) => (
        <button
          key={a.id}
          type="button"
          className={i === inline.length ? "sep" : undefined}
          aria-label={a.label}
          aria-pressed={!!active?.has(a.id)}
          title={a.keys ? `${a.label} (${a.keys})` : a.label}
          onClick={() => a.run(view)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true" className="pe-icon">
            <path d={a.icon} />
          </svg>
        </button>
      ))}
    </div>
  );
}
