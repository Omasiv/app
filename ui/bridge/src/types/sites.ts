export interface SiteSummary {
  id: string;
  name: string;
  /** The live site's favicon as a data: URL; absent = none fetched. */
  icon?: string;
  /** Host name of the git server, e.g. "github.com"; "" for local paths. */
  host: string;
  repoUrl: string;
  branch: string;
  /** ISO 8601 time of the last successful sync. */
  lastSync: string;
  /** Changes to the published site waiting for Push changes (ADR 0062), not counting links written back after cross-posts. */
  held?: number;
  /** The account whose token is used; left out for a site with no sign-in. */
  accountId?: string;
  /** S3 media target name → storage identity ID, on this device. */
  storageBindings?: Record<string, string>;
  /** The site's folder in its repository; absent = the whole repository. */
  root?: string;
  /** The DID the site publishes to atproto as; absent when atproto is off. */
  atprotoDid?: string;
  /** The fediverse account the site posts as, from its settings as last read. */
  fediverseAcct?: string;
  /** The Micropub endpoint the site posts to; absent = off. */
  micropubEndpoint?: string;
  /** The site posts to dev.to. */
  devtoOn?: boolean;
  /** The dev.to username it posts as; absent = the device's only account. */
  devtoAccount?: string;
  /** The account the site cross-posts to Bluesky as; absent = off. */
  blueskyDid?: string;
  /** How unsynced saves are kept, on this device: "each" (default) sends every save as a commit; "squash" one commit per sync. */
  saveHistory?: SaveHistory;
  /** The deployed site's address, set on this device for the deploy check; absent = the address in the site's config. */
  liveUrl?: string;
  /** "local": a folder the user already has (no host, no clone); absent = a site the app cloned. */
  kind?: "local";
  /** Local sites: the folder the user picked, and the repository it is in. */
  folder?: string;
  repoDir?: string;
  /** Local sites: the app's commits are signed with the user's git signing key. */
  signCommits?: boolean;
  /** Local sites: why the folder can't be used now (moved or deleted); absent = fine. */
  unavailable?: string;
}
/** What probing a folder found (local sites). */
export interface LocalFolder {
  repoDir: string;
  /** The picked folder inside the repository; "" = its top. */
  root: string;
  /** Checked out now; "" when detached. */
  branch: string;
  branches: string[];
  detached: boolean;
  bare: boolean;
  shallow: boolean;
  /** A rebase, merge or cherry-pick is in progress. */
  inProgress: boolean;
  /** Repository settings the app can't work with. */
  unsupported: string[];
  /** commit.gpgsign is on. */
  signing: boolean;
  name: string;
  email: string;
}
export type SaveHistory = "each" | "squash";
export interface LiveCheck {
  ok: boolean;
  url: string;
  detail: string;
}
export interface SyncResult {
  site: SiteSummary;
  /** Publish-branch revision after the fetch. */
  mainRev: string;
  /** Drafts whose queued publish this sync carried out. */
  published: string[];
  /** Drafts whose saves this sync sent to the host. */
  pushed: string[];
  /** Drafts with saves on this device that were not sent (changed on another device, or published or discarded there). The work here is kept. */
  blocked: SyncBlock[];
}
export interface SyncBlock {
  /** "<collection>/<slug>". */
  draft: string;
  /** Why, for the user. */
  message: string;
}
/** A repository a GitHub sign-in account can reach through the app. */
export interface Repository {
  /** "owner/name". */
  fullName: string;
  cloneUrl: string;
  htmlUrl: string;
  defaultBranch: string;
  private: boolean;
  archived: boolean;
  /** false: the site can be read but not published. */
  canPush: boolean;
  /** A site already uses this repository. */
  added: boolean;
}

export interface RepositoryList {
  /** Sorted by name, ignoring case. */
  repositories: Repository[];
  /** Where to install the app on more repositories; "" if unknown. */
  installUrl: string;
  /** There were more repositories than could be listed. */
  truncated: boolean;
}

/** What a repository advertises before it is added as a site. */
export interface RemoteInfo {
  /** "" for an empty repository. */
  defaultBranch: string;
  /** Sorted branch names. */
  branches: string[];
}
