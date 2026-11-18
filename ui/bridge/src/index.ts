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
  /** The account whose token is used; left out for a site with no sign-in. */
  accountId?: string;
  /** S3 media target name → storage identity ID, on this device. */
  storageBindings?: Record<string, string>;
  /** The site's folder in its repository; absent = the whole repository. */
  root?: string;
  /** The DID the site publishes to atproto as; absent when atproto is off. */
  atprotoDid?: string;
}
/** An atproto account signed in on this device. Its session stays in the keychain. */
export interface AtprotoIdentity {
  id: string;
  handle: string;
  did: string;
  pds: string;
  createdAt: string;
}
/** How one collection publishes to atproto. */
export interface AtprotoCollection {
  /** "all": every published entry; "explicit": entries opt in. */
  publish: "all" | "explicit";
  /** Path on the site, with {slug} and optionally {year} {month} {day}. */
  url: string;
}
/** A site's committed atproto settings (.pressroom/atproto.yml). */
export interface AtprotoSettings {
  did: string;
  publication: string;
  url: string;
  key: string;
  wellKnown: string;
  collections: Record<string, AtprotoCollection>;
}
export interface AtprotoSiteStatus {
  /** Absent when atproto is off. */
  settings?: AtprotoSettings;
  suggestion: AtprotoSettings;
  /** This device's identity for settings.did; absent = sign in as it. */
  identityId?: string;
  handle?: string;
  /** The publication record's, when it could be read. */
  name?: string;
  description?: string;
  /** The settings file is invalid: atproto is off until it is fixed or turned off. */
  error?: string;
}
export interface AtprotoSettingsInput {
  /** enableAtproto only. */
  identityId: string;
  url: string;
  name: string;
  description?: string;
  key?: string;
  wellKnown?: string;
  collections: Record<string, AtprotoCollection>;
}
/** One collection in a feed the app writes (Astro, Eleventy). url: Astro entry address pattern, /posts/{slug}/. */
export interface FeedSource {
  name: string;
  path?: string;
  url?: string;
  date?: string;
}

/** A site's RSS feed essentials. limit 0 = every entry. */
export interface FeedSettings {
  enabled: boolean;
  title: string;
  description: string;
  limit: number;
  fullContent: boolean;
  collections: FeedSource[];
  siteUrl: string;
}

/** Which settings the site's feed lets the app change. */
export type FeedCan = { [K in "enabled" | "title" | "description" | "limit" | "fullContent" | "collections" | "siteUrl"]: boolean };

/**
 * builtin: the generator's own feed (Hugo, Zola, jekyll-feed); app: a feed file the app wrote;
 * custom: the site's own feed, not edited; none: no feed, can be set up; unknown: no feed, can't.
 */
export type FeedKind = "builtin" | "app" | "custom" | "none" | "unknown";

export interface FeedStatus {
  generator: string;
  kind: FeedKind;
  how: string;
  feedPath: string;
  files: string[];
  settings: FeedSettings;
  can: FeedCan;
  fixed?: string[];
  notes?: string[];
  /** For a site's own feed (kind custom): which settings were read from its files; the rest are unknown. */
  read: FeedCan;
  /** The start of that feed's file, and which file it is. */
  preview?: string;
  previewFile?: string;
}

export interface LiveCheck {
  ok: boolean;
  url: string;
  detail: string;
}
/** A sign-in waiting in the browser: open authUrl, then waitAtprotoSignIn. */
export interface AtprotoSignIn {
  id: string;
  authUrl: string;
}
/** An S3-compatible provider account on this device. Its keys stay in the keychain. */
export interface StorageIdentity {
  id: string;
  label: string;
  kind: "s3";
  endpoint: string;
  region?: string;
  /** The access key's last 4 characters. */
  accessKeyHint: string;
  createdAt: string;
}
export interface AddStorageRequest {
  label: string;
  endpoint: string;
  region?: string;
  accessKey: string;
  secret: string;
}
/** Fields left out stay; keys change only together. */
export interface StorageUpdate {
  label?: string;
  endpoint?: string;
  region?: string;
  accessKey?: string;
  secret?: string;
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
  /** Image or markdown: the media target new images go to; absent = the default. */
  media?: string;
}
export type Format = "yaml-frontmatter" | "toml-frontmatter" | "json-frontmatter";
/** A single file's format: a page's frontmatter, or a data file's syntax. */
export type FileFormat = Format | "yaml" | "toml" | "json";

