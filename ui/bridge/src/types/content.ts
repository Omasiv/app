import type { AtprotoOutcome } from "./atproto";
import type { CrossOutcome } from "./crosspost";
import type { Format } from "./schema";

/** Names an entry by its file, e.g. "content/posts/hello.md". */
export interface EntryRef {
  collection: string;
  path: string;
}

export interface EntrySummary {
  ref: EntryRef;
  slug: string;
  title: string;
  /** As written in the file; "" if none. */
  date: string;
  /** A draft changes this entry. */
  hasDraft: boolean;
  /** A new entry that so far exists only in a draft. */
  draftOnly: boolean;
  /** A draft deletes or moves the entry. */
  pending?: "delete" | "move";
  /** The schema's scalar and list values (not markdown or objects); strings cut at 200 characters, lists at 20 items. */
  fields: Record<string, unknown>;
  /** Words in the body. */
  words: number;
  /** RFC 3339 time of the draft's last save; absent for an entry with no draft. */
  editedAt?: string;
}

export interface EntryList {
  /** Newest first. */
  entries: EntrySummary[];
  truncated: boolean;
  /** The publish-branch revision listed. */
  rev: string;
}

/** An entry opened for editing. */
export interface Entry {
  ref: EntryRef;
  slug: string;
  fields: Record<string, unknown>;
  /** Field names in file order. */
  keys: string[];
  body: string;
  format: Format;
  /** "history": an old version from getEntryAt, read-only. */
  source: "main" | "draft" | "history";
  /** The revision read; pass it back in EntryEdit.base. */
  base: string;
  /** JSON frontmatter and MDX can be read but not saved. */
  readOnly: boolean;
  /** Why it is read-only, e.g. "MDX file"; set with readOnly. */
  readOnlyReason?: string;
  warnings?: string[];
  /** The entry's draft deletes or moves it: shown as on the publish branch, read-only. */
  pending?: "delete" | "move";
  /** Where a pending move takes it. */
  movedTo?: EntryRef;
}

/** Where an entry moves to; collection "" or absent = the same one. */
export interface MoveEntry {
  collection?: string;
  slug: string;
}

/** One change to an entry on the publish branch. */
export interface EntryCommit {
  rev: string;
  message: string;
  author: string;
  login?: string;
  avatarUrl?: string;
  url?: string;
  /** ISO 8601. */
  when: string;
}

export interface EntryHistory {
  /** Newest first. */
  commits: EntryCommit[];
  /** Older changes were left out. */
  more: boolean;
}

export type CheckState = "pending" | "success" | "failure" | "neutral";

export interface DeployCheck {
  name: string;
  state: CheckState;
  url?: string;
  detail?: string;
  /** A deployment whose build log `deployLog` can read. */
  logsId?: string;
}

/** What ran on a publish-branch commit: deploys, builds, checks. */
export interface DeployStatus {
  rev: string;
  /** none: nothing reported (yet). */
  state: "none" | "pending" | "success" | "failure";
  checks: DeployCheck[];
  /** The commit on the host. */
  url?: string;
  /** What the app may not read ("commit statuses", "checks"): give the GitHub App that read permission. */
  denied?: string[];
}

/** One file a draft changes. */
export interface FileChange {
  path: string;
  kind: "added" | "changed" | "deleted";
  /** Bytes after the change (the real size for a file in Git LFS); 0 when deleted. */
  size: number;
  lfs: boolean;
}

/** What publishing a draft would do. */
export interface DraftChanges {
  /** The publish branch changed a file the draft touches since it began: publishing is a path conflict. */
  behind: boolean;
  /** Sorted by path. */
  files: FileChange[];
  /** The commit message publish uses when it is given none: what MessageField starts with. */
  message: string;
}

