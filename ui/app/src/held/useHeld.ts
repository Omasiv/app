import { useCallback, useEffect, useState } from "react";
import { errorText, type Bridge, type HeldChange } from "@omasiv/bridge";

type Listener = () => void;
const listeners = new Set<Listener>();

/** Tells every open useHeld that a change was just held (a direct or settings save). */
export function notifyHeld(): void {
  for (const l of listeners) l();
}

export interface UseHeld {
  held: HeldChange[];
  /** The changes the pill counts: not the quiet ones. */
  count: number;
  error: string;
  pushing: boolean;
  refresh(): Promise<void>;
  /** Sends every waiting change in one push; resolves false (with error set) if it failed. */
  push(): Promise<boolean>;
  discard(rev: string | "all"): Promise<void>;
  resolve(rev: string, keep: "mine" | "theirs"): Promise<void>;
}

/** A site's changes waiting to be pushed (ADR 0062). */
export function useHeld(bridge: Bridge, siteId: string): UseHeld {
  const [held, setHeld] = useState<HeldChange[]>([]);
  const [error, setError] = useState("");
  const [pushing, setPushing] = useState(false);

  const refresh = useCallback(async () => {
    if (!siteId) return setHeld([]);
    try {
      setHeld(await bridge.listHeld(siteId));
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, siteId]);

  useEffect(() => {
    void refresh();
    const l = () => void refresh();
    listeners.add(l);
    // The core says when this site's waiting changes move; no timer reads them again.
    const off = siteId ? bridge.onHeldChanged(siteId, l) : () => {};
    return () => {
      listeners.delete(l);
      off();
    };
  }, [bridge, siteId, refresh]);

  const act = useCallback(
    async (f: () => Promise<unknown>) => {
      setError("");
      try {
        await f();
        return true;
      } catch (e) {
        setError(errorText(e));
        return false;
      } finally {
        await refresh();
      }
    },
    [refresh],
  );

  return {
    held,
    count: held.filter((h) => !h.quiet).length,
    error,
    pushing,
    refresh,
    push: async () => {
      setPushing(true);
      try {
        return await act(() => bridge.pushHeld(siteId));
      } finally {
        setPushing(false);
      }
    },
    discard: async (rev) => void (await act(() => bridge.discardHeld(siteId, rev))),
    resolve: async (rev, keep) => void (await act(() => bridge.resolveHeld(siteId, rev, keep))),
  };
}
