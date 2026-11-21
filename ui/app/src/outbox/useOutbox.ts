import { useCallback, useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type OutboxState } from "@pressroom/bridge";

const POLL_MS = 1500;

export interface UseOutbox {
  state: OutboxState | null;
  error: string;
  /** Run one of the queue's actions and show the queue it returns. */
  act(f: (b: Bridge, siteId: string) => Promise<OutboxState>): Promise<void>;
  refresh(): Promise<void>;
}

/** A site's Outbox, kept fresh while it runs. */
export function useOutbox(bridge: Bridge, siteId: string, onChange?: () => void): UseOutbox {
  const [state, setState] = useState<OutboxState | null>(null);
  const [error, setError] = useState("");
  const was = useRef(0);
  const change = useRef(onChange);
  change.current = onChange;

  const take = useCallback((s: OutboxState) => {
    setState(s);
    // A job finished since the last look: lists that show statuses read them again.
    if (s.done !== was.current) {
      was.current = s.done;
      change.current?.();
    }
  }, []);

  const refresh = useCallback(async () => {
    try {
      take(await bridge.getOutbox(siteId));
      setError("");
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, siteId, take]);

  useEffect(() => {
    was.current = 0;
    setState(null);
    void refresh();
  }, [refresh]);

  const running = state?.running ?? false;
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => void refresh(), POLL_MS);
    return () => clearInterval(t);
  }, [running, refresh]);

  const act = useCallback<UseOutbox["act"]>(
    async (f) => {
      try {
        take(await f(bridge, siteId));
        setError("");
      } catch (e) {
        setError(errorText(e));
      }
    },
    [bridge, siteId, take],
  );
  return { state, error, act, refresh };
}
