import type { EntryRef } from "./content";

/** One post to one destination for one entry, in the Outbox (ADR 0061). */
export type OutboxJobState =
  "waiting" | "sending" | "posted" | "failed" | "signedout" | "ratelimited" | "stopped" | "leftout";

export interface OutboxJob {
  id: string;
  collection: string;
  path: string;
  dest: string;
  title: string;
  state: OutboxJobState;
  reason?: string;
  url?: string;
  /** RFC 3339: when the job last changed. */
  at: string;
  /** RFC 3339: a rate-limited job waits until then. */
  until?: string;
}

/** Asks for one post. */
export interface OutboxItem {
  ref: EntryRef;
  dest: string;
  title: string;
}

/** The queue. */
export interface OutboxState {
  jobs: OutboxJob[];
  running: boolean;
  stopped: boolean;
  offline: boolean;
  /** Jobs that have finished one way or another, and all of them. */
  done: number;
  total: number;
  /** The wait between two posts to one destination, seconds. */
  paceSeconds: number;
}

/** One post a bulk send would make. */
export interface BulkPost {
  ref: EntryRef;
  title: string;
  dest: string;
  name: string;
  text: string;
  count: number;
  limit: number;
  warnings?: string[];
  /** It failed before; sending again posts it. */
  retry?: boolean;
}

/** What a bulk send would do, and what it leaves out. */
export interface BulkPlan {
  send: BulkPost[];
  posted: number;
  skipped: number;
  drafts: number;
  signedOut: number;
  needEdit: number;
  /** How long the send takes at the Outbox's pace. */
  seconds: number;
}
