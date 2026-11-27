import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";

const reduced = () =>
  typeof window !== "undefined" &&
  !!window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
const priorChoices = new Map<string, string>();

/**
 * Measures a tablist: where the chosen tab sits (for the highlight behind it), whether more
 * tabs lie past either edge, and keeps the chosen tab in view. `choice` changes with the tab.
 */
export function useTabsLayout(id: string, choice: string, tabCount = 0) {
  const ref = useRef<HTMLElement | null>(null);
  const measurementEnabled = useRef(true);
  const [ind, setInd] = useState<{ x: number; w: number } | null>(null);
  // The highlight slides only after its first placement, so it doesn't sweep in from the edge.
  const [ready, setReady] = useState(false);
  const [edge, setEdge] = useState({ left: false, right: false });

  const measure = useCallback(() => {
    if (!measurementEnabled.current) return;
    const el = ref.current;
    if (!el) return;
    const on = el.querySelector<HTMLElement>('[data-tabs-current="true"]');
    if (on)
      setInd((i) =>
        i?.x === on.offsetLeft && i.w === on.offsetWidth
          ? i
          : { x: on.offsetLeft, w: on.offsetWidth },
      );
    const left = el.scrollLeft > 2;
    const right = el.scrollLeft + el.clientWidth < el.scrollWidth - 2;
    setEdge((e) => (e.left === left && e.right === right ? e : { left, right }));
  }, []);

  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const previous = priorChoices.get(id);
    if (previous && previous !== choice) {
      measurementEnabled.current = false;
      const old = [...el.querySelectorAll<HTMLElement>("[data-tabs-item]")].find(
        (tab) => tab.dataset.tabsValue === previous,
      );
      if (old) setInd({ x: old.offsetLeft, w: old.offsetWidth });
    } else {
      measure();
    }
    priorChoices.set(id, choice);
    const frame = requestAnimationFrame(() => {
      measurementEnabled.current = true;
      measure();
      setReady(true);
    });
    return () => cancelAnimationFrame(frame);
  }, [id, choice, measure]);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    el.addEventListener("scroll", measure, { passive: true });
    const ro = typeof ResizeObserver !== "undefined" ? new ResizeObserver(measure) : null;
    ro?.observe(el);
    // A tab grows when its count arrives or its label turns bold; the track may not change size
    // with it, so each tab is watched too and the highlight follows.
    el.querySelectorAll("[data-tabs-item]").forEach((t) => ro?.observe(t));
    // Text widths settle once the fonts are in.
    void document.fonts?.ready.then(measure);
    return () => {
      el.removeEventListener("scroll", measure);
      ro?.disconnect();
    };
  }, [measure, tabCount]);

  // Keep the chosen tab in view when it changes.
  useEffect(() => {
    const el = ref.current;
    const on = el?.querySelector<HTMLElement>('[data-tabs-current="true"]');
    if (!el || !on) return;
    const from = el.scrollLeft;
    const to = from + el.clientWidth;
    if (on.offsetLeft < from || on.offsetLeft + on.offsetWidth > to)
      el.scrollTo?.({
        left: Math.max(0, on.offsetLeft - 34),
        behavior: reduced() ? "auto" : "smooth",
      });
  }, [choice]);

  // An edge arrow scrolls to the next tab cut off on that side, so the strip rests on a tab's edge.
  const step = (dir: -1 | 1) => {
    const el = ref.current;
    if (!el) return;
    const tabs = [...el.querySelectorAll<HTMLElement>("[data-tabs-item]")];
    const view = { from: el.scrollLeft, to: el.scrollLeft + el.clientWidth };
    const next =
      dir === 1
        ? tabs.find((t) => t.offsetLeft + t.offsetWidth > view.to - 1)
        : [...tabs].reverse().find((t) => t.offsetLeft < view.from + 1);
    if (!next) return;
    const left =
      dir === 1 ? next.offsetLeft + next.offsetWidth - el.clientWidth + 34 : next.offsetLeft - 34;
    el.scrollTo?.({ left: Math.max(0, left), behavior: reduced() ? "auto" : "smooth" });
  };

  return { ref, ind, animate: ready && !reduced(), edge, step };
}
