import { isOnlineNow } from "./useOnline";
import { useCallback, useEffect, useRef, useState } from "react";
import type { Bridge } from "@omasiv/bridge";
import { CADENCES, type SyncCadenceId } from "./cadence";

/** Feeds change slowly and cost one request each: never check more often than this. */
export const FEED_MIN_GAP_MS = 5 * 60_000;

/**
 * Fetches the Reader's feeds in the background: once when the app opens (whatever the cadence), then, unless
 * the cadence is manual, on the cadence's timer (at least 10 minutes), which the core runs while the window is
 * shown. The page's own triggers stay here: the window regaining focus or the network returning, never within
 * 5 minutes of the last check, and never while the window is hidden or the device is offline. The core tells
 * the page when a check brought new posts or left a feed in error, and `generation` goes up then, so an open
 * Reader reloads. A failing feed never matters here: the core keeps its error for the sidebar.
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

  // The core checks on this cadence while the window is shown (manual: never on a timer).
  useEffect(() => {
    void bridge.setFeedCadence(plan.everyMs, plan.auto);
  }, [bridge, plan]);

  // The core's watcher brought new posts, or a feed failed: the open Reader reloads.
  useEffect(() => bridge.onFeedsChanged(() => setGeneration((g) => g + 1)), [bridge]);

  useEffect(() => {
    if (!plan.auto) return;
    const soft = () => void check(false);
    window.addEventListener("focus", soft);
    window.addEventListener("online", soft);
    return () => {
      window.removeEventListener("focus", soft);
      window.removeEventListener("online", soft);
    };
  }, [plan, check]);

  return { generation, refreshing };
}
