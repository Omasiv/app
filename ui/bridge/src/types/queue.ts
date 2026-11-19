/** One thing that is not on the host yet. */
export interface QueueItem {
  /** "save:<draft>" or "publish:<draft>". */
  id: string;
  /** "save": saves ahead of the host. "publish": a publish waiting for a connection. */
  kind: "save" | "publish";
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
