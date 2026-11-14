// Shell-agnostic contract. Desktop implements it with Wails bindings; mobile will implement it with an Expo module.
export interface SiteSummary {
  id: string;
  name: string;
  /** Host name of the git server, e.g. "github.com"; "" for local paths. */
  host: string;
  repoUrl: string;
  branch: string;
  /** ISO 8601 time of the last successful sync. */
  lastSync: string;
}
export interface SyncResult {
  site: SiteSummary;
  /** Publish-branch revision after the fetch. */
  mainRev: string;
}
export interface Bridge {
  version(): Promise<string>;
  listSites(): Promise<SiteSummary[]>;
  /** Rejects if the repo is already a site or the URL contains credentials. */
  addSite(repoUrl: string, branch: string): Promise<SiteSummary>;
  sync(siteId: string): Promise<SyncResult>;
}
