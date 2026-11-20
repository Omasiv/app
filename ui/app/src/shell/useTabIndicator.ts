import { useLayoutEffect, useRef } from "react";

/**
 * A highlight that travels to the chosen tab: the tablist gets --ind-x and --ind-w
 * (the chosen tab's left edge and width), which its ::before follows. `choice` is
 * whatever changes when another tab is chosen.
 */
export function useTabIndicator<T extends HTMLElement>(choice: string) {
  const ref = useRef<T>(null);
  useLayoutEffect(() => {
    const list = ref.current;
    if (!list) return;
    const place = () => {
      const on = list.querySelector<HTMLElement>('[aria-selected="true"]');
      if (!on) return;
      list.style.setProperty("--ind-x", `${on.offsetLeft}px`);
      list.style.setProperty("--ind-w", `${on.offsetWidth}px`);
    };
    place();
    // Only after the first placement does the highlight animate, so it does not slide in from the edge.
    const frame = requestAnimationFrame(() => list.setAttribute("data-ind", "ready"));
    const resize = typeof ResizeObserver !== "undefined" ? new ResizeObserver(place) : null;
    resize?.observe(list);
    return () => {
      cancelAnimationFrame(frame);
      resize?.disconnect();
    };
  }, [choice]);
  return ref;
}