/** One file edited on its own: a page, or a data or config file (or one section of it). */
export interface SchemaFile {
  /** Its name in getFile and saveFile. */
  name: string;
  label?: string;
  path: string;
  /** The top-level key edited (Hugo's params); absent = the whole file. */
  section?: string;
  format: FileFormat;
  fields: Field[];
}

/** A single file opened for editing. */
export interface SiteFile {
  name: string;
  path: string;
  fields: Record<string, unknown>;
  keys: string[];
  /** Pages only. */
  body: string;
  format: FileFormat;
  source: "main" | "draft";
  /** Pass back in FileEdit.base. */
  base: string;
  /** false: the site doesn't have the file yet; saving creates it. */
  exists: boolean;
  readOnly: boolean;
  /** Why it's read-only. */
  why?: string;
  /** The draft's name when source is "draft". */
  draft?: string;
  /** The publish branch as read: restartDraft's seenMain when the file changed there since the draft began. */
  mainRev: string;
  notes?: string[];
}

export interface FileEdit {
  name: string;
  base: string;
  fields: Record<string, unknown>;
  delete?: string[];
  /** Pages only; left out = unchanged. */
  body?: string;
}

/** Values already used for a field across a collection, most used first. */
export interface FieldValues {
  field: string;
  values: string[];
}

export type SEOPartState = "on" | "app" | "own" | "off" | "none" | "unknown";

/** A sitemap, robots.txt or social sharing tags. */
export interface SEOPart {
  state: SEOPartState;
  how: string;
  /** Where it is on the site. */
  path?: string;
  files?: string[];
  /** The app can turn it on (and, when on, off). */
  can: boolean;
  notes?: string[];
}

export interface SEOStatus {
  generator: string;
  sitemap: SEOPart;
  robots: SEOPart;
  social: SEOPart;
  siteUrl: string;
  /** Collections missing the fields the sharing tags read. */
  fields: { collection: string; missing: Field[] }[];
  recommended: Field[];
  /** Pass back as seen in saveSeo. */
  key: string;
}

export interface SEOChange {
  sitemap?: boolean;
  robots?: boolean;
  social?: boolean;
  siteUrl?: string;
}
export interface Collection {
  name: string;
  label?: string;
  path: string;
  /** Pattern for new files, e.g. "{slug}.md". */
  filename: string;
  format: Format;
  fields: Field[];
}
/** One collection as the user left it; was is its name when the editor opened (absent = new). */
export interface CollectionEdit {
  was?: string;
  collection: Collection;
}
export type SchemaSource = "pressroom.yml" | ".pages.yml" | "decap" | "inferred";
export interface Schema {
  source: SchemaSource;
  /** The config file read; absent when inferred. */
  sourcePath?: string;
  /** Site generator detected; only when inferred. */
  generator?: string;
  collections: Collection[];
  /** Single files: pages (an About page) and data or config files. */
  files: SchemaFile[];
  /** Where images go, the first being the default; absent when the site has no media folder known. */
  media?: Media[];
  /** Things skipped or not understood, to show the user. */
  warnings?: string[];
  /** Set when this upload bound the target to a storage identity. */
  boundTo?: string;
}
export interface Media {
  /** Target name fields refer to; "default" when the config names none. */
  name: string;
  /** Repo folder, e.g. "static/images"; "" for S3. */
  input: string;
  /** Public path prefix pages use, e.g. "/images". */
  output: string;
  storage: "repo" | "s3";
  maxWidth?: number;
  /** Guessed from the site's folders, not configured. */
  inferred?: boolean;
  /** S3 storage: the bucket; the endpoint, when the config names one (it picks which storage identities fit). */
  s3?: { bucket: string; publicUrl: string; endpoint?: string; prefix?: string };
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

export interface StartSignInRequest {
  /** Only "github.com" for now. */
  host: string;
  /** Sign in again for this account instead of adding one. */
  accountId?: string;
}

/** What the user needs to finish a sign-in in the browser. */
export interface SignIn {
  id: string;
  /** The code the user types at verificationUri. */
  userCode: string;
  verificationUri: string;
  /** ISO 8601 time after which the code no longer works. */
  expiresAt: string;
}

export type AuthKind = "token" | "github-app";
export type HostKind = "github" | "gitlab" | "bitbucket" | "gitea" | "generic";

/** A saved sign-in for one git host. Its token stays in the OS keychain. */
export interface Account {
  id: string;
  /** Host name of the git server, with the port if it is not the default. */
  host: string;
  kind: HostKind;
  /** Sent with the token; left out when the host kind's convention is used. */
  username?: string;
  label: string;
  /** ISO 8601 time the account was added. */
  createdAt: string;
  /** How the account signs in: a token entered by hand, or a GitHub App sign-in the app keeps fresh. */
  auth: AuthKind;
  /** The host's own ID for the user, when known. */
  remoteId?: string;
  /** The host's picture of the user (GitHub sign-ins). */
  avatarUrl?: string;
  /** Commit author overrides; absent = the host's default. */
  authorName?: string;
  authorEmail?: string;
}

/** Changes to a git identity: a field left out stays; "" clears an author field. */
export interface AccountUpdate {
  label?: string;
  authorName?: string;
  authorEmail?: string;
}

export interface AddAccountRequest {
  /** Host name, or any URL on the host. */
  host: string;
  /** Leave out to detect from the host. */
  kind?: HostKind;
  username?: string;
  label?: string;
  /** Kept in the OS keychain; never returned by any call. */
  token: string;
}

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
}

