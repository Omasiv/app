import { useSyncExternalStore } from "react";

// Debug builds can pretend the network is gone (Developer tools).
let simulated = false;
const listeners = new Set<() => void>();
export function setSimulatedOffline(on: boolean) {
  simulated = on;
  listeners.forEach((l) => l());
}

/** Whether the computer says it is online (and a debug build is not pretending otherwise). */
export const isOnlineNow = () => !simulated && navigator.onLine;

function subscribe(cb: () => void) {
  listeners.add(cb);
  window.addEventListener("online", cb);
  window.addEventListener("offline", cb);
  return () => {
    listeners.delete(cb);
    window.removeEventListener("online", cb);
    window.removeEventListener("offline", cb);
  };
}

/** Whether the computer says it is online; follows the window's online and offline events. */
export function useOnline(): boolean {
  return useSyncExternalStore(subscribe, isOnlineNow, () => true);
}
