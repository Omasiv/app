import { useCallback, useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type SyncResult } from "@pressroom/bridge";

export interface BackgroundSyncOptions {
  bridge: Bridge;
  /** "" = no site: nothing syncs. */
  siteId: string;
  /** A save or publish is in flight: background syncs wait for the next trigger. */
  paused: boolean;
  everyMs?: number;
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
}

/**
 * Syncs the site on mount, every everyMs, and when the window regains focus or
 * the network comes back. Background syncs are skipped while paused or while the
 * page is hidden; never two at once.
 */
export function useBackgroundSync({ bridge, siteId, paused, everyMs = 300_000, onSynced }: BackgroundSyncOptions): BackgroundSync {
  const [lastSync, setLastSync] = useState<string>();
  const [syncing, setSyncing] = useState(false);
  const [error, setError] = useState<string>();
  const [generation, setGeneration] = useState(0);
  const running = useRef<{ siteId: string; p: Promise<string | undefined>; token: object } | null>(null);
  const pausedRef = useRef(paused);
  pausedRef.current = paused;
  const onSyncedRef = useRef(onSynced);
  onSyncedRef.current = onSynced;
  const site = useRef(siteId);
  site.current = siteId;

  const syncNow = useCallback((): Promise<string | undefined> => {
    if (!siteId) return Promise.resolve(undefined);
    const prev = running.current;
    if (prev?.siteId === siteId) return prev.p;
    setSyncing(true);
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

  useEffect(() => {
    if (!siteId) return;
    setLastSync(undefined);
    setError(undefined);
    const background = () => {
      if (pausedRef.current || (typeof document !== "undefined" && document.hidden)) return;
      void syncNow();
    };
    background();
    const timer = setInterval(background, everyMs);
    window.addEventListener("focus", background);
    window.addEventListener("online", background);
    return () => {
      clearInterval(timer);
      window.removeEventListener("focus", background);
      window.removeEventListener("online", background);
    };
  }, [siteId, everyMs, syncNow]);

  return { lastSync, syncing, error, syncNow, generation };
}
