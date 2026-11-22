import type { PreferenceStore } from "@pressroom/theme";

export type SyncCadenceId = "frequent" | "balanced" | "relaxed" | "manual";

export interface SyncCadence {
  id: SyncCadenceId;
  label: string;
  description: string;
  /** Saves are sent this long after the last one. */
  quietMs: number;
  /** The site is checked for changes (and saves are sent) this often. */
  everyMs: number;
  /** false: nothing syncs on its own after the first sync when the app opens. */
  auto: boolean;
}

/** No automatic sync (focus, coming online, the timer) runs more often than this. */
export const MIN_GAP_MS = 15_000;

export const CADENCES: Record<SyncCadenceId, SyncCadence> = {
  frequent: {
    id: "frequent",
    label: "Frequent",
    quietMs: 10_000,
    everyMs: 120_000,
    auto: true,
    description:
      "Sends your drafts 10 seconds after you stop, and checks for changes every 2 minutes. Best when several people or devices edit the same site.",
  },
  balanced: {
    id: "balanced",
    label: "Balanced",
    quietMs: 30_000,
    everyMs: 300_000,
    auto: true,
    description:
      "Sends your drafts 30 seconds after you stop, and checks every 5 minutes. A good default.",
  },
  relaxed: {
    id: "relaxed",
    label: "Relaxed",
    quietMs: 120_000,
    everyMs: 900_000,
    auto: true,
    description:
      "Sends your drafts 2 minutes after you stop, and checks every 15 minutes. Fewer requests to your host; good on slow or metered connections.",
  },
  manual: {
    id: "manual",
    label: "Manual only",
    quietMs: 0,
    everyMs: 0,
    auto: false,
    description:
      "Nothing syncs on its own after the app opens. Press Sync to send drafts and bring in changes. Your drafts stay safe on this device until you do.",
  },
};

/** The preference key for the cadence. */
export const SYNC_CADENCE_KEY = "sync-cadence";

export function parseCadence(v: string | null | undefined): SyncCadenceId {
  return v === "frequent" || v === "balanced" || v === "relaxed" || v === "manual" ? v : "balanced";
}

/** Reads the saved cadence; a store that throws counts as nothing saved. */
export function readCadence(store: PreferenceStore | undefined): SyncCadenceId {
  try {
    return parseCadence(store?.get(SYNC_CADENCE_KEY));
  } catch {
    return "balanced";
  }
}

export function writeCadence(store: PreferenceStore | undefined, id: SyncCadenceId): void {
  try {
    store?.set(SYNC_CADENCE_KEY, id);
  } catch {
    // The choice then lasts until the app closes.
  }
}
