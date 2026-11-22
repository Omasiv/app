/** One thing that is not on the host yet. */
export interface QueueItem {
  /** "save:<draft>", "publish:<draft>", or "held". */
  id: string;
  /** "save": saves ahead of the host. "publish": a publish waiting for a connection. "held": changes to the published site waiting for Push changes (ADR 0062). */
  kind: "save" | "publish" | "held";
  /** The draft's name, "<collection>/<slug>". */
  draft: string;
  entry: import("./content").EntryRef;
  title: string;
  /** "waiting"; "blocked" needs the user (see reason); "failed" shows its reason. */
  state: "waiting" | "blocked" | "failed";
  reason?: string;
  /** ISO 8601. */
  since: string;
}

/** What waits for the host, and how the last sync went. */
export interface QueueStatus {
  /** Newest first. */
  items: QueueItem[];
  /** The last sync failed for want of a connection. */
  offline: boolean;
  /** The last sync was refused: sign in again. */
  needsSignIn: boolean;
  /** The last failed sync, for the user. */
  error?: string;
}

/** A change to the published site that waits on this device for Push changes or a Publish (ADR 0062). */
export interface HeldChange {
  rev: string;
  message: string;
  paths: string[];
  /** What each path is, for people: an entry's title, "Collections", "SEO settings". */
  labels: string[];
  /** ISO 8601. */
  at: string;
  /** A link written back after a cross-post: goes with the next push, not counted on the pill. */
  quiet: boolean;
  /** Paths that also changed on the host; settle with resolveHeld first. */
  blocked?: string[];
}

/** What pushHeld sent. */
export interface PushHeldResult {
  /** The host's new publish-branch tip; "" when nothing was waiting. */
  rev: string;
  pushed: number;
}
