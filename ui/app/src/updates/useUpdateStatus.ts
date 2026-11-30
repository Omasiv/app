import { useEffect, useState } from "react";
import type { UpdateStatus, UpdatesBridge } from "@omasiv/bridge";

/**
 * The app's update status, kept current: read once, then updated on every change. It is null
 * until the first read, and stays null where the shell has no updater.
 */
export function useUpdateStatus(updates: UpdatesBridge | undefined): UpdateStatus | null {
  const [status, setStatus] = useState<UpdateStatus | null>(null);
  useEffect(() => {
    if (!updates) return;
    let live = true;
    const stop = updates.onChange((s) => {
      if (live) setStatus(s);
    });
    void updates.status().then((s) => {
      if (live) setStatus(s);
    });
    return () => {
      live = false;
      stop();
    };
  }, [updates]);
  return status;
}
