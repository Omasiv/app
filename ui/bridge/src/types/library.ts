/** The account-wide library: the repository that holds saved items on this device. */
export interface LibraryStatus {
  set: boolean;
  /** "" = device-only: no repository yet, saves stay on this device. */
  repoUrl: string;
  branch: string;
  accountId: string;
  lastSync: string;
}

/** The Reader's repository (subscriptions): the same shape; repoUrl "" = device-only. */
export type ReaderRepoStatus = LibraryStatus;

/** A passage kept from a saved item. */
export interface Highlight {
  text: string;
  added: string;
  /** What you thought of it. */
  note?: string;
}

export type CopyState = "fetched" | "pasted" | "none";

export interface SavedItemSummary {
  id: string;
  url: string;
  title: string;
  site: string;
  /** Hacker News discussion; "" = none. */
  discussion: string;
  note: string;
  saved: string;
  copy: CopyState;
  highlights: number;
}

export interface SavedItem extends SavedItemSummary {
  /** Why there is no copy; "" when there is one. */
  copyError: string;
  copyText: string;
  highlightList: Highlight[];
}

export interface SaveItemInput {
  url: string;
  note?: string;
  highlights?: string[];
  /** Highlights with notes. */
  quotes?: { text: string; note?: string }[];
}

/** Fields left out stay as they are. copyText "" removes the copy. */
export interface SavedItemEdit {
  note?: string;
  highlights?: Highlight[];
  copyText?: string;
}

/** Pending local Library changes and whole-file conflicts after the last fetch. */
export interface LibrarySyncState {
  pending: number;
  conflicts: LibraryFileConflict[];
  revision: string;
}

/** Both complete versions of one conflicting Library path. */
export interface LibraryFileConflict {
  path: string;
  local: string;
  remote: string;
  localDeleted: boolean;
  remoteDeleted: boolean;
}

/** Explicit whole-file resolution for a conflict. */
export interface LibraryFileChoice {
  path: string;
  choice: "local" | "remote";
}