/** One thing on the site that needs attention (Health). */
export interface HealthIssue {
  check: "draft" | "seo" | "largeImage" | "missingImage" | "relation" | "validation";
  ref?: EntryRef;
  /** A media file's path. */
  file?: string;
  title: string;
  detail: string;
  /** "draft" issues: the draft, for discarding. */
  draft?: DraftRef;
  /** A large image's size in bytes; absent when only "over 1 MB" is known. */
  size?: number;
  overLimit?: boolean;
  /** Up to 3 entries that use a large image. */
  usedBy?: EntryRef[];
  /** How many entries use a large image (usedBy holds the first 3). */
  usedByCount?: number;
}

export interface HealthReport {
  issues: HealthIssue[];
  entries: number;
  /** RFC 3339. */
  checkedAt: string;
  rev: string;
  /** A check or collection hit its limit. */
  truncated: boolean;
  /** Entries that could not be read, so their images were not checked. */
  skipped: number;
}

/** A save from the editor. Keys left out of fields are kept as they are. */
export interface EntryEdit {
  /** path is "" when new. */
  ref: EntryRef;
  /** Entry.base as opened; "" when new. */
  base: string;
  new?: boolean;
  /** New entries only: the slug for the file name. */
  slug?: string;
  fields: Record<string, unknown>;
  delete?: string[];
  /** Left out: the body is unchanged. */
  body?: string;
}

export interface DraftRef {
  /** "<collection>/<slug>". */
  name: string;
  /** The draft's tip. */
  rev: string;
  entry: EntryRef;
}

export interface SaveResult {
  draft: DraftRef;
  /** false: nothing differed and no commit was made. */
  changed: boolean;
}

export interface DraftSummary {
  draft: DraftRef;
  title: string;
  /** "" when the draft changes no entry of any collection. */
  collection: string;
  /** ISO 8601 time of the draft's last save. */
  updatedAt: string;
  /** The entry is not on the publish branch yet. */
  new: boolean;
  /** What publishing does. For a move, draft.entry is the new path. */
  action: "edit" | "create" | "delete" | "move";
  /** The single file the draft changes (getFile); absent for entries. */
  file?: string;
  /** The draft has saves on this device that are not on the host yet. */
  pending?: boolean;
  /** Why those saves cannot be sent (changed, published or discarded on another device); absent if they can. */
  blocked?: string;
}

export interface PublishResult {
  /** The publish branch after publishing. */
  mainRev: string;
  entry: EntryRef;
  /** The entry's document record; absent when the entry does not publish to atproto. */
  atproto?: AtprotoOutcome;
  /** What each automatic cross-post did (ADR 0056); absent when nothing was posted. */
  crosspost?: CrossOutcome[];
  /** No connection: nothing was published yet. The request is kept and the next sync carries it out; mainRev is empty. */
  queued?: boolean;
  /** How many waiting changes (ADR 0062) went out in the same push. */
  pushedHeld?: number;
}
export interface PublishOptions {
  /** true opts the entry in (explicit collections), false opts it out; absent keeps the entry's own setting. */
  atproto?: boolean;
  /** The commit message; empty or absent uses DraftChanges.message. */
  message?: string;
  /** Text to post for this publish, by destination id, in place of the collection's. */
  crosspostText?: Record<string, string>;
  /** The Ask me destinations to post to with this publish; Always ones post without being listed. */
  crosspostAsk?: string[];
}
export interface DirectResult {
  /** The publish branch after the save: the entry's new base. */
  mainRev: string;
  /** false: nothing differed and no commit was made. */
  changed: boolean;
  /** The entry's document record was rewritten. */
  atproto?: AtprotoOutcome;
}

/** One thing to fix in an entry before publishing a draft. */
export interface DraftIssue {
  check: "link" | "description" | "relation" | "validation";
  ref: EntryRef;
  /** The entry's title. */
  title: string;
  detail: string;
  /** link: the body line. */
  line?: number;
  /** link: as written. */
  url?: string;
}

/** What checkDraft found in the entries a draft changes. */
export interface DraftCheck {
  issues: DraftIssue[];
  /** Entries the draft changes, which were checked. */
  entries: number;
}
