import { useCallback, useEffect, useRef, useState } from "react";
import { Button, IconButton, Notice } from "@pressroom/components";
import { errorText, type Bridge, type ExternalCheckStatus } from "@pressroom/bridge";
import { OfflineNote, useOnline } from "../sync";

const IDLE: ExternalCheckStatus = { running: false, done: 0, total: 0, cancelled: false };
const POLL_MS = 500;

export interface ExternalCheckProps {
  bridge: Bridge;
  siteId: string;
  /** The pass ended (finished or cancelled): load the links again. */
  onFinished(): void;
}

/** Starts the external link pass, shows its progress and can cancel it. */
export function ExternalCheck({ bridge, siteId, onFinished }: ExternalCheckProps) {
  const [status, setStatus] = useState<ExternalCheckStatus>(IDLE);
  const [error, setError] = useState("");
  const online = useOnline();
  const finished = useRef(onFinished);
  finished.current = onFinished;
  const live = useRef(true);
  const running = useRef(false);

  const refresh = useCallback(
    async (opened = false) => {
      try {
        const s = await bridge.externalCheckStatus(siteId);
        if (!live.current) return;
        const was = running.current;
        running.current = s.running;
        setStatus(s);
        // A pass that ended while this was not on screen: the report is out of date.
        if ((was || opened) && !s.running && (was || s.total > 0)) finished.current();
      } catch (e) {
        if (live.current) setError(errorText(e));
      }
    },
    [bridge, siteId],
  );

  useEffect(() => {
    live.current = true;
    void refresh(true); // a pass may be running, or have ended, while this was not on screen
    return () => {
      live.current = false;
    };
  }, [refresh]);

  useEffect(() => {
    if (!status.running) return;
    const t = setInterval(() => void refresh(), POLL_MS);
    return () => clearInterval(t);
  }, [status.running, refresh]);

  const start = async () => {
    setError("");
    try {
      await bridge.startExternalCheck(siteId);
      running.current = true;
      await refresh();
    } catch (e) {
      setError(errorText(e));
    }
  };
  const cancel = async () => {
    try {
      await bridge.cancelExternalCheck(siteId);
    } catch (e) {
      setError(errorText(e));
    }
    await refresh();
  };

  return (
    <div className="pr-row">
      <IconButton
        label="Check external links"
        title={online ? "Check external links" : "Checking external links needs a connection"}
        disabled={status.running || !online}
        onPress={() => void start()}
      >
        <svg
          viewBox="0 0 24 24"
          aria-hidden="true"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
        >
          <path d="M20 12a8 8 0 0 1-14 5.3M4 12a8 8 0 0 1 14-5.3M18 3v4h-4M6 21v-4h4" />
        </svg>
      </IconButton>
      {status.running && (
        <>
          <span role="status">{`${status.done} of ${status.total}`}</span>
          <Button onPress={() => void cancel()}>Cancel</Button>
        </>
      )}
      <OfflineNote online={online} needs="Checking external links" />
      {error && (
        <Notice kind="error" title="Could not check external links">
          {error}
        </Notice>
      )}
    </div>
  );
}
