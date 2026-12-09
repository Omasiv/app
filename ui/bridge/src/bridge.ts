import type { ImageFix, ImageLocation } from "./types/image";
import type { UpdatesBridge } from "./types/updates";
import type { CaptureBridge } from "./types/capture";
import type { ImageEditorBridge } from "./types/imageEditor";
import type { NotificationsBridge } from "./types/notifications";
import type {
  ActivityPage,
  ActivityQuery,
  SearchPage,
  SearchQuery,
  SiteStatsPage,
} from "./types/search";
import type { AddSiteRequest, CloneProgress, SiteOverview } from "./types/overview";
import type { TermEdit, TermList } from "./types/taxonomy";
import type {
  Account,
  AccountUpdate,
  AddAccountRequest,
  AddStorageRequest,
  SignIn,
  StartSignInRequest,
  StorageIdentity,
  StorageUpdate,
} from "./types/accounts";
import type { BlueskySettingsInput, BlueskySiteStatus, EntryBluesky } from "./types/bluesky";
import type { BulkPlan, OutboxItem, OutboxState } from "./types/outbox";
import type {
  SiteCopyCreateRequest,
  SiteCopyPlan,
  SiteCopyPrepareRequest,
  SiteCopyResult,
  SiteCopyReview,
  SiteCopyReviewRequest,
} from "./types/sitecopy";
import type {
  CrossCount,
  CrossDest,
  CrossPreview,
  EntryCrosspost,
  PostTemplateInput,
  PostTemplatePreview,
} from "./types/crosspost";
import type {
  EntryFediverse,
  FediverseIdentity,
  FediversePost,
  FediversePostInput,
  FediversePreview,
  FediverseSettingsInput,
  FediverseSignIn,
  FediverseSiteStatus,
} from "./types/fediverse";
import type {
  MicropubIdentity,
  MicropubPost,
  MicropubPostInput,
  MicropubPreview,
  MicropubSettingsInput,
  MicropubSiteStatus,
} from "./types/micropub";
import type {
  DevtoIdentity,
  DevtoPost,
  DevtoPreview,
  DevtoSettingsInput,
  DevtoSiteStatus,
} from "./types/devto";
import type {
  AtprotoIdentity,
  AtprotoOutcome,
  AtprotoSettingsInput,
  AtprotoSignIn,
  AtprotoSiteStatus,
  BlueskyPost,
  BlueskyPreview,
  EntryAtproto,
} from "./types/atproto";
import type {
  DeployStatus,
  DirectResult,
  DraftChanges,
  DraftCheck,
  DraftRef,
  DraftSummary,
  Entry,
  EntryEdit,
  HealthReport,
  EntryHistory,
  EntryList,
  EntryRef,
  MoveEntry,
  PublishOptions,
  PublishResult,
  SaveResult,
} from "./types/content";
import type { FeedSettings, FeedStatus } from "./types/feed";
import type { EntryLinks, ExternalCheckStatus, Link, LinkFix, LinkReport } from "./types/links";
import type {
  ReactionState,
  ReplyResult,
  ExploreList,
  ExplorePage,
  ExploreSource,
  FeedCandidate,
  HNThread,
  FeedOptions,
  ReaderFilters,
  ReadableArticle,
  FeedItem,
  FeedItemDetail,
  FeedItemQuery,
  FeedRefresh,
  Subscription,
  SubscribeInput,
} from "./types/reader";
import type {
  LibraryNote,
  NoteCreate,
  NoteEdit,
  NoteList,
  ScratchpadExtract,
  ScratchpadExtraction,
  ScratchpadExtractionAttempt,
} from "./types/notes";
import type {
  MapCreate,
  MapExport,
  MapList,
  MapLayout,
  MapOp,
  MapScope,
  MapView,
  SavedExport,
} from "./types/maps";
import type {
  LibraryStatus,
  LibrarySyncState,
  LibraryFileChoice,
  ReaderRepoStatus,
  SaveItemInput,
  SavedItem,
  SavedItemEdit,
  SavedItemSummary,
} from "./types/library";
import type {
  MediaData,
  ConvertResult,
  ImageEdit,
  ImageEditOps,
  ImagePreview,
  MediaFileUpload,
  MediaMetadataEdit,
  MediaReplace,
  MediaPage,
  MediaQuery,
  MediaRef,
  MediaTarget,
  MediaUpload,
} from "./types/media";
import type {
  Collection,
  CollectionEdit,
  FieldIssue,
  FieldValues,
  FileEdit,
  Media,
  Option,
  PatternTest,
  Schema,
  SiteFile,
} from "./types/schema";
import type { PreviewPage, PreviewStatus } from "./types/preview";
import type { HeldChange, PushHeldResult, QueueStatus } from "./types/queue";
import type {
  DeployConnection,
  DeployHostInfo,
  DeployHostLink,
  DeployHistory,
  DeployHostProject,
  DeployLog,
} from "./types/deployHost";
import type { BuildMarker, SEOChange, SEOStatus } from "./types/seo";
import type { CleanupPlanSummary, CleanupPlanView, CleanupResult } from "./types/cleanup";
import type {
  LiveCheck,
  RemoteInfo,
  RepositoryList,
  SaveHistory,
  SiteSummary,
  LocalFolder,
  SyncResult,
} from "./types/sites";

