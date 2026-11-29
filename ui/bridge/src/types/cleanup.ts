/** One plan waiting in the cleanup inbox. */
export interface CleanupPlanSummary {
  id: string;
  /** RFC 3339. */
  createdAt: string;
  entries: number;
}

/** Why an entry is in a plan. Times are RFC 3339; the zero time ("0001-01-01...") = none. */
export interface CleanupEvidence {
  kind: "failing" | "moved" | "duplicate" | "stale";
  failingSince: string;
  failures: number;
  status: number;
  error: string;
  movedTo: string;
  newestPost: string;
  duplicateOf: string[];
}

export interface CleanupEntry {
  sourceId: string;
  title: string;
  url: string;
  action: "remove" | "replace_address";
  reason: string;
  newAddress: string;
  /** The source that stays when a duplicate is removed; "" otherwise. */
  keep: string;
  evidence: CleanupEvidence[];
  /** Backed only by a stale finding: leave it unchecked. */
  review: boolean;
  /** Non-empty when the entry no longer holds; it is shown but cannot be applied. */
  problem: string;
}

export interface CleanupPlanView {
  id: string;
  createdAt: string;
  entries: CleanupEntry[];
}

export interface CleanupSkip {
  sourceId: string;
  title: string;
  reason: string;
}

export interface CleanupResult {
  removed: number;
  replaced: number;
  skipped: CleanupSkip[];
}
