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
export type FieldType =
  | "string" | "text" | "markdown" | "number" | "boolean" | "date"
  | "datetime" | "select" | "list" | "image" | "object" | "raw";
export interface Field {
  name: string;
  label?: string;
  type: FieldType;
  required?: boolean;
  /** Choices of a select, or of a list of selects. */
  options?: string[];
  /** Item type of a list. */
  of?: FieldType;
  /** Sub-fields of an object, or of a list of objects. */
  fields?: Field[];
}
export type Format = "yaml-frontmatter" | "toml-frontmatter" | "json-frontmatter";
export interface Collection {
  name: string;
  label?: string;
  path: string;
  /** Pattern for new files, e.g. "{slug}.md". */
  filename: string;
  format: Format;
  fields: Field[];
}
export type SchemaSource = "pressroom.yml" | ".pages.yml" | "decap" | "inferred";
export interface Schema {
  source: SchemaSource;
  /** The config file read; absent when inferred. */
  sourcePath?: string;
  /** Site generator detected; only when inferred. */
  generator?: string;
  collections: Collection[];
  /** Things skipped or not understood, to show the user. */
  warnings?: string[];
}
export interface Bridge {
  version(): Promise<string>;
  listSites(): Promise<SiteSummary[]>;
  /** Rejects if the repo is already a site or the URL contains credentials. */
  addSite(repoUrl: string, branch: string): Promise<SiteSummary>;
  sync(siteId: string): Promise<SyncResult>;
  /** The site's schema at its last synced revision. Rejects if the site's config file is invalid. */
  getSchema(siteId: string): Promise<Schema>;
  /** A schema inferred from the site's files, ignoring any config file. */
  proposeSchema(siteId: string): Promise<Schema>;
}
