import { useEffect, useState } from "react";

/** The window's width in px, kept current on resize. */
export function useWidth(): number {
  const [w, setW] = useState(() => (typeof window === "undefined" ? 1280 : window.innerWidth));
  useEffect(() => {
    const on = () => setW(window.innerWidth);
    window.addEventListener("resize", on);
    return () => window.removeEventListener("resize", on);
  }, []);
  return w;
}

/** Below this the sidebar folds to its icon rail. */
export const NARROW = 980;
/** From this wide the entry list shows its details pane by itself. */
export const WIDE = 1320;