/** An icon a live site offers. */
export interface SiteIcon {
  url: string;
  type: string;
  size: number;
  /** Over what is kept by default (64 KB); it can still be chosen. */
  tooLarge: boolean;
  /** The icon as a data URI. */
  data: string;
}

export interface Bridge {
  version(): Promise<string>;
  /** Opens a link in the user's browser. */
  openUrl(url: string): Promise<void>;
  /** Whether the window is shown: the core's watchers run only while it is (deploys, feeds). */
  setWindowVisible(visible: boolean): Promise<void>;
  /** Enters or leaves full screen. A no-op where the shell has no windows. */
  toggleFullscreen(): Promise<void>;
  /** Desktop: app updates (ADR 0073). Absent where the shell has no updater. */
  updates?: UpdatesBridge;
  /** Desktop: the capture hotkey and window (ADR 0076). Absent where the shell has none. */
  capture?: CaptureBridge;
  /** Desktop: the image editor window. Absent where the shell has none; the editor is then a dialog. */
  imageEditor?: ImageEditorBridge;
  /** Desktop: system notifications (ADR 0074). Absent where the shell has none. */
  notifications?: NotificationsBridge;
  siteOverview(siteId: string): Promise<SiteOverview>;
  addSiteTracked(request: AddSiteRequest, signal?: AbortSignal): Promise<SiteSummary>;
  /** Desktop: tells the window whether something is unsaved, so closing or quitting asks first. */
  setUnsavedChanges?(dirty: boolean): void;
  /** Desktop: the window was asked to close while something is unsaved; the page should ask the person. */
  /** Asks the page before the window closes or the app quits. quit: the app is quitting. */
  onCloseRequested?(callback: (quit: boolean) => void): () => void;
  /** Desktop: the person chose to leave; close the window now. */
  /** Answers the ask: the window closes, or with quit, the app quits. */
  confirmClose?(quit?: boolean): void;
  /** Desktop: a native menu item was chosen; `id` is a registered command's id. */
  onMenuCommand?(callback: (id: string) => void): () => void;
  /** Desktop: the commands available now, so the menu bar greys out the rest. */
  setMenuEnabled?(ids: string[]): void;
  onCloneProgress(operationId: string, callback: (progress: CloneProgress) => void): () => void;
  listActivity(query: ActivityQuery): Promise<ActivityPage>;
  listSitesWithStats(): Promise<SiteStatsPage>;
  searchAll(query: SearchQuery): Promise<SearchPage>;
  listSites(): Promise<SiteSummary[]>;
  /**
   * Rejects if the repo is already a site, the URL contains credentials, or the
   * account cannot be used with the URL. Leave accountId out for a public repo.
   */
  /** root: the site's folder in the repository (monorepos); absent = the whole repository. */
  addSite(repoUrl: string, branch: string, accountId?: string, root?: string): Promise<SiteSummary>;
  /** Renames the site on this device. */
  setSiteName(siteId: string, name: string): Promise<void>;
  /** Fetches the favicon of the site's live address and keeps it with the site. */
  refreshSiteIcon(siteId: string): Promise<SiteSummary>;
  /** Every icon the live site offers (large ones flagged), to choose from. */
  findSiteIcons(siteId: string): Promise<SiteIcon[]>;
  /** Keeps a chosen icon (its data URI) with the site. */
  setSiteIcon(siteId: string, icon: string): Promise<SiteSummary>;
  /** Asks the person to choose a folder on this computer; null when they cancel. */
  pickFolder(): Promise<string | null>;
  /**
   * Asks the shell to show the system save dialog and write `data` (an SVG or Mermaid text) to the
   * file the person picks. The page never supplies a path: the shell owns it, forces the kind's
   * extension and writes the file. `cancelled` is set when the dialog is closed; nothing is written.
   */
  saveExportFile(file: {
    suggestedName: string;
    kind: "svg" | "mermaid";
    data: string;
  }): Promise<SavedExport>;
  /**
   * The font families installed on this computer, sorted; the editor's font picker offers them.
   * Empty when the computer's font list cannot be read.
   */
  installedFonts(): Promise<string[]>;
  /** Describes the repository that holds a folder on this computer (local sites). */
  probeLocalFolder(folder: string): Promise<LocalFolder>;
  /** Adds a folder the user already has as a site; branch "" = the one checked out. */
  addLocalSite(folder: string, branch: string, signCommits: boolean): Promise<SiteSummary>;
  /** Local sites: sign the app's commits with the user's git signing key, or not. */
  setSiteSignCommits(siteId: string, on: boolean): Promise<void>;
  /** Local sites: publish to another branch of the repository. */
  setLocalSiteBranch(siteId: string, branch: string): Promise<void>;
  /** Local sites: the folder moved; point the site at its new place. */
  relocateLocalSite(siteId: string, folder: string): Promise<SiteSummary>;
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
  listTerms(siteId: string, collection: string, field: string): Promise<TermList>;
  renameTerm(siteId: string, edit: TermEdit): Promise<DraftRef>;
  mergeTerms(siteId: string, edit: TermEdit): Promise<DraftRef>;
  suggestValues(siteId: string, collection: string): Promise<FieldValues[]>;
  /** The entries of a collection as choices for a relation field (value = path), by title. Published entries only. */
  relationOptions(siteId: string, collection: string): Promise<Option[]>;
  /** The records of a data file as choices for a ref field; key = the top-level key that holds them ("" = the file). */
  dataRefOptions(siteId: string, file: string, key?: string): Promise<Option[]>;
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
  /** Fediverse accounts signed in on this device (ADR 0054). */
  listFediverse(): Promise<FediverseIdentity[]>;
  /** Registers the app on the server and returns the page to open; then waitFediverseSignIn. */
  startFediverseSignIn(instance: string): Promise<FediverseSignIn>;
  /** Finishes a sign-in whose server needs the pasted code (needsCode). */
  submitFediverseCode(signInId: string, code: string): Promise<void>;
  waitFediverseSignIn(signInId: string): Promise<FediverseIdentity>;
  cancelFediverseSignIn(signInId: string): Promise<void>;
  /** Refused while a site posts as the account. */
  removeFediverse(id: string): Promise<void>;
  /** The site's fediverse settings (.omasiv/fediverse.yml) and a suggestion for turning them on. */
  getFediverseSettings(siteId: string): Promise<FediverseSiteStatus>;
  /** Writes the settings file as one local commit; the key is fixed once on. */
  saveFediverseSettings(
    siteId: string,
    input: FediverseSettingsInput,
  ): Promise<FediverseSiteStatus>;
  disableFediverse(siteId: string): Promise<void>;
  /** The suggested post for a published entry, sized to the server's limit. */
  previewFediversePost(siteId: string, ref: EntryRef): Promise<FediversePreview>;
  /** Posts a published entry and commits the link to it; a retry after a lost response returns the same post. */
  postEntryToFediverse(
    siteId: string,
    ref: EntryRef,
    input: FediversePostInput,
  ): Promise<FediversePost>;
  /** The entry's post, with replies and counts from the server. */
  getEntryFediverse(siteId: string, ref: EntryRef): Promise<EntryFediverse>;
  /** The dev.to account on this device: none or one (ADR 0059). */
  listDevto(): Promise<DevtoIdentity[]>;
  /** Signs in with an API key; dev.to checks it first. */
  addDevto(key: string, name?: string): Promise<DevtoIdentity>;
  removeDevto(id: string): Promise<void>;
  getDevtoSettings(siteId: string): Promise<DevtoSiteStatus>;
  saveDevtoSettings(siteId: string, input: DevtoSettingsInput): Promise<DevtoSiteStatus>;
  disableDevto(siteId: string): Promise<void>;
  /** The article a published entry would post, with warnings. */
  previewDevtoArticle(siteId: string, ref: EntryRef): Promise<DevtoPreview>;
  postEntryToDevto(siteId: string, ref: EntryRef): Promise<DevtoPost>;
  /** Micropub accounts on this device (ADR 0058). */
  listMicropub(): Promise<MicropubIdentity[]>;
  /** Signs in with an endpoint and an access token; the server checks the token first. */
  addMicropub(endpoint: string, token: string): Promise<MicropubIdentity>;
  removeMicropub(id: string): Promise<void>;
  getMicropubSettings(siteId: string): Promise<MicropubSiteStatus>;
  saveMicropubSettings(siteId: string, input: MicropubSettingsInput): Promise<MicropubSiteStatus>;
  disableMicropub(siteId: string): Promise<void>;
  /** The suggested post for a published entry. */
  previewMicropubPost(siteId: string, ref: EntryRef): Promise<MicropubPreview>;
  postEntryToMicropub(
    siteId: string,
    ref: EntryRef,
    input: MicropubPostInput,
  ): Promise<MicropubPost>;
  listStorage(): Promise<StorageIdentity[]>;
  addStorage(req: AddStorageRequest): Promise<StorageIdentity>;
  updateStorage(id: string, update: StorageUpdate): Promise<StorageIdentity>;
  /** Refused while a site is bound to it; the error names the sites. */
  removeStorage(id: string): Promise<void>;
  /** Lists a bucket and writes a small test file with this storage's keys. A failure is the answer (ok false, detail says why). */
  checkStorage(id: string, bucket: string): Promise<LiveCheck>;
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
   * Writes the site's collections to omasiv.yml (created if the site used another config or
   * none) and returns the schema as it now loads. seen is the collections the editor opened with:
   * if they changed since, it rejects with a "stale" conflict. Entry files are never moved.
   */
  saveCollections(
    siteId: string,
    seen: Collection[],
    collections: CollectionEdit[],
  ): Promise<Schema>;
  /** Writes the site's media targets (the first is the default) to omasiv.yml; `seen` is what the editor opened with. */
  saveMediaConfig(siteId: string, seen: Media[], media: Media[]): Promise<Schema>;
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
  /** The files a draft changes and whether it is behind the publish branch. No network. */
  getDraftChanges(siteId: string, draft: DraftRef): Promise<DraftChanges>;
  /** Old drafts, missing descriptions, large and missing images, from the last synced revision. No network. */
  checkHealth(siteId: string): Promise<HealthReport>;
  /** Every link in the entries' bodies: broken internal links and missing headings now (offline), external ones from the last check. */
  checkLinks(siteId: string): Promise<LinkReport>;
  /** Checks external links in the background (the network); does nothing while one runs. */
  startExternalCheck(siteId: string): Promise<void>;
  externalCheckStatus(siteId: string): Promise<ExternalCheckStatus>;
  /** Calls back when a site's external link pass starts, checks a link, or ends. Returns the unsubscribe. */
  onExternalCheckChanged(siteId: string, callback: () => void): () => void;
  /** Stops the running check; what finished is kept. */
  cancelExternalCheck(siteId: string): Promise<void>;
  /** Hides (or shows again) a URL on every entry; kept on this device. */
  ignoreLink(siteId: string, url: string, ignore: boolean): Promise<void>;
  /** Asks one external URL again now. */
  recheckLink(siteId: string, url: string): Promise<Link>;
  /** Replaces one link in the entry's draft body. Refused with a conflict when the line changed. */
  entryImages(siteId: string, ref: EntryRef): Promise<ImageLocation[]>;
  fixImage(siteId: string, fix: ImageFix): Promise<SaveResult>;
  fixLink(siteId: string, fix: LinkFix): Promise<SaveResult>;
  /** The closest archive.org snapshot of an address (a third-party request); rejects when there is none. */
  waybackCopy(url: string): Promise<string>;
  /** The #fragments an entry's headings give, in order. */
  entryHeadings(siteId: string, ref: EntryRef): Promise<string[]>;
  /** What is not on the host yet: drafts with saves ahead of it (or blocked) and publishes waiting for a connection. This device only; no network. */
  listQueue(siteId: string): Promise<QueueStatus>;
  /** How many things wait for the host, for a badge. */
  queueCount(siteId: string): Promise<number>;
  /** Drops a queue item: a waiting publish is forgotten (the draft stays); a draft's unsynced saves are thrown away. Ask the user first. */
  discardQueued(siteId: string, id: string): Promise<void>;
  /** Changes to the published site waiting on this device (ADR 0062), oldest first. No network. */
  listHeld(siteId: string): Promise<HeldChange[]>;
  /** Calls back when a site's waiting changes may have moved (a save, a sync, a push, a discard or a resolve). Returns the unsubscribe. */
  onHeldChanged(siteId: string, callback: () => void): () => void;
  /** Sends every waiting change in one push (one build). Rejects with a tagged conflict when one clashes with the host, or offline. */
  pushHeld(siteId: string): Promise<PushHeldResult>;
  /** Throws away one waiting change by rev, or all with "all". Ask the user first. */
  discardHeld(siteId: string, rev: string): Promise<void>;
  /** Settles a waiting change that clashes with the host: "mine" writes it over the host's version at the next push, "theirs" throws it away. */
  resolveHeld(siteId: string, rev: string, keep: "mine" | "theirs"): Promise<void>;
  /** Tries again now: a blocked or failed publish is made waiting again, then the site syncs. */
  retryQueued(siteId: string, id: string): Promise<SyncResult>;
  /** Settles a draft whose saves are blocked: "theirs" drops the saves on this device; "mine" keeps them on top of the host's version, and the next sync sends them. */
  resolveDraft(siteId: string, name: string, keep: "mine" | "theirs"): Promise<void>;
  /** How this device keeps a site's unsynced saves: "each" sends every save as a commit, "squash" one commit per sync. */
  setSaveHistory(siteId: string, mode: SaveHistory): Promise<void>;
  /** Sets the deployed site's address for the deploy check, on this device; "" goes back to the address in the site's config. */
  setLiveUrl(siteId: string, address: string): Promise<void>;
  /** The rules the entry's fields break as it would be after the edit; nothing is saved. Local; no network. The unique rule counts other entries' drafts. */
  validateEntry(siteId: string, edit: EntryEdit): Promise<FieldIssue[]>;
  /** Tries a pattern rule on a sample with the engine the rule uses (Settings > Collections). */
  testPattern(pattern: string, sample: string): Promise<PatternTest>;
  /** Checks the entries a draft changes for what would be wrong once published: broken links (cached results for external ones), description, relations. No network. */
  checkDraft(siteId: string, draft: DraftRef): Promise<DraftCheck>;
  /** Where the site's live preview is (the site's own generator, run locally). Poll while it is starting. */
  previewStatus(siteId: string): Promise<PreviewStatus>;
  /** Prepares the preview workspace and starts the generator in the background; when something is missing it says what, and calling it again checks again. */
  startPreview(siteId: string): Promise<void>;
  stopPreview(siteId: string): Promise<void>;
  /** Stops the generator and starts it again (it reads some files only at start). Poll previewStatus after. */
  restartPreview(siteId: string): Promise<void>;
  /** Writes the entry as the editor has it, saved or not, into the preview. Saves nothing. Rejects when the preview has not started. */
  updatePreview(siteId: string, edit: EntryEdit): Promise<void>;
  /** The address to show for an entry; rejects unless the preview is ready. */
  previewPage(siteId: string, ref: EntryRef): Promise<PreviewPage>;
  /** Fetches the files the clone left out and rebuilds the preview workspace; returns the new status. */
  getCompleteSite(siteId: string): Promise<PreviewStatus>;
  /** The links in and to an entry, from the last synced revision. No network. */
  entryLinks(siteId: string, ref: EntryRef): Promise<EntryLinks>;
  /** Deploys and checks on a publish-branch commit ("" = the newest synced). GitHub sites. */
  deployStatus(siteId: string, rev?: string): Promise<DeployStatus>;
  /** The site's build marker: a file every publish rewrites, which the live site serves, so the app can see a deploy land on any host. */
  getBuildMarker(siteId: string): Promise<BuildMarker>;
  /** Whether a hosting token is saved and which project the site is linked to (ADR 0052). */
  getDeployHost(siteId: string): Promise<DeployHostInfo>;
  /** Saves a host's API token in the keychain after checking it; "" removes it. account is the host's optional account field. */
  /** Adds a token, or replaces the one that reads the same accounts. */
  saveDeployHostToken(
    host: string,
    token: string,
    account?: string,
    name?: string,
  ): Promise<DeployConnection>;
  /** Removes a saved token; refused while a site reads through it alone. */
  removeDeployConnection(id: string): Promise<void>;
  listDeployHostProjects(host: string): Promise<DeployHostProject[]>;
  linkDeployHost(siteId: string, link: DeployHostLink): Promise<void>;
  unlinkDeployHost(siteId: string): Promise<void>;
  /** Asks the hosting project for the published tip's status and stores it, for Home and the Overview. "" = every site with a hosting project. Resolves to whether any site was checked. */
  refreshDeployStatus(siteId: string): Promise<boolean>;
  /** Calls back when the core's watcher has read a site's deploy status and history again (while the window is shown). "" = every site. Returns the unsubscribe. */
  onDeploysChanged(siteId: string, callback: () => void): () => void;
  /** The newest builds of the site's linked hosting project, whoever started them. */
  getDeployHistory(siteId: string): Promise<DeployHistory>;
  /** The tail of a deployment's build log. */
  deployLog(siteId: string, deploymentId: string): Promise<DeployLog>;
  /** Turns the marker on (committing the file) or off (removing it). */
  saveBuildMarker(siteId: string, on: boolean): Promise<BuildMarker>;
  /** Forgets the site on this device (settings and local copy). Nothing on the host changes. */
  removeSite(siteId: string): Promise<void>;
  /** Debug builds: forgets every site, account, identity and local-only store on this device. The data is deleted at the next launch, so the running app keeps its state until then. */
  resetLocalData(): Promise<void>;
  getLibrary(): Promise<LibraryStatus>;
  /** Clones repoUrl as the library, replacing any library set up before. */
  setLibrary(repoUrl: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  /** Starts a library on this device with no repository (status.repoUrl is ""); saves are local until attachLibrary. */
  createLibrary(): Promise<LibraryStatus>;
  /** Connects a device-only library to a repository and sends its items there. branch "" = the repository's default. Rejects when that repository already holds different content at the same paths. */
  attachLibrary(repoUrl: string, branch: string, accountId?: string): Promise<LibraryStatus>;
  /** Disconnects the library from its repository; every item stays on this device and the library is device-only again. Rejects when there is no repository, or offline while files are still on the server. */
  unlinkLibrary(): Promise<LibraryStatus>;
  removeLibrary(): Promise<void>;
  /** The Reader's own repository (subscriptions), set up like the library: device-only first, a host later. */
  getReaderRepo(): Promise<ReaderRepoStatus>;
  createReaderRepo(): Promise<ReaderRepoStatus>;
  setReaderRepo(repoUrl: string, branch: string, accountId?: string): Promise<ReaderRepoStatus>;
  attachReaderRepo(repoUrl: string, branch: string, accountId?: string): Promise<ReaderRepoStatus>;
  unlinkReaderRepo(): Promise<ReaderRepoStatus>;
  removeReaderRepo(): Promise<void>;
  syncReaderRepo(): Promise<ReaderRepoStatus>;
  /** The subscriptions (in the Reader repository's OPML) with unread counts and last errors. Empty when nothing is followed. */
  listFeedSources(): Promise<Subscription[]>;
  /** What can be followed at an address: a feed, a page's feeds, "@handle" (Bluesky) or an at:// publication. Rejects with "no feed found at that address". Subscribes to nothing. */
  discoverFeeds(input: string): Promise<FeedCandidate[]>;
  /** A Hacker News story and its whole discussion, from Algolia's API in one request. Read-only. Offline it rejects as offline. */
  getHNThread(id: number): Promise<HNThread>;
  /** Fetches a page and extracts its main content to read in the app. Saves nothing. Offline it rejects as offline. */
  readArticle(url: string): Promise<ReadableArticle>;
  /** Fetches the feed first (a non-feed is refused), then follows it; starts the Reader repository on this device if there is none. */
  subscribe(input: SubscribeInput): Promise<Subscription>;
  unsubscribe(sourceId: string): Promise<void>;
  /** Renames and moves to a folder ("" = none). */
  updateSubscription(sourceId: string, title: string, folder: string): Promise<void>;
  /** The subscriptions as OPML. */
  exportSubscriptions(): Promise<string>;
  /** Adds an OPML file's feeds that are not followed yet, without fetching; returns how many. */
  importSubscriptions(opml: string): Promise<number>;
  /** Explore: the curated lists. Nothing is fetched. */
  listExploreSources(): Promise<ExploreSource[]>;
  /** Opens a list; `refresh` skips the cache. Offline with a cached copy says `stale`. */
  getExploreSource(id: string, refresh?: boolean): Promise<ExploreList>;
  /** A page of Standard.site publications open to discovery ("" = the first). */
  exploreDirectory(cursor?: string): Promise<ExplorePage>;
  /** Follows several feeds at once without fetching them; returns how many were new. `folder` "" keeps each one's own. */
  followFeeds(items: SubscribeInput[], folder: string): Promise<number>;
  /** Fetches the named subscriptions, or all when none are named. A failing feed never stops the others. */
  refreshFeeds(sourceIds?: string[]): Promise<FeedRefresh[]>;
  /** The sync cadence for the core's feed watcher: every everyMs milliseconds while the window is shown, or never when auto is false (manual). */
  setFeedCadence(everyMs: number, auto: boolean): Promise<void>;
  /** Calls back when the core's feed watcher brought new posts or left a feed in error. Returns the unsubscribe. */
  onFeedsChanged(callback: () => void): () => void;
  /** Newest first. */
  listFeedItems(query?: FeedItemQuery): Promise<FeedItem[]>;
  /** One post with its body; does not mark it read. */
  getFeedItem(sourceId: string, itemId: string): Promise<FeedItemDetail>;
  markFeedItem(sourceId: string, itemId: string, read: boolean): Promise<void>;
  /** Whether a post can be liked and replied to, and whether this device liked it. Never throws for "not possible": see `reason`. */
  getReactions(sourceId: string, itemId: string): Promise<ReactionState>;
  /** Likes or unlikes a post as an atproto account ("" = the only one). */
  likeFeedItem(
    sourceId: string,
    itemId: string,
    identityId: string,
    like: boolean,
  ): Promise<ReactionState>;
  /** Replies to a post as an atproto account ("" = the only one); up to 300 characters. */
  replyToFeedItem(
    sourceId: string,
    itemId: string,
    identityId: string,
    text: string,
  ): Promise<ReplyResult>;
  /** Marks several posts read or unread at once. */
  markFeedItems(items: { sourceId: string; itemId: string }[], read: boolean): Promise<void>;
  /** Marks read every post published before `before` (RFC 3339) in a subscription, a folder, or (both empty) everywhere. */
  markFeedsReadBefore(sourceId: string, folder: string, before: string): Promise<void>;
  /** Changes a subscription's options (kept in the OPML, shared by every device). */
  setFeedOptions(sourceId: string, options: FeedOptions): Promise<void>;
  /** The cleanup plans waiting in the inbox, oldest first. */
  listCleanupPlans(): Promise<CleanupPlanSummary[]>;
  /** A plan with every entry rechecked against the current feeds. */
  getCleanupPlan(id: string): Promise<CleanupPlanView>;
  /** Applies the named entries (rechecked); the plan is deleted once every entry is handled. */
  applyCleanupPlan(id: string, sourceIds: string[]): Promise<CleanupResult>;
  /** Deletes a plan without applying it. */
  discardCleanupPlan(id: string): Promise<void>;
  /** The mute filters; none set is empty lists and 0. */
  getReaderFilters(): Promise<ReaderFilters>;
  /** Writes the mute filters to the Reader repository (one commit). */
  saveReaderFilters(filters: ReaderFilters): Promise<void>;
  /** Marks everything read in a subscription, a folder, or (both empty) everywhere. */
  markFeedsRead(sourceId: string, folder: string): Promise<void>;
  syncLibrary(): Promise<LibraryStatus>;
  getLibrarySyncState(): Promise<LibrarySyncState>;
  resolveLibraryFiles(
    expectedRevision: string,
    choices: LibraryFileChoice[],
  ): Promise<LibrarySyncState>;
  /** Saves a link (fetching a copy when it can); a link already saved gets the note and highlights added. */
  saveItem(input: SaveItemInput): Promise<SavedItem>;
  /** Newest first. Rejects with "no library set up" (isNoLibrary) when there is none. */
  listSaved(): Promise<SavedItemSummary[]>;
  getSaved(id: string): Promise<SavedItem>;
  updateSaved(id: string, edit: SavedItemEdit): Promise<SavedItem>;
  refetchCopy(id: string): Promise<SavedItem>;
  deleteSaved(id: string): Promise<void>;
  listNotes(): Promise<NoteList>;
  getNote(id: string): Promise<LibraryNote>;
  createNote(input: NoteCreate): Promise<LibraryNote>;
  updateNote(id: string, expectedRevision: string, edit: NoteEdit): Promise<LibraryNote>;
  deleteNote(id: string, expectedRevision: string): Promise<void>;
  /** Mind maps. Writes reject with a "changed elsewhere" error (isMapStale) when expectedRevision is out of date. */
  listMaps(): Promise<MapList>;
  getMap(id: string): Promise<MapView>;
  createMap(input: MapCreate): Promise<MapView>;
  deleteMap(id: string, expectedRevision: string): Promise<void>;
  /** Rebuilds the map's discovered layer from its scope and the Library. The revision does not change. */
  refreshMap(id: string): Promise<MapView>;
  /**
   * Renders the map as SVG and Mermaid and stores both under maps/<id>/renders in one local
   * commit. Nothing is committed when they are unchanged; the revision never changes.
   */
  exportMap(id: string): Promise<MapExport>;
  /** The same renders as exportMap, written nowhere (files is empty): for Save as. */
  renderMap(id: string): Promise<MapExport>;
  editMap(id: string, expectedRevision: string, ops: MapOp[]): Promise<MapView>;
  saveMapLayout(id: string, expectedRevision: string, layout: MapLayout): Promise<MapView>;
  updateMapScope(id: string, expectedRevision: string, scope: MapScope): Promise<MapView>;
  getScratchpad(): Promise<LibraryNote>;
  saveScratchpad(expectedRevision: string, body: string): Promise<LibraryNote>;
  extractScratchpad(input: ScratchpadExtract): Promise<ScratchpadExtraction>;
  tryExtractScratchpad(input: ScratchpadExtract): Promise<ScratchpadExtractionAttempt>;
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
  /** The site's Bluesky settings (ADR 0055); independent of Standard.site. */
  getBlueskySettings(siteId: string): Promise<BlueskySiteStatus>;
  /** One commit on the publish branch; the frontmatter key is fixed once on. */
  saveBlueskySettings(siteId: string, input: BlueskySettingsInput): Promise<BlueskySiteStatus>;
  disableBluesky(siteId: string): Promise<void>;
  /** Whether the entry can be posted to Bluesky, or has been. No network. */
  getEntryBluesky(siteId: string, ref: EntryRef): Promise<EntryBluesky>;
  /** Where an entry goes and where it has gone, for every cross-post destination (no network). */
  getEntryCrosspost(siteId: string, ref: EntryRef): Promise<EntryCrosspost>;
  /**
   * Forgets the entry's post on one destination: its link comes out of the frontmatter (held
   * with the other publish-branch writes). The post itself is not touched.
   */
  unlinkCrosspost(siteId: string, ref: EntryRef, dest: string): Promise<void>;
  /** What publishing the draft would cross-post, built from the draft as saved (no network). */
  previewCrosspost(siteId: string, draft: DraftRef): Promise<CrossPreview[]>;
  /** A text counted the way a destination counts it, for an edited post (no network). */
  countCrosspostText(dest: string, text: string): Promise<CrossCount>;
  /** What sending these entries' cross-posts would do; nothing is sent (no network). */
  planCrosspost(siteId: string, refs: EntryRef[], dests?: string[]): Promise<BulkPlan>;
  prepareSiteCopy(request: SiteCopyPrepareRequest): Promise<SiteCopyPlan>;
  reviewSiteCopy(request: SiteCopyReviewRequest): Promise<SiteCopyReview>;
  createSiteCopy(request: SiteCopyCreateRequest): Promise<SiteCopyResult>;
  getSiteCopyOperation(operationId: string): Promise<SiteCopyResult>;
  /** What sending one destination everything it never got would do; nothing is sent. */
  planCatchUp(siteId: string, dest: string): Promise<BulkPlan>;
  /** Every entry's destinations in a collection, by path, with the Outbox's word on each (no network). */
  listCrosspostStatus(siteId: string, collection: string): Promise<Record<string, CrossDest[]>>;
  /** Adds posts to the Outbox and starts sending them, paced. */
  enqueueCrosspost(siteId: string, items: OutboxItem[]): Promise<OutboxState>;
  getOutbox(siteId: string): Promise<OutboxState>;
  /** Calls back when a site's Outbox changes (a job queued, a send's state, or the run starting or ending). Returns the unsubscribe. */
  onOutboxChanged(siteId: string, callback: () => void): () => void;
  /** Stops after the post in flight; nothing half-sent. */
  stopOutbox(siteId: string): Promise<OutboxState>;
  resumeOutbox(siteId: string): Promise<OutboxState>;
  /** Sends failed or signed-out jobs again: the given ids, or every failed one. */
  retryOutbox(siteId: string, ids?: string[]): Promise<OutboxState>;
  /** Drops the finished jobs. */
  clearOutbox(siteId: string): Promise<OutboxState>;
  discardOutboxJob(siteId: string, id: string): Promise<OutboxState>;
  /** The post a template makes for a collection's latest entry, before anything is saved (no network). */
  previewPostTemplate(siteId: string, input: PostTemplateInput): Promise<PostTemplatePreview>;
  previewBlueskyPost(siteId: string, ref: EntryRef): Promise<BlueskyPreview>;
  /** Posts once, for a published entry with a document record. */
  postToBluesky(
    siteId: string,
    ref: EntryRef,
    /** images: attach the body's images (in place of the card; linkCard then adds the link to the text). */
    post: { text: string; linkCard: boolean; images?: boolean },
  ): Promise<BlueskyPost>;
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
  pdfThumbnail?(siteId: string, target: string, name: string, revision: string): Promise<MediaData>;
  getMedia(siteId: string, ref: EntryRef, src: string): Promise<MediaData>;
  /** Adds an image from the Media library: repository storage commits it straight to the publish branch, object storage uploads it. */
  uploadMedia(siteId: string, upload: MediaFileUpload): Promise<MediaRef>;
  /** Removes files from the site's repository media folders (one commit on the publish branch). Entries that use them are not changed. */
  deleteMedia(siteId: string, paths: string[]): Promise<void>;
  /** Deletes objects from a media target in object storage. Permanent: a bucket keeps no history. Keys must sit inside the target's folder. */
  deleteStorageMedia(siteId: string, target: string, keys: string[]): Promise<void>;
  /** Applies an edit in memory and returns the result with its size beside the original's. Nothing is saved. */
  previewImageEdit(siteId: string, edit: ImageEdit): Promise<ImagePreview>;
  /** Edits a picture that is not stored yet (base64 bytes of a file about to be uploaded). Nothing is saved. */
  previewImageData(data: string, edit: ImageEditOps): Promise<ImagePreview>;
  /** Applies an edit and saves the result next to the original (which is kept), straight to the publish branch. */
  saveImageEdit(siteId: string, edit: ImageEdit): Promise<MediaRef>;
  /** Saves the edited copy, then starts a draft for each published entry using the original that points it at the copy. */
  convertImage(siteId: string, edit: ImageEdit): Promise<ConvertResult>;
  /** Overwrites a repository media file in place, keeping its path; it must be the same kind of image. */
  replaceMedia(siteId: string, replace: MediaReplace): Promise<MediaRef>;
  /** The site's media targets, the default first; empty when it has none. */
  listMedia(siteId: string, query: MediaQuery): Promise<MediaPage>;
  saveMediaMetadata(siteId: string, edit: MediaMetadataEdit): Promise<DraftRef>;
  mediaStatus(siteId: string): Promise<MediaTarget[]>;
  /**
   * Chooses the storage identity for an S3 media target on this device; "" unbinds.
   * Uploads to an unbound target reject with a tag read by unboundMediaOf.
   */
  bindStorage(siteId: string, media: string, storageId: string): Promise<void>;
}
