import { useCallback, useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type SyncResult } from "@pressroom/bridge";
import { CADENCES, MIN_GAP_MS, type SyncCadenceId } from "./cadence";

export interface BackgroundSyncOptions {
  bridge: Bridge;
  /** "" = no site: nothing syncs. */
  siteId: string;
  /** A save or publish is in flight: background syncs wait for the next trigger. */
  paused: boolean;
  /** How often to sync on its own (default "balanced"; see cadence.ts). */
  cadence?: SyncCadenceId;
  onSynced?(r: SyncResult): void;
}

export interface BackgroundSync {
  /** ISO time of the last successful sync, from the core. */
  lastSync?: string;
  syncing: boolean;
  /** The last sync's error; cleared by the next success. */
  error?: string;
  /** Syncs now (the Sync button). Joins a sync already running. Resolves with its error, if any. */
  syncNow(): Promise<string | undefined>;
  /** Goes up by one after every successful sync: a refresh key for lists and open entries. */
  generation: number;
  /**
   * Call after a save: the saves are sent once the cadence's quiet period passes
   * with no further save, or at once when the window loses focus or closes.
   */
  notifySaved(): void;
}

/** How soon to look again when a save or publish is in flight at the moment saves are due. */
const RETRY_WHILE_PAUSED_MS = 2_000;

/**
 * Syncs the site on mount, then by the cadence (ADR 0032): saves go out after a
 * quiet period, or at once when the window loses focus, is hidden or closes;
 * the site is checked on a timer and when the window regains focus or the
 * network returns, never more often than MIN_GAP_MS. A manual cadence does
 * none of that. Background syncs wait while paused (a save or publish is in
 * flight) and while the page is hidden; there are never two at once.
 */
export function useBackgroundSync({
  bridge,
  siteId,
  paused,
  cadence = "balanced",
  onSynced,
}: BackgroundSyncOptions): BackgroundSync {
  const [lastSync, setLastSync] = useState<string>();
  const [syncing, setSyncing] = useState(false);
  const [error, setError] = useState<string>();
  const [generation, setGeneration] = useState(0);
  const running = useRef<{ siteId: string; p: Promise<string | undefined>; token: object } | null>(
    null,
  );
  const pausedRef = useRef(paused);
  pausedRef.current = paused;
  const onSyncedRef = useRef(onSynced);
  onSyncedRef.current = onSynced;
  const site = useRef(siteId);
  site.current = siteId;
  const pending = useRef(false); // saves not yet sent
  const lastRun = useRef(-Infinity);
  const quietTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const plan = CADENCES[cadence];
  const planRef = useRef(plan);
  planRef.current = plan;

  const syncNow = useCallback((): Promise<string | undefined> => {
    if (!siteId) return Promise.resolve(undefined);
    const prev = running.current;
    if (prev?.siteId === siteId) return prev.p;
    setSyncing(true);
    lastRun.current = Date.now();
    pending.current = false; // what is saved now goes out with this sync; a failure puts it back
    const token = {};
    const p = (async (): Promise<string | undefined> => {
      // Another site's sync still running: start after it, never alongside.
      if (prev) await prev.p.catch(() => undefined);
      try {
        const r = await bridge.sync(siteId);
        if (site.current !== siteId) return undefined;
        setLastSync(r.site.lastSync);
        setError(undefined);
        setGeneration((g) => g + 1);
        onSyncedRef.current?.(r);
        return undefined;
      } catch (e) {
        const msg = errorText(e);
        pending.current = true;
        if (site.current === siteId) setError(msg);
        return msg;
      } finally {
        if (running.current?.token === token) {
          running.current = null;
          setSyncing(false);
        }
      }
    })();
    running.current = { siteId, p, token };
    return p;
  }, [bridge, siteId]);

  const savesDue = useCallback(() => {
    quietTimer.current = undefined;
    if (!pending.current) return;
    if (pausedRef.current) {
      quietTimer.current = setTimeout(savesDue, RETRY_WHILE_PAUSED_MS);
      return;
    }
    void syncNow();
  }, [syncNow]);

  const notifySaved = useCallback(() => {
    pending.current = true;
    if (!planRef.current.auto) return;
    clearTimeout(quietTimer.current);
    quietTimer.current = setTimeout(savesDue, planRef.current.quietMs);
  }, [savesDue]);

  const isHidden = () => typeof document !== "undefined" && document.hidden;
  // A check for changes: not while paused or hidden, and not too soon after the last sync.
  const background = useCallback(() => {
    if (pausedRef.current || isHidden() || Date.now() - lastRun.current < MIN_GAP_MS) return;
    void syncNow();
  }, [syncNow]);
  // Leaving the window: send what is saved now rather than wait for the quiet period.
  const flush = useCallback(() => {
    if (!pending.current || pausedRef.current) return;
    clearTimeout(quietTimer.current);
    quietTimer.current = undefined;
    void syncNow();
  }, [syncNow]);

  // The first sync of a site, whatever the cadence.
  useEffect(() => {
    if (!siteId) return;
    setLastSync(undefined);
    setError(undefined);
    lastRun.current = -Infinity;
    pending.current = false;
    background();
  }, [siteId, background]);

  // The cadence: changing it restarts the timers but does not sync again.
  useEffect(() => {
    if (!siteId || !plan.auto) return;
    if (pending.current) quietTimer.current = setTimeout(savesDue, plan.quietMs); // saves waiting under the old cadence
    const timer = setInterval(background, plan.everyMs);
    const onVisibility = () => {
      if (isHidden()) flush();
    };
    window.addEventListener("focus", background);
    window.addEventListener("online", background);
    window.addEventListener("blur", flush);
    window.addEventListener("pagehide", flush);
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      clearInterval(timer);
      clearTimeout(quietTimer.current);
      window.removeEventListener("focus", background);
      window.removeEventListener("online", background);
      window.removeEventListener("blur", flush);
      window.removeEventListener("pagehide", flush);
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, [siteId, plan, background, flush, savesDue]);

  return { lastSync, syncing, error, syncNow, generation, notifySaved };
}