export interface PublishResult {
  /** The publish branch after publishing. */
  mainRev: string;
  entry: EntryRef;
  /** The entry's document record; absent when the entry does not publish to atproto. */
  atproto?: AtprotoOutcome;
}
/** "pending": the entry names a record the PDS does not have yet (retry); "signed-out": sign in as the site's account. */
export type AtprotoState = "published" | "pending" | "signed-out" | "deleted";
export interface AtprotoOutcome {
  state: AtprotoState;
  uri?: string;
  detail?: string;
}
export interface PublishOptions {
  /** true opts the entry in (explicit collections), false opts it out; absent keeps the entry's own setting. */
  atproto?: boolean;
}
/** The suggested Bluesky post for an entry. */
export interface BlueskyPreview {
  /** The entry's own text when it fits in a post, else its title and description. Never the link. */
  text: string;
  /** text is the entry's whole body. */
  whole: boolean;
  /** The entry's address on the site; the post's card links it. */
  link: string;
  title: string;
  description: string;
  /** Repo path of the card thumbnail. */
  image?: string;
  /** Graphemes allowed. */
  limit: number;
}
export interface BlueskyPost {
  uri: string;
  cid: string;
  /** The post on bsky.app. */
  url: string;
}
/** An entry's atproto state, for the editor. */
export interface EntryAtproto {
  /** The site publishes this collection to atproto. */
  enabled: boolean;
  /** The frontmatter key the app owns: hide it from the form. */
  key?: string;
  mode?: "all" | "explicit";
  optedIn: boolean;
  uri?: string;
  /** Absent: never published to atproto. */
  state?: AtprotoState;
  bluesky?: string;
  handle?: string;
}

export interface DirectResult {
  /** The publish branch after the save: the entry's new base. */
  mainRev: string;
  /** false: nothing differed and no commit was made. */
  changed: boolean;
  /** The entry's document record was rewritten. */
  atproto?: AtprotoOutcome;
}

/**
 * Why a write was refused as a conflict:
 * - "stale": the draft or entry changed elsewhere since it was opened; reload.
 * - "path": the publish branch changed the entry's file; choose a version.
 * - "has-draft": a direct save to an entry that has a draft.
 */
export type ConflictKind = "stale" | "path" | "has-draft";

export interface ConflictInfo {
  kind: ConflictKind;
  /** The file in conflict; "" if unknown. */
  path: string;
}

const conflictTag = /\s*\[conflict:(stale|path|has-draft):([^\]]*)\]\s*$/;

const unboundTag = /\s*\[media-unbound:([^\]]*)\]\s*$/;

/** The media target an upload needs a storage identity for, from the core's "[media-unbound:<name>]" tag. */
export function unboundMediaOf(e: unknown): string | null {
  const m = unboundTag.exec(e instanceof Error ? e.message : String(e));
  return m ? m[1] : null;
}

/** The conflict a rejected write reported (the core tags its message), or undefined. */
export function conflictOf(err: unknown): ConflictInfo | undefined {
  const m = conflictTag.exec(err instanceof Error ? err.message : String(err));
  return m ? { kind: m[1] as ConflictKind, path: m[2] } : undefined;
}

