import { useCallback, useEffect, useState, type ReactNode } from "react";
import { useTabIndicator } from "./useTabIndicator";

/**
 * A pill of tabs that scrolls sideways when it does not fit: tabs snap into place, arrows
 * appear at an edge when more tabs lie beyond it, and the chosen tab is kept in view.
 * `choice` is whatever changes when another tab is chosen.
 */
export function TabStrip({
  label,
  choice,
  className = "",
  children,
}: {
  label: string;
  choice: string;
  className?: string;
  children: ReactNode;
}) {
  const ref = useTabIndicator<HTMLDivElement>(choice);
  const [edge, setEdge] = useState({ left: false, right: false });

  const measure = useCallback(() => {
    const el = ref.current;
    if (!el) return;
    const left = el.scrollLeft > 2;
    const right = el.scrollLeft + el.clientWidth < el.scrollWidth - 2;
    setEdge((e) => (e.left === left && e.right === right ? e : { left, right }));
  }, [ref]);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    measure();
    el.addEventListener("scroll", measure, { passive: true });
    const resize = typeof ResizeObserver !== "undefined" ? new ResizeObserver(measure) : null;
    resize?.observe(el);
    return () => {
      el.removeEventListener("scroll", measure);
      resize?.disconnect();
    };
  }, [ref, measure, children]);

  // The chosen tab scrolls into view, snapped to the start.
  useEffect(() => {
    const el = ref.current;
    const on = el?.querySelector<HTMLElement>('[aria-selected="true"]');
    if (!el || !on) return;
    if (
      on.offsetLeft < el.scrollLeft ||
      on.offsetLeft + on.offsetWidth > el.scrollLeft + el.clientWidth
    ) {
      const reduce =
        typeof window !== "undefined" &&
        window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
      el.scrollTo?.({
        left: Math.max(0, on.offsetLeft - 34),
        behavior: reduce ? "auto" : "smooth",
      });
    }
  }, [ref, choice]);

  // An arrow moves to the next tab that is cut off, so the strip always rests on a tab's edge.
  const step = (dir: -1 | 1) => {
    const el = ref.current;
    if (!el) return;
    const tabs = [...el.querySelectorAll<HTMLElement>('[role="tab"]')];
    const view = { from: el.scrollLeft, to: el.scrollLeft + el.clientWidth };
    const next =
      dir === 1
        ? tabs.find((t) => t.offsetLeft + t.offsetWidth > view.to - 1)
        : [...tabs].reverse().find((t) => t.offsetLeft < view.from + 1);
    if (!next) return;
    const left =
      dir === 1 ? next.offsetLeft + next.offsetWidth - el.clientWidth + 34 : next.offsetLeft - 34;
    el.scrollTo?.({ left: Math.max(0, left), behavior: "smooth" });
  };

  return (
    <div
      className={`pr-tabs-wrap${edge.left ? " more-left" : ""}${edge.right ? " more-right" : ""}`}
    >
      <div ref={ref} role="tablist" aria-label={label} className={`pr-hl-tabs ${className}`.trim()}>
        {children}
      </div>
      {edge.left && (
        <button
          type="button"
          className="pr-tabs-arrow l"
          aria-label="Show earlier tabs"
          onClick={() => step(-1)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M15 6l-6 6 6 6" />
          </svg>
        </button>
      )}
      {edge.right && (
        <button
          type="button"
          className="pr-tabs-arrow r"
          aria-label="Show more tabs"
          onClick={() => step(1)}
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M9 6l6 6-6 6" />
          </svg>
        </button>
      )}
    </div>
  );
}
