import { useEffect } from "react";
import type { Bridge } from "@omasiv/bridge";

/**
 * Tells the core whether this window is shown. The core's background checks (deploy status, feeds) run only
 * while it is, so a hidden window does no network work. Sent once on mount and again on each change.
 */
export function useWindowVisible(bridge: Bridge): void {
  useEffect(() => {
    const tell = () => void bridge.setWindowVisible(!document.hidden);
    tell();
    document.addEventListener("visibilitychange", tell);
    return () => document.removeEventListener("visibilitychange", tell);
  }, [bridge]);
}