/** An error's message for people: without the conflict or media tag. */
export function errorText(err: unknown): string {
  return (err instanceof Error ? err.message : String(err)).replace(conflictTag, "").replace(unboundTag, "");
}

export interface MediaUpload {
  entry: EntryRef;
  /** Entry.base as open. */
  base: string;
  /** The original file name. */
  name: string;
  /** The file's bytes, base64. */
  data: string;
  /** The media target (a field's media option); absent = the default. */
  media?: string;
}

export interface MediaRef {
  /** What to put in the page: a public path or an S3 URL. */
  url: string;
  /** Repository path; "" for S3. */
  path: string;
  /** Repo storage: the entry's draft after the image was committed (the entry's new base). */
  draft?: DraftRef;
  width: number;
  height: number;
  warnings?: string[];
}

export interface MediaData {
  mime: string;
  /** base64 */
  data: string;
}

/** One of a site's media targets, as seen on this device. */
export interface MediaTarget {
  name: string;
  default: boolean;
  storage: "repo" | "s3";
  input: string;
  output: string;
  bucket?: string;
  /** The endpoint the config names, if any. */
  endpoint?: string;
  inferred: boolean;
  /** S3: the storage identity used on this device; absent = none chosen yet. */
  boundTo?: string;
}

/** The account-wide library: the repository that holds saved items on this device. */
export interface LibraryStatus {
  set: boolean;
  repoUrl: string;
  branch: string;
  accountId: string;
  lastSync: string;
}

/** A passage kept from a saved item. */
export interface Highlight {
  text: string;
  added: string;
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
}

/** Fields left out stay as they are. copyText "" removes the copy. */
export interface SavedItemEdit {
  note?: string;
  highlights?: Highlight[];
  copyText?: string;
}

/** True if err is the core's "no library set up". */
export function isNoLibrary(err: unknown): boolean {
  return (err instanceof Error ? err.message : String(err)).includes("no library set up");
}

