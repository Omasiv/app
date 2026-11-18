export interface SiteSummary {
  id: string;
  name: string;
  /** Host name of the git server, e.g. "github.com"; "" for local paths. */
  host: string;
  repoUrl: string;
  branch: string;
  /** ISO 8601 time of the last successful sync. */
  lastSync: string;
  /** The account whose token is used; left out for a site with no sign-in. */
  accountId?: string;
  /** S3 media target name → storage identity ID, on this device. */
  storageBindings?: Record<string, string>;
  /** The site's folder in its repository; absent = the whole repository. */
  root?: string;
  /** The DID the site publishes to atproto as; absent when atproto is off. */
  atprotoDid?: string;
}
export interface LiveCheck {
  ok: boolean;
  url: string;
  detail: string;
}
export interface SyncResult {
  site: SiteSummary;
  /** Publish-branch revision after the fetch. */
  mainRev: string;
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
