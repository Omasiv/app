import { useSyncExternalStore } from "react";
import { breakpoints } from "@pressroom/theme";

/** Whether the window is at or below a theme breakpoint; false where there is no window. */
export function useBelow(bp: keyof typeof breakpoints): boolean {
  const query = `(max-width: ${breakpoints[bp]}px)`;
  return useSyncExternalStore(
    (on) => {
      const mq = typeof window !== "undefined" ? window.matchMedia?.(query) : undefined;
      mq?.addEventListener?.("change", on);
      return () => mq?.removeEventListener?.("change", on);
    },
    () => typeof window !== "undefined" && !!window.matchMedia?.(query).matches,
    () => false,
  );
}