export interface Bridge {
  version(): Promise<string>;
  /** Opens a link in the user's browser. */
  openUrl(url: string): Promise<void>;
  /** Enters or leaves full screen. A no-op where the shell has no windows. */
  toggleFullscreen(): Promise<void>;
  listSites(): Promise<SiteSummary[]>;
  /**
   * Rejects if the repo is already a site, the URL contains credentials, or the
   * account cannot be used with the URL. Leave accountId out for a public repo.
   */
  /** root: the site's folder in the repository (monorepos); absent = the whole repository. */
  addSite(repoUrl: string, branch: string, accountId?: string, root?: string): Promise<SiteSummary>;
  /**
   * Lists the repositories a GitHub sign-in account can reach. Rejects for
   * accounts with a pasted token (their repository URL is typed in).
   */
  listRepositories(accountId: string): Promise<RepositoryList>;
  /**
   * Lists a repository's branches without adding it; also checks the account's token.
   * For a GitHub sign-in account, a repository the app cannot reach rejects with a
   * message naming it and the install link.
   */
  remoteInfo(repoUrl: string, accountId?: string): Promise<RemoteInfo>;
  sync(siteId: string): Promise<SyncResult>;
  listAccounts(): Promise<Account[]>;
  addAccount(req: AddAccountRequest): Promise<Account>;
  /** Rejects while a site uses the account. */
  removeAccount(accountId: string): Promise<void>;
  listAtproto(): Promise<AtprotoIdentity[]>;
  atprotoStatus(siteId: string): Promise<AtprotoSiteStatus>;
  /** Creates the publication record and commits the settings. */
  enableAtproto(siteId: string, input: AtprotoSettingsInput): Promise<AtprotoSiteStatus>;
  updateAtproto(siteId: string, input: AtprotoSettingsInput): Promise<AtprotoSiteStatus>;
  /** Removes the settings and the publication record; document records stay. */
  disableAtproto(siteId: string): Promise<void>;
  /** Fetches the deployed site's well-known file. */
  checkAtprotoLive(siteId: string): Promise<LiveCheck>;
  /** The site's RSS feed and what can be changed (ADR 0019). */
  /** Opens a single file: its draft if it has one. */
  getFile(siteId: string, name: string): Promise<SiteFile>;
  /** Saves to the file's draft (publish it with publish()). Stale saves reject with a "changed elsewhere" message. */
  saveFile(siteId: string, edit: FileEdit): Promise<SaveResult>;
  /** Values the collection's entries already use, per field, for suggestions. */
  suggestValues(siteId: string, collection: string): Promise<FieldValues[]>;
  /** The site's sitemap, robots.txt and sharing tags. */
  getSeo(siteId: string): Promise<SEOStatus>;
  /** Sets up what change asks for, committed to the publish branch. seen: SEOStatus.key as opened. */
  saveSeo(siteId: string, seen: string, change: SEOChange): Promise<SEOStatus>;
  getFeed(siteId: string): Promise<FeedStatus>;
  /** Changes the feed and commits to the publish branch; "stale" conflict if seen is out of date. */
  saveFeed(siteId: string, seen: FeedSettings, settings: FeedSettings): Promise<FeedStatus>;
  /** Fetches the feed from the deployed site. */
  checkFeedLive(siteId: string): Promise<LiveCheck>;
  /** Resolves the handle and starts OAuth; open authUrl in the browser. */
  startAtprotoSignIn(handle: string): Promise<AtprotoSignIn>;
  waitAtprotoSignIn(signInId: string): Promise<AtprotoIdentity>;
  cancelAtprotoSignIn(signInId: string): Promise<void>;
  /** Refused while a site publishes as it; the error names the sites. */
  removeAtproto(id: string): Promise<void>;
  listStorage(): Promise<StorageIdentity[]>;
  addStorage(req: AddStorageRequest): Promise<StorageIdentity>;
  updateStorage(id: string, update: StorageUpdate): Promise<StorageIdentity>;
  /** Refused while a site is bound to it; the error names the sites. */
  removeStorage(id: string): Promise<void>;
  /** Changes a git identity's label or commit author. */
  updateAccount(accountId: string, update: AccountUpdate): Promise<Account>;
  /** Starts a browser sign-in and returns the code to show. Follow with waitSignIn. */
  startSignIn(req: StartSignInRequest): Promise<SignIn>;
  /**
   * Resolves with the account once the user has finished in the browser.
   * Rejects if the code expires or the sign-in is cancelled. Call once per sign-in.
   */
  waitSignIn(signInId: string): Promise<Account>;
  cancelSignIn(signInId: string): Promise<void>;
  /** Replaces a token account's token, e.g. after it expired. Rejects for accounts that sign in through the host. */
  setAccountToken(accountId: string, token: string): Promise<void>;
  /** The site's schema at its last synced revision. Rejects if the site's config file is invalid. */
  getSchema(siteId: string): Promise<Schema>;
  /** A schema inferred from the site's files, ignoring any config file. */
  proposeSchema(siteId: string): Promise<Schema>;
  /**
   * Writes the site's collections to pressroom.yml (created if the site used another config or
   * none) and returns the schema as it now loads. seen is the collections the editor opened with:
   * if they changed since, it rejects with a "stale" conflict. Entry files are never moved.
   */
  saveCollections(siteId: string, seen: Collection[], collections: CollectionEdit[]): Promise<Schema>;
  /** A collection's entries at the last sync, with new entries that exist only in drafts. No network. */
  listEntries(siteId: string, collection: string): Promise<EntryList>;
  /** Opens an entry from its draft if it has one, else from the publish branch. No network. */
  getEntry(siteId: string, ref: EntryRef): Promise<Entry>;
  /** Starts a draft that deletes the entry (a page bundle's whole folder). base: Entry.base as opened. */
  deleteEntry(siteId: string, ref: EntryRef, base: string): Promise<DraftRef>;
  /** Starts a draft that moves the entry to a new slug and/or collection; the draft's entry is the new path. */
  renameEntry(siteId: string, ref: EntryRef, base: string, to: MoveEntry): Promise<DraftRef>;
  /** Starts a draft with a copy of the entry under a new slug (without its atproto link). */
  duplicateEntry(siteId: string, ref: EntryRef, slug: string): Promise<DraftRef>;
  /** The entry's changes on the publish branch (GitHub sites; needs the network). */
  entryHistory(siteId: string, ref: EntryRef): Promise<EntryHistory>;
  /** The entry as it was at a commit, read-only. */
  getEntryAt(siteId: string, ref: EntryRef, rev: string): Promise<Entry>;
  /** Saves the entry as it was at rev to its draft; publish to restore. */
  restoreEntry(siteId: string, ref: EntryRef, rev: string, base: string): Promise<SaveResult>;
  /** Deploys and checks on a publish-branch commit ("" = the newest synced). GitHub sites. */
  deployStatus(siteId: string, rev?: string): Promise<DeployStatus>;
  /** Forgets the site on this device (settings and local copy). Nothing on the host changes. */
  removeSite(siteId: string): Promise<void>;
  getLibrary(): Promise<LibraryStatus>;
  /** Clones repoUrl as the library, replacing any library set up before. */
  setLibrary(repoUrl: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  removeLibrary(): Promise<void>;
  syncLibrary(): Promise<LibraryStatus>;
  /** Saves a link (fetching a copy when it can); a link already saved gets the note and highlights added. */
  saveItem(input: SaveItemInput): Promise<SavedItem>;
  /** Newest first. Rejects with "no library set up" (isNoLibrary) when there is none. */
  listSaved(): Promise<SavedItemSummary[]>;
  getSaved(id: string): Promise<SavedItem>;
  updateSaved(id: string, edit: SavedItemEdit): Promise<SavedItem>;
  refetchCopy(id: string): Promise<SavedItem>;
  deleteSaved(id: string): Promise<void>;
  /**
   * Saves to the entry's draft branch. Rejects with a "changed elsewhere" message if the
   * draft or file changed since the entry was opened (reload it), and for read-only entries.
   */
  saveDraft(siteId: string, edit: EntryEdit): Promise<SaveResult>;
  /** The site's drafts at the last sync, newest first. No network. */
  listDrafts(siteId: string): Promise<DraftSummary[]>;
  /**
   * Publishes the draft as one commit and deletes it. draft.rev is the tip the user saw.
   * Rejects with a conflict (see conflictOf): "stale" if the draft moved since, "path" if
   * the publish branch changed the entry's file.
   */
  publish(siteId: string, draft: DraftRef, opts?: PublishOptions): Promise<PublishResult>;
  /** The entry's atproto state; rev is its draft tip, if it has a draft. */
  getEntryAtproto(siteId: string, ref: EntryRef, rev?: string): Promise<EntryAtproto>;
  /** Writes a published entry's record again (after "pending" or "signed-out"). */
  retryAtproto(siteId: string, ref: EntryRef): Promise<AtprotoOutcome>;
  previewBlueskyPost(siteId: string, ref: EntryRef): Promise<BlueskyPreview>;
  /** Posts once, for a published entry with a document record. */
  postToBluesky(siteId: string, ref: EntryRef, post: { text: string; linkCard: boolean }): Promise<BlueskyPost>;
  /** Deletes the draft if it is still at draft.rev ("stale" conflict otherwise). */
  discardDraft(siteId: string, draft: DraftRef): Promise<void>;
  /**
   * "Keep my draft" after a "path" conflict: restarts the draft on the current publish branch.
   * seenMain is the base of the published version the user was shown (getPublished); if the
   * file moved again since, it rejects with a "path" conflict. Publish the result.
   */
  restartDraft(siteId: string, draft: DraftRef, seenMain: string): Promise<DraftRef>;
  /**
   * Saves straight to the publish branch, no draft. Rejects for new entries, with a
   * "has-draft" conflict if any draft changes the entry, and "path" if the file moved.
   */
  saveDirect(siteId: string, edit: EntryEdit): Promise<DirectResult>;
  /** The entry as on the publish branch only, ignoring drafts. Rejects if it is not published. */
  getPublished(siteId: string, ref: EntryRef): Promise<Entry>;
  /**
   * Adds an image to an entry. Repo storage: resized, metadata stripped and committed to the
   * entry's draft (started if needed; result.draft.rev is the entry's new base); same conflict
   * rules as saveDraft. S3: uploaded at once. Rejects for non-images, over 20 MB, LFS folders,
   * sites with no media folder, unknown targets, and S3 targets with no storage identity (unboundMediaOf).
   */
  addMedia(siteId: string, upload: MediaUpload): Promise<MediaRef>;
  /** An image an entry refers to (src as written in the page), for previews. Rejects for external URLs. */
  getMedia(siteId: string, ref: EntryRef, src: string): Promise<MediaData>;
  /** The site's media targets, the default first; empty when it has none. */
  mediaStatus(siteId: string): Promise<MediaTarget[]>;
  /**
   * Chooses the storage identity for an S3 media target on this device; "" unbinds.
   * Uploads to an unbound target reject with a tag read by unboundMediaOf.
   */
  bindStorage(siteId: string, media: string, storageId: string): Promise<void>;
}
