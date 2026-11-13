// Shell-agnostic contract. Desktop implements it with Wails bindings; mobile will implement it with an Expo module.
export interface SiteSummary { id: string; name: string; repoUrl: string; branch: string }
export interface Bridge {
  version(): Promise<string>;
  listSites(): Promise<SiteSummary[]>;
}
