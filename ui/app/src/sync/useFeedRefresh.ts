import { isOnlineNow } from "./useOnline";
import { useCallback, useEffect, useRef, useState } from "react";
import type { Bridge } from "@pressroom/bridge";
import { CADENCES, type SyncCadenceId } from "./cadence";

/** Feeds change slowly and cost one request each: never check more often than this. */
export const FEED_MIN_GAP_MS = 5 * 60_000;
/** The timer's floor, whatever the cadence says. */
export const FEED_MIN_EVERY_MS = 10 * 60_000;

/**
 * Fetches the Reader's feeds in the background: once when the app opens (whatever the cadence),
 * then, unless the cadence is manual, on a timer (the cadence's interval, at least 10 minutes) and
 * when the window regains focus or the network returns, never within 5 minutes of the last check.
 * Nothing runs while the window is hidden or the device is offline. A failing feed never matters
 * here: the core keeps its error for the sidebar. `generation` goes up when a check brought
 * new posts or left a feed in error, so an open Reader reloads.
 */
export function useFeedRefresh({
  bridge,
  cadence = "balanced",
}: {
  bridge: Bridge;
  cadence?: SyncCadenceId;
}): { generation: number; refreshing: boolean } {
  const [generation, setGeneration] = useState(0);
  const [refreshing, setRefreshing] = useState(false);
  const running = useRef(false);
  const last = useRef(-Infinity);
  const plan = CADENCES[cadence];

  const check = useCallback(
    async (force: boolean) => {
      if (running.current) return;
      if (typeof document !== "undefined" && document.hidden) return;
      if (typeof navigator !== "undefined" && !isOnlineNow()) return;
      if (!force && Date.now() - last.current < FEED_MIN_GAP_MS) return;
      running.current = true;
      last.current = Date.now();
      setRefreshing(true);
      try {
        const res = await bridge.refreshFeeds();
        if (res.some((r) => r.added > 0 || r.error)) setGeneration((g) => g + 1);
      } catch {
        // Offline or the repository is unreachable: the next trigger tries again.
      } finally {
        running.current = false;
        setRefreshing(false);
      }
    },
    [bridge],
  );

  useEffect(() => {
    void check(true);
  }, [check]);

  useEffect(() => {
    if (!plan.auto) return;
    const soft = () => void check(false);
    const timer = setInterval(soft, Math.max(plan.everyMs, FEED_MIN_EVERY_MS));
    window.addEventListener("focus", soft);
    window.addEventListener("online", soft);
    return () => {
      clearInterval(timer);
      window.removeEventListener("focus", soft);
      window.removeEventListener("online", soft);
    };
  }, [plan, check]);

  return { generation, refreshing };
}
