import { ExportSaver } from "../../bindings/github.com/omasiv/app/desktop/platform";
import { ImageFix as BoundImageFix } from "../../bindings/github.com/omasiv/app/core/api";
import { MapOp as BoundMapOp } from "../../bindings/github.com/omasiv/app/core/api";
import {
  EdgeKind as BoundEdgeKind,
  NodeType as BoundNodeType,
} from "../../bindings/github.com/omasiv/app/core/maps";
import type { MapEdgeKind, MapNodeType, MapOp, MapView } from "@omasiv/bridge";
import type { MapView as BoundMapView } from "../../bindings/github.com/omasiv/app/core/api";
import {
  ActivityQuery as BoundActivityQuery,
  SearchQuery as BoundSearchQuery,
} from "../../bindings/github.com/omasiv/app/core/api";
import type { SearchHit } from "@omasiv/bridge";
import { AddSiteRequest as BoundAddSiteRequest } from "../../bindings/github.com/omasiv/app/core/api";
import type { CloneProgress } from "@omasiv/bridge";
import { TermEdit as BoundTermEdit } from "../../bindings/github.com/omasiv/app/core/api";
import type { BulkPlan, CrossDest, OutboxJobState, OutboxState } from "@omasiv/bridge";
import { OutboxItem as BoundOutboxItem } from "../../bindings/github.com/omasiv/app/core/api";
import {
  SiteCopyCreateRequest as BoundSiteCopyCreateRequest,
  SiteCopyPrepareRequest as BoundSiteCopyPrepareRequest,
  SiteCopyReviewRequest as BoundSiteCopyReviewRequest,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  SiteCopyCreateRequest,
  SiteCopyPlan,
  SiteCopyPrepareRequest,
  SiteCopyResult,
  SiteCopyReview,
  SiteCopyReviewRequest,
} from "@omasiv/bridge";
import type {
  DraftRef,
  DraftSummary,
  FileChange,
  HealthIssue,
  Entry,
  EntryEdit,
  EntryRef,
  EntrySummary,
  Account,
  AtprotoIdentity,
  AtprotoOutcome,
  CrossOutcome,
  AtprotoState,
  AtprotoSettings,
  AtprotoSiteStatus,
  AuthKind,
  Bridge,
  StorageIdentity,
  Collection,
  HostKind,
  Field,
  FieldType,
  Format,
  Schema,
  SchemaSource,
  SiteSummary,
  FeedKind,
  FeedStatus,
  EntryFediverse,
  FediverseIdentity,
  FediverseSettings,
  FediverseSiteStatus,
  DeployConnection,
  DevtoIdentity,
  DevtoSettings,
  DevtoSiteStatus,
  MicropubIdentity,
  MicropubSettings,
  MicropubSiteStatus,
  BlueskySettings,
  BlueskySiteStatus,
  CheckState,
  DeployStatus,
  FileFormat,
  SEOPart,
  SEOPartState,
  SEOStatus,
  CopyState,
  FeedItem,
  Subscription,
  SubscriptionKind,
  HNComment,
  HNThread,
  ReactionState,
  LibraryStatus,
  SavedItem,
  SavedItemSummary,
  Link,
  PreviewStatus,
  PreviewState,
  PreviewLimit,
  DraftIssue,
  FieldIssue,
  SaveHistory,
  QueueItem,
  ScratchpadExtractionAttempt,
} from "@omasiv/bridge";
import {
  FileEdit as BoundFileEdit,
  SEOEdit as BoundSEOEdit,
  type SEOStatus as BoundSEOStatus,
} from "../../bindings/github.com/omasiv/app/core/api";
import type { Part as BoundSEOPart } from "../../bindings/github.com/omasiv/app/core/feed";
import { Browser, Dialogs, Events, Window } from "@wailsio/runtime";
import { Page as UpdatesPage } from "../../bindings/github.com/omasiv/app/desktop/updates";
import type { Status as BoundUpdateStatus } from "../../bindings/github.com/omasiv/app/desktop/updates";
import type { UpdateStatus } from "@omasiv/bridge";
import { Page as NotifyPage } from "../../bindings/github.com/omasiv/app/desktop/notify";
import { Page as CapturePage } from "../../bindings/github.com/omasiv/app/desktop/capture";
import { Page as ImageEditorPage } from "../../bindings/github.com/omasiv/app/desktop/imageeditor";
import type { EditorPayload, EditorResult } from "@omasiv/bridge";
import type { NotificationKind, NotificationOutcome, NotificationStatus } from "@omasiv/bridge";
import { Service } from "../../bindings/github.com/omasiv/app/core/api";
import { MoveEntry as BoundMoveEntry } from "../../bindings/github.com/omasiv/app/core/api";
import {
  FeedEdit as BoundFeedEdit,
  type FeedStatus as BoundFeedStatus,
} from "../../bindings/github.com/omasiv/app/core/api";
import { Edit as BoundMediaEdit } from "../../bindings/github.com/omasiv/app/core/media";
import {
  CollectionsEdit as BoundCollectionsEdit,
  MediaConfigEdit as BoundMediaConfigEdit,
  MediaUpload as BoundMediaUpload,
  MediaFileUpload as BoundMediaFileUpload,
  MediaReplace as BoundMediaReplace,
  ImageEdit as BoundImageEdit,
  MediaQuery as BoundMediaQuery,
  MediaMetadataEdit as BoundMediaMetadataEdit,
  MediaMetadata as BoundMediaMetadata,
} from "../../bindings/github.com/omasiv/app/core/api";
import type { PreviewStatus as BoundPreviewStatus } from "../../bindings/github.com/omasiv/app/core/api";
import {
  LinkFix as BoundLinkFix,
  type Link as BoundLink,
} from "../../bindings/github.com/omasiv/app/core/api";
import {
  DeployHostLink as BoundDeployHostLink,
  DeployConnection as BoundDeployConn,
  DraftRef as BoundDraftRefModel,
  EntryEdit as BoundEntryEdit,
  EntryRef as BoundEntryRef,
  PostTemplateInput as BoundPostTemplateInput,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  DraftRef as BoundDraftRef,
  DraftSummary as BoundDraftSummary,
  Entry as BoundEntry,
  EntrySummary as BoundEntrySummary,
} from "../../bindings/github.com/omasiv/app/core/api";
import {
  AddStorageRequest as BoundAddStorage,
  StorageUpdate as BoundStorageUpdate,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  AtprotoIdentity as BoundAtproto,
  AtprotoSiteStatus as BoundAtprotoStatus,
} from "../../bindings/github.com/omasiv/app/core/api";
import type { Atproto as BoundAtprotoSettings } from "../../bindings/github.com/omasiv/app/core/schema";
import {
  BlueskySettingsInput as BoundBlueskyInput,
  FediverseSettingsInput as BoundFediverseInput,
  DevtoSettingsInput as BoundDevtoInput,
  DevtoIdentity as BoundDevto,
  DevtoSiteStatus as BoundDevtoStatus,
  MicropubSettingsInput as BoundMicropubInput,
  MicropubPostInput as BoundMicropubPostInput,
  MicropubIdentity as BoundMicropub,
  MicropubSiteStatus as BoundMicropubStatus,
  FediversePostInput as BoundFediversePostInput,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  BlueskySiteStatus as BoundBlueskyStatus,
  EntryFediverse as BoundEntryFediverse,
  FediverseIdentity as BoundFediverse,
  FediverseSiteStatus as BoundFediverseStatus,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  Bluesky as BoundBlueskySettings,
  Fediverse as BoundFediverseSettings,
  Devto as BoundDevtoSettings,
  Micropub as BoundMicropubSettings,
} from "../../bindings/github.com/omasiv/app/core/schema";
import type { StorageIdentity as BoundStorage } from "../../bindings/github.com/omasiv/app/core/api";
import {
  AccountUpdate as BoundAccountUpdate,
  AddAccountRequest as BoundAddAccount,
  StartSignInRequest as BoundStartSignIn,
} from "../../bindings/github.com/omasiv/app/core/api";
import {
  FeedItemQuery as BoundFeedItemQuery,
  FeedItemRef as BoundFeedItemRef,
  SubscribeInput as BoundSubscribeInput,
  SaveItemInput as BoundSaveItemInput,
  SavedItemEdit as BoundSavedItemEdit,
  LibraryFileChoice as BoundLibraryFileChoice,
  NoteCreate as BoundNoteCreate,
  NoteEdit as BoundNoteEdit,
  ScratchpadExtract as BoundScratchpadExtract,
  Highlight as BoundHighlight,
  QuoteInput as BoundQuoteInput,
  FeedOptions as BoundFeedOptions,
  ReaderFilters as BoundReaderFilters,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  FeedItem as BoundFeedItem,
  FeedSource as BoundFeedSource,
  LibraryStatus as BoundLibrary,
  SavedItem as BoundSavedItem,
  SavedItemSummary as BoundSavedSummary,
} from "../../bindings/github.com/omasiv/app/core/api";
import type {
  Account as BoundAccount,
  SiteSummary as BoundSite,
} from "../../bindings/github.com/omasiv/app/core/api";
import type { Kind as BoundKind } from "../../bindings/github.com/omasiv/app/core/hosts";
import type {
  Collection as BoundCollection,
  Field as BoundField,
  Schema as BoundSchema,
} from "../../bindings/github.com/omasiv/app/core/schema";

// Copy to plain objects so ui/* never sees Wails-generated classes. Optional
// properties that are empty are left out, as the bridge types describe.
const toSite = (s: BoundSite): SiteSummary => ({
  id: s.id,
  name: s.name,
  ...(s.icon ? { icon: s.icon } : {}),
  host: s.host,
  repoUrl: s.repoUrl,
  branch: s.branch,
  lastSync: s.lastSync,
  ...(s.accountId ? { accountId: s.accountId } : {}),
  ...(s.held ? { held: s.held } : {}),
  ...(s.atprotoDid ? { atprotoDid: s.atprotoDid } : {}),
  ...(s.fediverseAcct ? { fediverseAcct: s.fediverseAcct } : {}),
  ...(s.micropubEndpoint ? { micropubEndpoint: s.micropubEndpoint } : {}),
  ...(s.devtoOn ? { devtoOn: true } : {}),
  ...(s.devtoAccount ? { devtoAccount: s.devtoAccount } : {}),
  ...(s.blueskyDid ? { blueskyDid: s.blueskyDid } : {}),
  ...(s.root ? { root: s.root } : {}),
  ...(s.liveUrl ? { liveUrl: s.liveUrl } : {}),
  ...(s.kind === "local" ? { kind: "local" as const } : {}),
  ...(s.folder ? { folder: s.folder } : {}),
  ...(s.repoDir ? { repoDir: s.repoDir } : {}),
  ...(s.signCommits ? { signCommits: true } : {}),
  ...(s.unavailable ? { unavailable: s.unavailable } : {}),
  saveHistory: (s.saveHistory === "squash" ? "squash" : "each") as SaveHistory,
  ...(s.storageBindings && Object.keys(s.storageBindings).length
    ? { storageBindings: { ...s.storageBindings } as Record<string, string> }
    : {}),
});

type BoundHNComment = {
  id: number;
  author: string;
  text: string;
  at: unknown;
  removed?: boolean;
  replies: BoundHNComment[] | null;
};
const toHNComment = (c: BoundHNComment): HNComment => ({
  id: c.id,
  author: c.author,
  text: c.text,
  at: String(c.at ?? ""),
  ...(c.removed ? { removed: true } : {}),
  replies: (c.replies ?? []).map(toHNComment),
});
const toHNThread = (t: {
  id: number;
  title: string;
  url: string;
  author: string;
  points: number;
  comments: number;
  at: unknown;
  text: string;
  link: string;
  trimmed?: boolean;
  replies: BoundHNComment[] | null;
}): HNThread => ({
  id: t.id,
  title: t.title,
  url: t.url,
  author: t.author,
  points: t.points,
  comments: t.comments,
  at: String(t.at ?? ""),
  text: t.text,
  link: t.link,
  ...(t.trimmed ? { trimmed: true } : {}),
  replies: (t.replies ?? []).map(toHNComment),
});

const toSubscription = (x: BoundFeedSource): Subscription => ({
  id: x.id,
  kind: x.kind as SubscriptionKind,
  url: x.url,
  title: x.title,
  siteUrl: x.siteURL,
  folder: x.folder,
  unread: x.unread,
  lastFetch: isZeroTime(x.lastFetch) ? "" : String(x.lastFetch),
  error: x.error,
  errorStatus: x.errorStatus,
  lastPost: isZeroTime(x.lastPost) ? "" : String(x.lastPost),
  options: {
    paused: !!x.options?.paused,
    everyMinutes: x.options?.everyMinutes ?? 0,
    readable: !!x.options?.readable,
  },
});
const toFeedItem = (x: BoundFeedItem): FeedItem => ({
  id: x.id,
  sourceId: x.sourceID,
  sourceTitle: x.sourceTitle,
  title: x.title,
  url: x.url,
  author: x.author,
  published: isZeroTime(x.published) ? "" : String(x.published),
  summary: x.summary,
  read: x.read,
  words: x.words ?? 0,
  points: x.points ?? 0,
  image: x.image ?? "",
  comments: x.comments ?? "",
  tags: x.tags ?? [],
  votes: x.votes ?? 0,
  replies: x.replies ?? 0,
  ...(x.enclosure
    ? {
        enclosure: {
          url: x.enclosure.url,
          type: x.enclosure.type,
          bytes: x.enclosure.bytes ?? 0,
          seconds: x.enclosure.seconds ?? 0,
          image: x.enclosure.image ?? "",
        },
      }
    : {}),
});
const isZeroTime = (t: unknown) => !t || String(t).startsWith("0001-");

const toLibrary = (l: BoundLibrary): LibraryStatus => ({
  set: l.set,
  repoUrl: l.repoURL,
  branch: l.branch,
  accountId: l.accountID,
  lastSync: String(l.lastSync),
});
const toNoteSummary = (x: {
  id: string;
  title: string;
  revision: string;
  tags: string[];
  created: string;
  updated: string;
}) => ({
  id: x.id,
  title: x.title,
  revision: x.revision,
  tags: x.tags ?? [],
  created: String(x.created),
  updated: String(x.updated),
});
const toLibraryNote = (x: {
  id: string;
  title: string;
  revision: string;
  tags: string[];
  created: string;
  updated: string;
  body: string;
}) => ({ ...toNoteSummary(x), body: x.body });
// The core's node types and edge kinds are generated enums; the bridge uses string unions with the same values.
const toBoundMapOp = (o: MapOp): BoundMapOp =>
  new BoundMapOp({
    ...o,
    node: o.node ? { ...o.node, type: o.node.type as BoundNodeType } : o.node,
    edge: o.edge ? { ...o.edge, kind: o.edge.kind as BoundEdgeKind } : o.edge,
  });
const toMapView = (x: BoundMapView): MapView => ({
  ...x,
  graph: {
    ...x.graph,
    nodes: x.graph.nodes.map((n) => ({ ...n, type: n.type as MapNodeType })),
    edges: x.graph.edges.map((e) => ({ ...e, kind: e.kind as MapEdgeKind })),
    excluded: x.graph.excluded.map((e) => ({ ...e, kind: e.kind as MapEdgeKind })),
  },
});
const toSavedSummary = (x: BoundSavedSummary): SavedItemSummary => ({
  id: x.id,
  url: x.url,
  title: x.title,
  site: x.site,
  discussion: x.discussion,
  note: x.note,
  saved: String(x.saved),
  copy: x.copy as CopyState,
  highlights: x.highlights,
});
const toSaved = (x: BoundSavedItem): SavedItem => ({
  ...toSavedSummary(x),
  copyError: x.copyError,
  copyText: x.copyText,
  highlightList: (x.highlightList ?? []).map((h) => ({
    text: h.text,
    added: String(h.added),
    ...(h.note ? { note: h.note } : {}),
  })),
});

const toAtproto = (x: BoundAtproto): AtprotoIdentity => ({
  id: x.id,
  handle: x.handle,
  did: x.did,
  pds: x.pds,
  createdAt: String(x.createdAt),
  canReact: x.canReact,
});

const toFediverse = (x: BoundFediverse): FediverseIdentity => ({
  id: x.id,
  instance: x.instance,
  acct: x.acct,
  accountId: x.accountId,
  displayName: x.displayName,
  avatar: x.avatar,
  createdAt: String(x.createdAt),
  ...(x.signedOut ? { signedOut: true } : {}),
});
/** A collection's cross-post mode: asked for on each publish, posted on publish, or off. */
const toPostMode = (m?: string) => (m === "explicit" || m === "auto" ? m : ("off" as const));
const toFediverseSettings = (f: BoundFediverseSettings): FediverseSettings => ({
  acct: f.acct,
  instance: f.instance,
  url: f.url,
  key: f.key,
  collections: Object.fromEntries(
    Object.entries(f.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        template: c?.template ?? "",
        visibility: c?.visibility === "unlisted" ? "unlisted" : "public",
      },
    ]),
  ),
});
const toFediverseStatus = (s: BoundFediverseStatus): FediverseSiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toFediverseSettings(s.settings) } : {}),
  suggestion: toFediverseSettings(s.suggestion),
  ...(s.identity ? { identity: toFediverse(s.identity) } : {}),
  ...(s.problem ? { problem: s.problem } : {}),
});
const toDeployConn = (c: BoundDeployConn): DeployConnection => ({
  id: c.id,
  host: c.host,
  label: c.label,
  accounts: (c.accounts ?? []).map((a) => ({ id: a.id, name: a.name })),
  createdAt: String(c.createdAt),
});
const toDevto = (x: BoundDevto): DevtoIdentity => ({
  id: x.id,
  username: x.username,
  label: x.label,
  createdAt: String(x.createdAt),
  ...(x.signedOut ? { signedOut: true } : {}),
});
const toDevtoSettings = (d: BoundDevtoSettings): DevtoSettings => ({
  ...(d.account ? { account: d.account } : {}),
  url: d.url,
  key: d.key,
  collections: Object.fromEntries(
    Object.entries(d.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        publish: !!c?.publish,
        tags: !!c?.tags,
        cover: !!c?.cover,
      },
    ]),
  ),
});
const toDevtoStatus = (s: BoundDevtoStatus): DevtoSiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toDevtoSettings(s.settings) } : {}),
  suggestion: toDevtoSettings(s.suggestion),
  ...(s.identity ? { identity: toDevto(s.identity) } : {}),
  identities: (s.identities ?? []).map(toDevto),
  ...(s.problem ? { problem: s.problem } : {}),
});
const toMicropub = (x: BoundMicropub): MicropubIdentity => ({
  id: x.id,
  endpoint: x.endpoint,
  label: x.label,
  createdAt: String(x.createdAt),
  ...(x.signedOut ? { signedOut: true } : {}),
});
const toMicropubSettings = (m: BoundMicropubSettings): MicropubSettings => ({
  endpoint: m.endpoint,
  url: m.url,
  key: m.key,
  collections: Object.fromEntries(
    Object.entries(m.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        template: c?.template ?? "",
        title: !!c?.title,
        tags: !!c?.tags,
      },
    ]),
  ),
});
const toMicropubStatus = (s: BoundMicropubStatus): MicropubSiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toMicropubSettings(s.settings) } : {}),
  suggestion: toMicropubSettings(s.suggestion),
  ...(s.identity ? { identity: toMicropub(s.identity) } : {}),
  ...(s.problem ? { problem: s.problem } : {}),
});
const toBlueskySettings = (b: BoundBlueskySettings): BlueskySettings => ({
  did: b.did,
  url: b.url,
  key: b.key,
  collections: Object.fromEntries(
    Object.entries(b.collections ?? {}).map(([k, c]) => [
      k,
      {
        post: toPostMode(c?.post),
        url: c?.url ?? "",
        template: c?.template ?? "",
        linkCard: !!c?.linkCard,
      },
    ]),
  ),
});
const toBlueskyStatus = (s: BoundBlueskyStatus): BlueskySiteStatus => ({
  on: s.on,
  ...(s.settings ? { settings: toBlueskySettings(s.settings) } : {}),
  suggestion: toBlueskySettings(s.suggestion),
  ...(s.identity ? { identity: toAtproto(s.identity) } : {}),
  ...(s.problem ? { problem: s.problem } : {}),
});
const toEntryFediverse = (r: BoundEntryFediverse): EntryFediverse => ({
  state: r.state as EntryFediverse["state"],
  ...(r.post ? { post: { url: r.post.url, id: r.post.id, instance: r.post.instance } } : {}),
  counts: { replies: r.counts.replies, favourites: r.counts.favourites, boosts: r.counts.boosts },
  replies: (r.replies ?? []).map((x) => ({
    id: x.id,
    url: x.url,
    authorAcct: x.authorAcct,
    authorName: x.authorName,
    avatar: x.avatar,
    html: x.html,
    at: String(x.at),
  })),
  ...(r.linkPending ? { linkPending: true } : {}),
  ...(r.elsewhere ? { elsewhere: true } : {}),
  ...(r.gone ? { gone: true } : {}),
  ...(r.error ? { error: r.error } : {}),
});

const toOutcome = (o: { state: string; uri?: string; detail?: string }): AtprotoOutcome => ({
  state: o.state as AtprotoState,
  ...(o.uri ? { uri: o.uri } : {}),
  ...(o.detail ? { detail: o.detail } : {}),
});

const toCrossOutcome = (o: {
  dest: string;
  state: string;
  url?: string;
  detail?: string;
}): CrossOutcome => ({
  dest: o.dest,
  state: o.state === "posted" || o.state === "signedout" ? o.state : "failed",
  ...(o.url ? { url: o.url } : {}),
  ...(o.detail ? { detail: o.detail } : {}),
});

const toReactions = (r: {
  available: boolean;
  reason: string;
  liked: boolean;
  canReact: boolean;
  identities: BoundAtproto[] | null;
}): ReactionState => ({
  available: r.available,
  reason: r.reason,
  liked: r.liked,
  canReact: r.canReact,
  identities: (r.identities ?? []).map(toAtproto),
});
const toAtprotoSettings = (a: BoundAtprotoSettings): AtprotoSettings => ({
  did: a.did,
  publication: a.publication,
  url: a.url,
  key: a.key,
  wellKnown: a.wellKnown,
  collections: Object.fromEntries(
    Object.entries(a.collections ?? {}).map(([k, c]) => [
      k,
      { publish: c?.publish === "explicit" ? "explicit" : "all", url: c?.url ?? "" },
    ]),
  ),
});
const toAtprotoStatus = (s: BoundAtprotoStatus): AtprotoSiteStatus => ({
  ...(s.settings ? { settings: toAtprotoSettings(s.settings) } : {}),
  suggestion: toAtprotoSettings(s.suggestion),
  ...(s.identityId ? { identityId: s.identityId, handle: s.handle ?? "" } : {}),
  ...(s.name ? { name: s.name } : {}),
  ...(s.description ? { description: s.description } : {}),
  ...(s.error ? { error: s.error } : {}),
});

const toStorage = (x: BoundStorage): StorageIdentity => ({
  id: x.id,
  label: x.label,
  kind: "s3",
  endpoint: x.endpoint,
  accessKeyHint: x.accessKeyHint,
  createdAt: String(x.createdAt),
  ...(x.region ? { region: x.region } : {}),
});

const toAccount = (a: BoundAccount): Account => ({
  id: a.id,
  host: a.host,
  kind: a.kind as HostKind,
  ...(a.username ? { username: a.username } : {}),
  label: a.label,
  createdAt: String(a.createdAt),
  auth: a.auth as AuthKind,
  ...(a.remoteId ? { remoteId: a.remoteId } : {}),
  ...(a.avatarUrl ? { avatarUrl: a.avatarUrl } : {}),
  ...(a.authorName ? { authorName: a.authorName } : {}),
  ...(a.authorEmail ? { authorEmail: a.authorEmail } : {}),
});

const toRef = (r: { collection: string; path: string }): EntryRef => ({
  collection: r.collection,
  path: r.path,
});

const toEntrySummary = (e: BoundEntrySummary): EntrySummary => ({
  ref: toRef(e.ref),
  slug: e.slug,
  title: e.title,
  date: e.date,
  hasDraft: e.hasDraft,
  draftOnly: e.draftOnly,
  ...(e.pending ? { pending: e.pending as "delete" | "move" } : {}),
  fields: { ...(e.fields ?? {}) },
  words: e.words,
  ...(e.editedAt ? { editedAt: e.editedAt } : {}),
});

const toEntry = (e: BoundEntry): Entry => ({
  ref: toRef(e.ref),
  slug: e.slug,
  fields: { ...(e.fields ?? {}) },
  keys: [...(e.keys ?? [])],
  body: e.body,
  format: e.format as Format,
  source: e.source === "draft" || e.source === "history" ? e.source : "main",
  base: e.base,
  readOnly: e.readOnly,
  ...(e.readOnlyReason ? { readOnlyReason: e.readOnlyReason } : {}),
  ...(e.pending ? { pending: e.pending as "delete" | "move" } : {}),
  ...(e.movedTo ? { movedTo: toRef(e.movedTo) } : {}),
  ...(e.warnings?.length ? { warnings: [...e.warnings] } : {}),
});

const toLink = (l: BoundLink): Link => ({
  ref: toRef(l.ref),
  title: l.title,
  line: l.line,
  bodyLine: l.bodyLine,
  col: l.col,
  text: l.text,
  url: l.url,
  kind: l.kind as Link["kind"],
  status: l.status as Link["status"],
  detail: l.detail,
  ...(l.to ? { to: l.to } : {}),
  ...(l.target ? { target: toRef(l.target) } : {}),
  ...(l.ignored ? { ignored: true } : {}),
  ...(l.stale ? { stale: true } : {}),
});
const toPreview = (p: BoundPreviewStatus): PreviewStatus => ({
  state: p.state as PreviewState,
  ...(p.generator ? { generator: p.generator } : {}),
  ...(p.url ? { url: p.url } : {}),
  ...(p.message ? { message: p.message } : {}),
  ...(p.log ? { log: p.log } : {}),
  needs: (p.needs ?? []).map((n) => ({
    name: n.name,
    ...(n.program ? { program: n.program } : {}),
    ...(n.path ? { path: n.path } : {}),
    command: n.command,
    url: n.url,
  })),
  limits: (p.limits ?? []).map((l) => ({
    kind: l.kind as PreviewLimit["kind"],
    text: l.text,
    fetchable: l.fetchable,
    ...(l.count ? { count: l.count } : {}),
    ...(l.paths?.length ? { paths: [...l.paths] } : {}),
  })),
});
const toDraftRef = (d: BoundDraftRef): DraftRef => ({
  name: d.name,
  rev: d.rev,
  entry: toRef(d.entry),
});

const toDraftSummary = (d: BoundDraftSummary): DraftSummary => ({
  draft: toDraftRef(d.draft),
  title: d.title,
  collection: d.collection,
  updatedAt: String(d.updatedAt),
  new: d.new,
  action: (d.action || "edit") as DraftSummary["action"],
  ...(d.file ? { file: d.file } : {}),
  ...(d.pending ? { pending: true } : {}),
  ...(d.blocked ? { blocked: d.blocked } : {}),
});

const toFeed = (f: BoundFeedStatus): FeedStatus => ({
  generator: f.generator,
  kind: f.kind as FeedKind,
  how: f.how,
  feedPath: f.feedPath,
  files: [...(f.files ?? [])],
  settings: {
    enabled: f.settings.enabled,
    title: f.settings.title,
    description: f.settings.description,
    limit: f.settings.limit,
    fullContent: f.settings.fullContent,
    siteUrl: f.settings.siteUrl,
    collections: (f.settings.collections ?? []).map((c) => ({
      name: c.name,
      ...(c.path ? { path: c.path } : {}),
      ...(c.url ? { url: c.url } : {}),
      ...(c.date ? { date: c.date } : {}),
    })),
  },
  can: { ...f.can },
  read: { ...f.read },
  ...(f.preview ? { preview: f.preview, previewFile: f.previewFile } : {}),
  ...(f.fixed?.length ? { fixed: [...f.fixed] } : {}),
  ...(f.notes?.length ? { notes: [...f.notes] } : {}),
});

const toPart = (p: BoundSEOPart): SEOPart => ({
  state: p.state as SEOPartState,
  how: p.how,
  can: p.can,
  ...(p.path ? { path: p.path } : {}),
  ...(p.files?.length ? { files: [...p.files] } : {}),
  ...(p.notes?.length ? { notes: [...p.notes] } : {}),
});

const toSeo = (s: BoundSEOStatus): SEOStatus => ({
  generator: s.generator,
  sitemap: toPart(s.sitemap),
  robots: toPart(s.robots),
  social: toPart(s.social),
  siteUrl: s.siteUrl,
  key: s.key,
  fields: (s.fields ?? []).map((f) => ({
    collection: f.collection,
    missing: (f.missing ?? []).map(toField),
  })),
  recommended: (s.recommended ?? []).map(toField),
});

const toField = (f: BoundField): Field => ({
  name: f.name,
  ...(f.label ? { label: f.label } : {}),
  type: f.type as FieldType,
  ...(f.required ? { required: true } : {}),
  ...(f.options?.length ? { options: [...f.options] } : {}),
  ...(f.of ? { of: f.of as FieldType } : {}),
  ...(f.fields?.length ? { fields: f.fields.map(toField) } : {}),
  ...(f.media ? { media: f.media } : {}),
  ...(f.min !== undefined && f.min !== null ? { min: f.min } : {}),
  ...(f.max !== undefined && f.max !== null ? { max: f.max } : {}),
  ...(f.pattern ? { pattern: f.pattern } : {}),
  ...(f.unique ? { unique: true } : {}),
  ...(f.message ? { message: f.message } : {}),
  ...(f.to ? { to: f.to } : {}),
  ...(f.file ? { file: f.file } : {}),
  ...(f.key ? { key: f.key } : {}),
});

const toCollection = (c: BoundCollection): Collection => ({
  name: c.name,
  ...(c.label ? { label: c.label } : {}),
  ...(c.icon ? { icon: c.icon } : {}),
  path: c.path,
  filename: c.filename,
  ...(c.url ? { url: c.url } : {}),
  ...(c.urlGuess ? { urlGuess: c.urlGuess } : {}),
  format: c.format as Format,
  fields: (c.fields ?? []).map(toField),
});

const toSchema = (s: BoundSchema): Schema => ({
  source: s.source as SchemaSource,
  ...(s.sourcePath ? { sourcePath: s.sourcePath } : {}),
  ...(s.generator ? { generator: s.generator } : {}),
  collections: (s.collections ?? []).map(toCollection),
  files: (s.files ?? []).map((f) => ({
    name: f.name,
    path: f.path,
    format: f.format as FileFormat,
    fields: (f.fields ?? []).map(toField),
    ...(f.label ? { label: f.label } : {}),
    ...(f.section ? { section: f.section } : {}),
  })),
  ...(s.media?.length
    ? {
        media: s.media.map((m) => ({
          name: m.name,
          input: m.input,
          output: m.output,
          storage: m.storage === "s3" ? ("s3" as const) : ("repo" as const),
          ...(m.maxWidth ? { maxWidth: m.maxWidth } : {}),
          ...(m.inferred ? { inferred: true } : {}),
          ...(m.s3
            ? {
                s3: {
                  bucket: m.s3.bucket,
                  publicUrl: m.s3.publicUrl,
                  ...(m.s3.endpoint ? { endpoint: m.s3.endpoint } : {}),
                  ...(m.s3.prefix ? { prefix: m.s3.prefix } : {}),
                },
              }
            : {}),
        })),
      }
    : {}),
  ...(s.warnings?.length ? { warnings: [...s.warnings] } : {}),
});

const toBoundEdit = (edit: EntryEdit) =>
  new BoundEntryEdit({
    ref: new BoundEntryRef(edit.ref),
    base: edit.base,
    new: edit.new ?? false,
    slug: edit.slug ?? "",
    fields: { ...edit.fields },
    delete: [...(edit.delete ?? [])],
    body: edit.body ?? null,
  });

const toBoundDraft = (d: DraftRef) =>
  new BoundDraftRefModel({ name: d.name, rev: d.rev, entry: new BoundEntryRef(d.entry) });

type BoundCrossDest = Awaited<ReturnType<typeof Service.GetEntryCrosspost>>["destinations"][number];

function toCrossDest(d: BoundCrossDest): CrossDest {
  return {
    id: d.id,
    name: d.name,
    mode: d.mode === "auto" || d.mode === "explicit" ? d.mode : ("off" as const),
    state:
      d.state === "posted" || d.state === "ready" || d.state === "signedout"
        ? d.state
        : ("off" as const),
    skipped: d.skipped,
    willAuto: d.willAuto,
    ...(d.liveOnPush ? { liveOnPush: true } : {}),
    ...(d.post ? { post: { url: d.post.url } } : {}),
    ...(d.linkUnsaved ? { linkUnsaved: true } : {}),
    ...(d.queued ? { queued: d.queued, queuedReason: d.queuedReason } : {}),
  };
}

type BoundOutbox = Awaited<ReturnType<typeof Service.GetOutbox>>;

function toOutbox(o: BoundOutbox): OutboxState {
  return {
    jobs: (o.jobs ?? []).map((j) => ({ ...j, state: j.state as OutboxJobState })),
    running: o.running,
    stopped: o.stopped,
    offline: o.offline,
    done: o.done,
    total: o.total,
    paceSeconds: o.paceSeconds,
  };
}

type BoundPlan = Awaited<ReturnType<typeof Service.PlanCrosspost>>;

function toBulkPlan(p: BoundPlan): BulkPlan {
  return {
    send: (p.send ?? []).map((b) => ({ ...b, warnings: b.warnings ?? [] })),
    posted: p.posted,
    skipped: p.skipped,
    drafts: p.drafts,
    signedOut: p.signedOut,
    needEdit: p.needEdit,
    seconds: p.seconds,
  };
}

/** A Go time as RFC 3339; Go's zero time ("0001-01-01...") becomes "". */
function goTime(t: unknown): string {
  const s = String(t ?? "");
  return s.startsWith("0001-01-01") ? "" : s;
}

/** The bound update status as the bridge type. The field names and phase values match. */
function toUpdateStatus(s: BoundUpdateStatus): UpdateStatus {
  return {
    currentVersion: s.currentVersion,
    channel: s.channel as UpdateStatus["channel"],
    phase: s.phase as UpdateStatus["phase"],
    availableVersion: s.availableVersion,
    signed: s.signed,
    automatic: s.automatic,
    lastChecked: s.lastChecked,
    error: s.error,
  };
}

// The image editor's bindings use Go's field names (Go structs carry no JSON tags); the bridge uses
// the camelCase contract in @omasiv/bridge. These map between the two.
function toBoundPayload(p: EditorPayload) {
  return {
    Kind: p.kind,
    SiteID: p.siteId,
    ItemID: p.itemId ?? "",
    Target: p.target ?? "",
    Key: p.key ?? "",
    Name: p.name,
    Mime: p.mime,
    Data: p.data ?? "",
  };
}

function fromBoundPayload(p: {
  Kind: string;
  SiteID: string;
  ItemID: string;
  Target: string;
  Key: string;
  Name: string;
  Mime: string;
  Data: string;
}): EditorPayload {
  return {
    kind: p.Kind as EditorPayload["kind"],
    siteId: p.SiteID,
    itemId: p.ItemID || undefined,
    target: p.Target || undefined,
    key: p.Key || undefined,
    name: p.Name,
    mime: p.Mime,
    data: p.Data || undefined,
  };
}

function toBoundResult(r: EditorResult) {
  return {
    Kind: r.kind,
    Ref: r.ref,
    Edited: r.edited ? { Name: r.edited.name, Mime: r.edited.mime, Data: r.edited.data } : null,
  };
}

function fromBoundResult(r: {
  Kind: string;
  Ref: unknown;
  Edited: { Name: string; Mime: string; Data: string } | null;
}): EditorResult {
  return {
    kind: r.Kind as EditorResult["kind"],
    ref: r.Ref,
    edited: r.Edited
      ? { name: r.Edited.Name, mime: r.Edited.Mime, data: r.Edited.Data }
      : undefined,
  };
}

export const wailsBridge: Bridge = {
  capture: {
    shortcut: () => CapturePage.Shortcut(),
    problem: () => CapturePage.Problem(),
    setShortcut: (accel) => CapturePage.SetShortcut(accel),
    clearShortcut: () => CapturePage.ClearShortcut(),
    hide: () => CapturePage.Hide(),
    saved: () => CapturePage.Saved(),
    setDirty: (dirty) => CapturePage.SetDirty(dirty),
    onScratchpadChanged: (callback) => Events.On("scratchpad-changed", () => callback()),
  },
  imageEditor: {
    open: (payload) => ImageEditorPage.Open(toBoundPayload(payload)),
    take: async () => fromBoundPayload(await ImageEditorPage.Take()),
    finish: (result) => ImageEditorPage.Finish(toBoundResult(result)),
    close: () => ImageEditorPage.Close(),
    setDirty: (dirty) => ImageEditorPage.SetDirty(dirty),
    onResult: (callback) =>
      Events.On("image-editor-result", (event) => callback(fromBoundResult(event.data))),
  },
  updates: {
    status: async () => toUpdateStatus(await UpdatesPage.Status()),
    checkNow: () => UpdatesPage.CheckNow(),
    restart: () => UpdatesPage.Restart(),
    setChannel: (channel) => UpdatesPage.SetChannel(channel),
    setAutomatic: (on) => UpdatesPage.SetAutomatic(on),
    onChange: (callback) =>
      Events.On("updates:changed", (event) =>
        callback(toUpdateStatus(event.data as BoundUpdateStatus)),
      ),
  },
  notifications: {
    status: () => NotifyPage.Status() as Promise<NotificationStatus>,
    setPref: (kind: NotificationKind, on: boolean) => NotifyPage.SetPref(kind, on),
    allow: () => NotifyPage.Allow(),
    takeOpened: () => NotifyPage.TakeOpened(),
    test: (kind) => NotifyPage.Test(kind) as Promise<NotificationOutcome>,
    onOpened: (callback) =>
      Events.On("notification-opened", (event) => callback(String(event.data ?? ""))),
  },
  version: () => Service.Version(),
  siteOverview: async (siteId) => {
    const result = await Service.SiteOverview(siteId);
    return {
      ...result,
      health: result.health
        ? { ...result.health, checkedAt: String(result.health.checkedAt) }
        : null,
      deploy: result.deploy
        ? {
            checkedAt: String(result.deploy.checkedAt),
            status: {
              ...result.deploy.status,
              state: result.deploy.status.state as DeployStatus["state"],
              checks: (result.deploy.status.checks ?? []).map((check) => ({
                ...check,
                state: check.state as CheckState,
              })),
              denied: result.deploy.status.denied ?? [],
            },
          }
        : null,
    };
  },
  addSiteTracked: async (request, signal) => {
    if (signal?.aborted) throw new DOMException("Adding site cancelled", "AbortError");
    const pending = Service.AddSiteTracked(new BoundAddSiteRequest(request));
    const abort = () => pending.cancel();
    signal?.addEventListener("abort", abort, { once: true });
    try {
      return toSite(await pending);
    } finally {
      signal?.removeEventListener("abort", abort);
    }
  },
  setUnsavedChanges: (dirty) => {
    void Events.Emit("unsaved-changes", dirty);
  },
  onCloseRequested: (callback) =>
    Events.On("close-requested", (event) => callback(event.data === true)),
  onMenuCommand: (callback) =>
    Events.On("menu-command", (event) => {
      if (typeof event.data === "string") callback(event.data);
    }),
  setMenuEnabled: (ids) => {
    void Events.Emit("menu-enabled", ids);
  },
  confirmClose: (quit) => {
    void Events.Emit("close-confirmed", quit === true);
  },
  onCloneProgress: (operationId, callback) =>
    Events.On("clone-progress", (event) => {
      const progress = event.data as CloneProgress;
      if (progress.operationId === operationId) callback(progress);
    }),
  listActivity: async (query) => {
    const page = await Service.ListActivity(new BoundActivityQuery(query));
    return {
      ...page,
      items: (page.items ?? []).map((item) => ({
        ...item,
        at: String(item.at),
        entry: item.entry ?? undefined,
      })),
    };
  },
  listSitesWithStats: async () => {
    const page = await Service.ListSitesWithStats();
    return {
      sites: (page.sites ?? []).map((item) => ({
        site: toSite(item.site),
        overview: item.overview
          ? {
              ...item.overview,
              health: item.overview.health
                ? { ...item.overview.health, checkedAt: String(item.overview.health.checkedAt) }
                : null,
              deploy: item.overview.deploy
                ? {
                    checkedAt: String(item.overview.deploy.checkedAt),
                    status: {
                      ...item.overview.deploy.status,
                      state: item.overview.deploy.status.state as DeployStatus["state"],
                      checks: (item.overview.deploy.status.checks ?? []).map((check) => ({
                        ...check,
                        state: check.state as CheckState,
                      })),
                      denied: item.overview.deploy.status.denied ?? [],
                    },
                  }
                : null,
            }
          : null,
        unavailable: item.unavailable,
      })),
    };
  },
  searchAll: async (query) => {
    const page = await Service.SearchAll(new BoundSearchQuery(query));
    return {
      hits: (page.hits ?? []).map((hit) => ({
        ...hit,
        kind: hit.kind as SearchHit["kind"],
        entry: hit.entry ?? undefined,
      })),
      coverage: page.coverage ?? [],
    };
  },
  listSites: async () => (await Service.ListSites()).map(toSite),
  addSite: async (repoUrl, branch, accountId, root) =>
    toSite(await Service.AddSite(repoUrl, branch, accountId ?? "", root ?? "")),
  setSiteName: (siteId, name) => Service.SetSiteName(siteId, name),
  refreshSiteIcon: async (siteId) => toSite(await Service.RefreshSiteIcon(siteId)),
  findSiteIcons: async (siteId) =>
    (await Service.FindSiteIcons(siteId)).map((i) => ({
      url: i.url,
      type: i.type,
      size: i.size,
      tooLarge: i.tooLarge,
      data: i.data,
    })),
  setSiteIcon: async (siteId, icon) => toSite(await Service.SetSiteIcon(siteId, icon)),
  pickFolder: async () => {
    const dir = await Dialogs.OpenFile({
      CanChooseDirectories: true,
      CanChooseFiles: false,
      CanCreateDirectories: false,
      Title: "Open a folder",
      ButtonText: "Open",
    });
    return dir || null;
  },
  // The shell shows the dialog and writes the file; the page supplies only the bytes.
  saveExportFile: async ({ suggestedName, kind, data }) => ({
    ...(await ExportSaver.SaveExportAs(suggestedName, kind, data)),
  }),
  probeLocalFolder: async (folder) => {
    const f = await Service.ProbeLocalFolder(folder);
    return {
      repoDir: f.repoDir,
      root: f.root,
      branch: f.branch,
      branches: f.branches ?? [],
      detached: f.detached,
      bare: f.bare,
      shallow: f.shallow,
      inProgress: f.inProgress,
      unsupported: f.unsupported ?? [],
      signing: f.signing,
      name: f.name,
      email: f.email,
    };
  },
  addLocalSite: async (folder, branch, signCommits) =>
    toSite(await Service.AddLocalSite(folder, branch, signCommits)),
  setSiteSignCommits: (siteId, on) => Service.SetSiteSignCommits(siteId, on),
  setLocalSiteBranch: (siteId, branch) => Service.SetLocalSiteBranch(siteId, branch),
  relocateLocalSite: async (siteId, folder) =>
    toSite(await Service.RelocateLocalSite(siteId, folder)),
  listRepositories: async (accountId) => {
    const r = await Service.ListRepositories(accountId);
    return {
      repositories: (r.repositories ?? []).map((x) => ({
        fullName: x.fullName,
        cloneUrl: x.cloneUrl,
        htmlUrl: x.htmlUrl,
        defaultBranch: x.defaultBranch,
        private: x.private,
        archived: x.archived,
        canPush: x.canPush,
        added: x.added,
      })),
      installUrl: r.installUrl,
      truncated: r.truncated,
    };
  },
  remoteInfo: async (repoUrl, accountId) => {
    const r = await Service.RemoteInfo(repoUrl, accountId ?? "");
    return { defaultBranch: r.defaultBranch, branches: [...(r.branches ?? [])] };
  },
  sync: async (siteId) => {
    const r = await Service.Sync(siteId);
    return {
      site: toSite(r.site),
      mainRev: r.mainRev,
      published: [...(r.published ?? [])],
      pushed: [...(r.pushed ?? [])],
      blocked: (r.blocked ?? []).map((b) => ({ draft: b.draft, message: b.message })),
    };
  },
  listAccounts: async () => (await Service.ListAccounts()).map(toAccount),
  addAccount: async (req) =>
    toAccount(
      await Service.AddAccount(
        new BoundAddAccount({ ...req, kind: req.kind as BoundKind | undefined }),
      ),
    ),
  removeAccount: (accountId) => Service.RemoveAccount(accountId),
  atprotoStatus: async (siteId) => toAtprotoStatus(await Service.AtprotoStatus(siteId)),
  enableAtproto: async (siteId, input) =>
    toAtprotoStatus(await Service.EnableAtproto(siteId, input)),
  updateAtproto: async (siteId, input) =>
    toAtprotoStatus(await Service.UpdateAtproto(siteId, input)),
  disableAtproto: (siteId) => Service.DisableAtproto(siteId),
  checkAtprotoLive: async (siteId) => {
    const r = await Service.CheckAtprotoLive(siteId);
    return { ok: r.ok, url: r.url, detail: r.detail };
  },
  getFile: async (siteId, name) => {
    const f = await Service.GetFile(siteId, name);
    return {
      name: f.name,
      path: f.path,
      fields: { ...(f.fields ?? {}) },
      keys: [...(f.keys ?? [])],
      body: f.body,
      format: f.format as FileFormat,
      source: f.source === "draft" ? "draft" : "main",
      base: f.base,
      mainRev: f.mainRev,
      exists: f.exists,
      readOnly: f.readOnly,
      ...(f.why ? { why: f.why } : {}),
      ...(f.draft ? { draft: f.draft } : {}),
      ...(f.notes?.length ? { notes: [...f.notes] } : {}),
    };
  },
  saveFile: async (siteId, e) => {
    const r = await Service.SaveFile(
      siteId,
      BoundFileEdit.createFrom({
        name: e.name,
        base: e.base,
        fields: { ...e.fields },
        delete: [...(e.delete ?? [])],
        body: e.body ?? null,
      }),
    );
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  listTerms: async (siteId, collection, field) => {
    const result = await Service.ListTerms(siteId, collection, field);
    return {
      ...result,
      unreadable: result.unreadable ?? [],
      terms: (result.terms ?? []).map((term) => ({
        ...term,
        entries: term.entries ?? [],
        blocked: term.blocked ?? [],
      })),
    };
  },
  renameTerm: async (siteId, edit) =>
    toDraftRef(await Service.RenameTerm(siteId, new BoundTermEdit(edit))),
  mergeTerms: async (siteId, edit) =>
    toDraftRef(await Service.MergeTerms(siteId, new BoundTermEdit(edit))),
  suggestValues: async (siteId, collection) =>
    (await Service.SuggestValues(siteId, collection)).map((v) => ({
      field: v.field,
      values: [...(v.values ?? [])],
    })),
  getSeo: async (siteId) => toSeo(await Service.GetSEO(siteId)),
  saveSeo: async (siteId, seen, change) =>
    toSeo(await Service.SaveSEO(siteId, BoundSEOEdit.createFrom({ seen, change: { ...change } }))),
  getFeed: async (siteId) => toFeed(await Service.GetFeed(siteId)),
  saveFeed: async (siteId, seen, settings) =>
    toFeed(await Service.SaveFeed(siteId, BoundFeedEdit.createFrom({ seen, settings }))),
  checkFeedLive: async (siteId) => {
    const r = await Service.CheckFeedLive(siteId);
    return { ok: r.ok, url: r.url, detail: r.detail };
  },
  listAtproto: async () => ((await Service.ListAtproto()) ?? []).map(toAtproto),
  startAtprotoSignIn: async (handle) => {
    const r = await Service.StartAtprotoSignIn(handle);
    return { id: r.id, authUrl: r.authUrl };
  },
  waitAtprotoSignIn: async (id) => toAtproto(await Service.WaitAtprotoSignIn(id)),
  cancelAtprotoSignIn: (id) => Service.CancelAtprotoSignIn(id),
  removeAtproto: (id) => Service.RemoveAtproto(id),
  listFediverse: async () => ((await Service.ListFediverse()) ?? []).map(toFediverse),
  startFediverseSignIn: async (instance) => {
    const r = await Service.StartFediverseSignIn(instance);
    return { id: r.id, authUrl: r.authUrl, needsCode: r.needsCode };
  },
  submitFediverseCode: (id, code) => Service.SubmitFediverseCode(id, code),
  waitFediverseSignIn: async (id) => toFediverse(await Service.WaitFediverseSignIn(id)),
  cancelFediverseSignIn: (id) => Service.CancelFediverseSignIn(id),
  removeFediverse: (id) => Service.RemoveFediverse(id),
  getFediverseSettings: async (siteId) =>
    toFediverseStatus(await Service.GetFediverseSettings(siteId)),
  saveFediverseSettings: async (siteId, input) =>
    toFediverseStatus(
      await Service.SaveFediverseSettings(
        siteId,
        BoundFediverseInput.createFrom({ ...input, key: input.key ?? "" }),
      ),
    ),
  disableFediverse: (siteId) => Service.DisableFediverse(siteId),
  previewFediversePost: async (siteId, ref) => {
    const r = await Service.PreviewFediversePost(siteId, new BoundEntryRef(ref));
    return {
      text: r.text,
      visibility: r.visibility === "unlisted" ? "unlisted" : "public",
      link: r.link,
      limit: r.limit,
      used: r.used,
      ...(r.images?.length ? { images: r.images.map(toPostImage) } : {}),
    };
  },
  postEntryToFediverse: async (siteId, ref, input) => {
    const r = await Service.PostEntryToFediverse(
      siteId,
      new BoundEntryRef(ref),
      new BoundFediversePostInput(input),
    );
    return { url: r.url, id: r.id, instance: r.instance };
  },
  getEntryFediverse: async (siteId, ref) =>
    toEntryFediverse(await Service.GetEntryFediverse(siteId, new BoundEntryRef(ref))),
  listDevto: async () => ((await Service.ListDevto()) ?? []).map(toDevto),
  addDevto: async (key, name) => toDevto(await Service.AddDevto(key, name ?? "")),
  removeDevto: (id) => Service.RemoveDevto(id),
  getDevtoSettings: async (siteId) => toDevtoStatus(await Service.GetDevtoSettings(siteId)),
  saveDevtoSettings: async (siteId, input) =>
    toDevtoStatus(
      await Service.SaveDevtoSettings(
        siteId,
        BoundDevtoInput.createFrom({
          ...input,
          key: input.key ?? "",
          account: input.account ?? "",
        }),
      ),
    ),
  disableDevto: (siteId) => Service.DisableDevto(siteId),
  previewDevtoArticle: async (siteId, ref) => {
    const r = await Service.PreviewDevtoArticle(siteId, new BoundEntryRef(ref));
    return {
      title: r.title,
      markdown: r.markdown,
      canonicalUrl: r.canonicalUrl,
      tags: r.tags ?? [],
      ...(r.cover ? { cover: r.cover } : {}),
      publish: r.publish,
      warnings: r.warnings ?? [],
    };
  },
  postEntryToDevto: async (siteId, ref) => {
    const r = await Service.PostEntryToDevto(siteId, new BoundEntryRef(ref));
    return { url: r.url, id: r.id };
  },
  listMicropub: async () => ((await Service.ListMicropub()) ?? []).map(toMicropub),
  addMicropub: async (endpoint, token) => toMicropub(await Service.AddMicropub(endpoint, token)),
  removeMicropub: (id) => Service.RemoveMicropub(id),
  getMicropubSettings: async (siteId) =>
    toMicropubStatus(await Service.GetMicropubSettings(siteId)),
  saveMicropubSettings: async (siteId, input) =>
    toMicropubStatus(
      await Service.SaveMicropubSettings(
        siteId,
        BoundMicropubInput.createFrom({ ...input, key: input.key ?? "" }),
      ),
    ),
  disableMicropub: (siteId) => Service.DisableMicropub(siteId),
  previewMicropubPost: async (siteId, ref) => {
    const r = await Service.PreviewMicropubPost(siteId, new BoundEntryRef(ref));
    return {
      text: r.text,
      link: r.link,
      title: r.title,
      name: r.name,
      tags: r.tags ?? [],
      limit: r.limit,
      ...(r.images?.length ? { images: r.images.map(toPostImage) } : {}),
    };
  },
  postEntryToMicropub: async (siteId, ref, input) => {
    const r = await Service.PostEntryToMicropub(
      siteId,
      new BoundEntryRef(ref),
      new BoundMicropubPostInput(input),
    );
    return { url: r.url };
  },
  listStorage: async () => (await Service.ListStorage()).map(toStorage),
  addStorage: async (req) =>
    toStorage(await Service.AddStorage(new BoundAddStorage({ ...req, region: req.region ?? "" }))),
  updateStorage: async (id, u) =>
    toStorage(
      await Service.UpdateStorage(
        id,
        new BoundStorageUpdate({
          label: u.label ?? null,
          endpoint: u.endpoint ?? null,
          region: u.region ?? null,
          accessKey: u.accessKey ?? null,
          secret: u.secret ?? null,
        }),
      ),
    ),
  removeStorage: (id) => Service.RemoveStorage(id),
  checkStorage: async (id, bucket) => {
    const r = await Service.CheckStorage(id, bucket);
    return { ok: r.ok, url: r.url, detail: r.detail };
  },
  updateAccount: async (accountId, u) =>
    toAccount(
      await Service.UpdateAccount(
        accountId,
        new BoundAccountUpdate({
          label: u.label ?? null,
          authorName: u.authorName ?? null,
          authorEmail: u.authorEmail ?? null,
        }),
      ),
    ),
  setAccountToken: (accountId, token) => Service.SetAccountToken(accountId, token),
  startSignIn: async (req) => {
    const r = await Service.StartSignIn(
      new BoundStartSignIn({ host: req.host, accountId: req.accountId ?? "" }),
    );
    return {
      id: r.id,
      userCode: r.userCode,
      verificationUri: r.verificationUri,
      expiresAt: String(r.expiresAt),
    };
  },
  waitSignIn: async (signInId) => toAccount(await Service.WaitSignIn(signInId)),
  cancelSignIn: (signInId) => Service.CancelSignIn(signInId),
  getSchema: async (siteId) => toSchema(await Service.GetSchema(siteId)),
  openUrl: (url) => Browser.OpenURL(url),
  toggleFullscreen: () => Window.ToggleFullscreen(),
  proposeSchema: async (siteId) => toSchema(await Service.ProposeSchema(siteId)),
  saveMediaConfig: async (siteId, seen, media) =>
    toSchema(
      await Service.SaveMediaConfig(
        siteId,
        BoundMediaConfigEdit.createFrom(JSON.parse(JSON.stringify({ seen, media }))),
      ),
    ),
  saveCollections: async (siteId, seen, collections) =>
    // Keys the editor set to undefined are dropped first: the generated createFrom treats a present key as an array to read.
    toSchema(
      await Service.SaveCollections(
        siteId,
        BoundCollectionsEdit.createFrom(
          JSON.parse(
            JSON.stringify({
              seen,
              collections: collections.map((c) => ({ was: c.was ?? "", collection: c.collection })),
            }),
          ),
        ),
      ),
    ),
  listEntries: async (siteId, collection) => {
    const r = await Service.ListEntries(siteId, collection);
    return { entries: (r.entries ?? []).map(toEntrySummary), truncated: r.truncated, rev: r.rev };
  },
  getEntry: async (siteId, ref) => toEntry(await Service.GetEntry(siteId, new BoundEntryRef(ref))),
  deleteEntry: async (siteId, ref, base) =>
    toDraftRef(await Service.DeleteEntry(siteId, new BoundEntryRef(ref), base)),
  renameEntry: async (siteId, ref, base, to) =>
    toDraftRef(
      await Service.RenameEntry(
        siteId,
        new BoundEntryRef(ref),
        base,
        BoundMoveEntry.createFrom({ collection: to.collection ?? "", slug: to.slug }),
      ),
    ),
  duplicateEntry: async (siteId, ref, slug) =>
    toDraftRef(await Service.DuplicateEntry(siteId, new BoundEntryRef(ref), slug)),
  entryHistory: async (siteId, ref) => {
    const h = await Service.EntryHistory(siteId, new BoundEntryRef(ref));
    return {
      more: h.more,
      commits: (h.commits ?? []).map((c) => ({
        rev: c.rev,
        message: c.message,
        author: c.author,
        when: String(c.when),
        ...(c.login ? { login: c.login } : {}),
        ...(c.avatarUrl ? { avatarUrl: c.avatarUrl } : {}),
        ...(c.url ? { url: c.url } : {}),
      })),
    };
  },
  getEntryAt: async (siteId, ref, rev) =>
    toEntry(await Service.GetEntryAt(siteId, new BoundEntryRef(ref), rev)),
  restoreEntry: async (siteId, ref, rev, base) => {
    const r = await Service.RestoreEntry(siteId, new BoundEntryRef(ref), rev, base);
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  getDraftChanges: async (siteId, draft) => {
    const c = await Service.GetDraftChanges(siteId, toBoundDraft(draft));
    return {
      behind: c.behind,
      message: c.message,
      files: (c.files ?? []).map((f) => ({
        path: f.path,
        kind: f.kind as FileChange["kind"],
        size: f.size,
        lfs: f.lfs,
      })),
    };
  },
  checkHealth: async (siteId) => {
    const r = await Service.CheckHealth(siteId);
    return {
      issues: (r.issues ?? []).map((i) => ({
        check: i.check as HealthIssue["check"],
        title: i.title,
        detail: i.detail,
        ...(i.ref ? { ref: toRef(i.ref) } : {}),
        ...(i.file ? { file: i.file } : {}),
        ...(i.draft ? { draft: toDraftRef(i.draft) } : {}),
        ...(i.size ? { size: i.size } : {}),
        ...(i.overLimit ? { overLimit: true } : {}),
        ...(i.usedBy?.length ? { usedBy: i.usedBy.map(toRef), usedByCount: i.usedByCount } : {}),
      })),
      entries: r.entries,
      checkedAt: String(r.checkedAt),
      rev: r.rev,
      truncated: r.truncated,
      skipped: r.skipped,
    };
  },
  checkLinks: async (siteId) => {
    const r = await Service.CheckLinks(siteId);
    return {
      links: (r.links ?? []).map(toLink),
      total: r.total,
      unchecked: [...(r.unchecked ?? [])],
      uncheckedExternal: r.uncheckedExternal,
      checkedAt: String(r.checkedAt),
      ...(r.externalAt ? { externalAt: String(r.externalAt) } : {}),
      rev: r.rev,
      truncated: r.truncated,
    };
  },
  listQueue: async (siteId) => {
    const q = await Service.ListQueue(siteId);
    return {
      offline: q.offline,
      needsSignIn: q.needsSignIn,
      ...(q.error ? { error: q.error } : {}),
      items: (q.items ?? []).map((i): QueueItem => ({
        id: i.id,
        kind: i.kind as QueueItem["kind"],
        draft: i.draft,
        entry: toRef(i.entry),
        title: i.title,
        state: i.state as QueueItem["state"],
        ...(i.reason ? { reason: i.reason } : {}),
        since: String(i.since),
      })),
    };
  },
  queueCount: (siteId) => Service.QueueCount(siteId),
  listHeld: async (siteId) =>
    (await Service.ListHeld(siteId)).map((h) => ({
      rev: h.rev,
      message: h.message,
      paths: [...(h.paths ?? [])],
      labels: [...(h.labels ?? [])],
      at: String(h.at),
      quiet: h.quiet,
      ...(h.blocked?.length ? { blocked: [...h.blocked] } : {}),
    })),
  pushHeld: async (siteId) => {
    const r = await Service.PushHeld(siteId);
    return { rev: r.rev, pushed: r.pushed };
  },
  discardHeld: (siteId, rev) => Service.DiscardHeld(siteId, rev),
  resolveHeld: (siteId, rev, keep) => Service.ResolveHeld(siteId, rev, keep),
  discardQueued: (siteId, id) => Service.DiscardQueued(siteId, id),
  retryQueued: async (siteId, id) => {
    const r = await Service.RetryQueued(siteId, id);
    return {
      site: toSite(r.site),
      mainRev: r.mainRev,
      published: [...(r.published ?? [])],
      pushed: [...(r.pushed ?? [])],
      blocked: (r.blocked ?? []).map((b) => ({ draft: b.draft, message: b.message })),
    };
  },
  resolveDraft: (siteId, name, keep) => Service.ResolveDraft(siteId, name, keep),
  setSaveHistory: (siteId, mode) => Service.SetSaveHistory(siteId, mode),
  setLiveUrl: (siteId, address) => Service.SetLiveURL(siteId, address),
  testPattern: async (pattern, sample) => {
    const r = await Service.TestPattern(pattern, sample);
    return { valid: r.valid, matches: r.matches, ...(r.error ? { error: r.error } : {}) };
  },
  validateEntry: async (siteId, edit) =>
    ((await Service.ValidateEntry(siteId, toBoundEdit(edit))) ?? []).map((i) => ({
      field: i.field,
      rule: i.rule as FieldIssue["rule"],
      message: i.message,
    })),
  checkDraft: async (siteId, draft) => {
    const r = await Service.CheckDraft(siteId, toBoundDraft(draft));
    return {
      entries: r.entries,
      issues: (r.issues ?? []).map((i) => ({
        check: i.check as DraftIssue["check"],
        ref: toRef(i.ref),
        title: i.title,
        detail: i.detail,
        ...(i.line ? { line: i.line } : {}),
        ...(i.url ? { url: i.url } : {}),
      })),
    };
  },
  previewStatus: async (siteId) => toPreview(await Service.PreviewStatus(siteId)),
  startPreview: (siteId) => Service.StartPreview(siteId),
  stopPreview: (siteId) => Service.StopPreview(siteId),
  restartPreview: (siteId) => Service.RestartPreview(siteId),
  updatePreview: (siteId, edit) => Service.UpdatePreview(siteId, toBoundEdit(edit)),
  previewPage: async (siteId, ref) => {
    const r = await Service.PreviewPage(siteId, new BoundEntryRef(ref));
    return { url: r.url, ...(r.note ? { note: r.note } : {}) };
  },
  getCompleteSite: async (siteId) => toPreview(await Service.GetCompleteSite(siteId)),
  startExternalCheck: (siteId) => Service.StartExternalCheck(siteId),
  externalCheckStatus: async (siteId) => {
    const s = await Service.ExternalCheckStatus(siteId);
    return { running: s.running, done: s.done, total: s.total, cancelled: s.cancelled };
  },
  cancelExternalCheck: (siteId) => Service.CancelExternalCheck(siteId),
  ignoreLink: (siteId, url, ignore) => Service.IgnoreLink(siteId, url, ignore),
  recheckLink: async (siteId, url) => toLink(await Service.RecheckLink(siteId, url)),
  entryImages: async (siteId, ref) =>
    ((await Service.EntryImages(siteId, new BoundEntryRef(ref))) ?? []).map((item) => ({
      ...item,
      ref: toRef(item.ref),
    })),
  fixImage: async (siteId, fix) => {
    const result = await Service.FixImage(
      siteId,
      new BoundImageFix({ ...fix, ref: new BoundEntryRef(fix.ref) }),
    );
    return { draft: toDraftRef(result.draft), changed: result.changed };
  },
  fixLink: async (siteId, fix) => {
    const r = await Service.FixLink(
      siteId,
      new BoundLinkFix({
        ref: fix.ref,
        bodyLine: fix.bodyLine,
        col: fix.col,
        old: fix.old,
        new: fix.new ?? "",
        to: fix.to ? new BoundEntryRef(fix.to) : null,
      }),
    );
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  waybackCopy: (url) => Service.WaybackCopy(url),
  relationOptions: async (siteId, collection) =>
    ((await Service.RelationOptions(siteId, collection)) ?? []).map((o) => ({
      value: o.value,
      label: o.label,
    })),
  dataRefOptions: async (siteId, file, key) =>
    ((await Service.DataRefOptions(siteId, file, key ?? "")) ?? []).map((o) => ({
      value: o.value,
      label: o.label,
    })),
  entryLinks: async (siteId, ref) => {
    const r = await Service.EntryLinks(siteId, new BoundEntryRef(ref));
    return { outgoing: (r.outgoing ?? []).map(toLink), incoming: (r.incoming ?? []).map(toLink) };
  },
  entryHeadings: async (siteId, ref) => [
    ...((await Service.EntryHeadings(siteId, new BoundEntryRef(ref))) ?? []),
  ],
  deployStatus: async (siteId, rev) => {
    const d = await Service.DeployStatus(siteId, rev ?? "");
    return {
      rev: d.rev,
      state: d.state as DeployStatus["state"],
      checks: (d.checks ?? []).map((c) => ({
        name: c.name,
        state: c.state as CheckState,
        ...(c.url ? { url: c.url } : {}),
        ...(c.detail ? { detail: c.detail } : {}),
        ...(c.logsId ? { logsId: c.logsId } : {}),
      })),
      ...(d.url ? { url: d.url } : {}),
      ...(d.denied?.length ? { denied: [...d.denied] } : {}),
    };
  },
  getDeployHost: async (siteId) => {
    const d = await Service.GetDeployHost(siteId);
    return {
      hosts: (d.hosts ?? []).map((h) => ({
        ...h,
        connections: (h.connections ?? []).map(toDeployConn),
      })),
      ...(d.link ? { link: { ...d.link } } : {}),
    };
  },
  saveDeployHostToken: async (host, token, account, name) =>
    toDeployConn(await Service.SaveDeployHostToken(host, token, account ?? "", name ?? "")),
  removeDeployConnection: (id) => Service.RemoveDeployConnection(id),
  listDeployHostProjects: async (host) =>
    (await Service.ListDeployHostProjects(host)).map((p) => ({ ...p })),
  linkDeployHost: (siteId, link) => Service.LinkDeployHost(siteId, new BoundDeployHostLink(link)),
  unlinkDeployHost: (siteId) => Service.UnlinkDeployHost(siteId),
  refreshDeployStatus: (siteId) => Service.RefreshDeployStatus(siteId),
  getDeployHistory: async (siteId) => {
    const h = await Service.GetDeployHistory(siteId);
    return {
      linked: h.linked,
      runs: (h.runs ?? []).map((r) => ({
        ...r,
        state: r.state as "success" | "failure" | "pending" | "neutral",
        created: String(r.created),
      })),
      ...(h.link ? { link: { ...h.link } } : {}),
      ...(h.url ? { url: h.url } : {}),
      ...(h.hostName ? { hostName: h.hostName } : {}),
      ...(h.label ? { label: h.label } : {}),
    };
  },
  deployLog: async (siteId, id) => ({ ...(await Service.DeployLog(siteId, id)) }),
  getBuildMarker: async (siteId) => ({ ...(await Service.GetBuildMarker(siteId)) }),
  saveBuildMarker: async (siteId, on) => ({ ...(await Service.SaveBuildMarker(siteId, on)) }),
  removeSite: (siteId) => Service.RemoveSite(siteId),
  resetLocalData: () => Service.ResetLocalData(),
  getLibrary: async () => toLibrary(await Service.GetLibrary()),
  setLibrary: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.SetLibrary(repoUrl, branch, accountId ?? "")),
  createLibrary: async () => toLibrary(await Service.CreateLibrary()),
  attachLibrary: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.AttachLibrary(repoUrl, branch, accountId ?? "")),
  unlinkLibrary: async () => toLibrary(await Service.UnlinkLibrary()),
  removeLibrary: () => Service.RemoveLibrary(),
  getReaderRepo: async () => toLibrary(await Service.GetReaderRepo()),
  createReaderRepo: async () => toLibrary(await Service.CreateReaderRepo()),
  setReaderRepo: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.SetReaderRepo(repoUrl, branch, accountId ?? "")),
  attachReaderRepo: async (repoUrl, branch, accountId) =>
    toLibrary(await Service.AttachReaderRepo(repoUrl, branch, accountId ?? "")),
  unlinkReaderRepo: async () => toLibrary(await Service.UnlinkReaderRepo()),
  removeReaderRepo: () => Service.RemoveReaderRepo(),
  syncReaderRepo: async () => toLibrary(await Service.SyncReaderRepo()),
  listFeedSources: async () => ((await Service.ListFeedSources()) ?? []).map(toSubscription),
  getHNThread: async (id) => toHNThread(await Service.GetHNThread(id)),
  readArticle: async (url) => {
    const a = await Service.ReadArticle(url);
    return { url: a.url, title: a.title, byline: a.byline, site: a.site, markdown: a.markdown };
  },
  discoverFeeds: async (input) =>
    ((await Service.DiscoverFeeds(input)) ?? []).map((c) => ({
      kind: c.kind as SubscriptionKind,
      url: c.url,
      title: c.title,
    })),
  subscribe: async (input) =>
    toSubscription(
      await Service.Subscribe(
        new BoundSubscribeInput({
          kind: input.kind,
          url: input.url,
          title: input.title ?? "",
          folder: input.folder ?? "",
          limit: input.limit ?? 0,
        }),
      ),
    ),
  unsubscribe: (sourceId) => Service.Unsubscribe(sourceId),
  updateSubscription: (sourceId, title, folder) =>
    Service.UpdateSubscription(sourceId, title, folder),
  exportSubscriptions: () => Service.ExportSubscriptions(),
  importSubscriptions: (opml) => Service.ImportSubscriptions(opml),
  listExploreSources: async () =>
    ((await Service.ListExploreSources()) ?? []).map((x) => ({
      id: x.id,
      title: x.title,
      description: x.description,
      group: x.group,
      license: x.license,
    })),
  getExploreSource: async (id, refresh) => {
    const l = await Service.GetExploreSource(id, refresh ?? false);
    return {
      source: {
        id: l.source.id,
        title: l.source.title,
        description: l.source.description,
        group: l.source.group,
        license: l.source.license,
      },
      feeds: (l.feeds ?? []).map((f) => ({
        id: f.id,
        kind: f.kind as SubscriptionKind,
        url: f.url,
        title: f.title,
        siteUrl: f.siteURL,
        category: f.category,
        followed: f.followed,
      })),
      fetchedAt: String(l.fetchedAt),
      stale: l.stale,
    };
  },
  exploreDirectory: async (cursor) => {
    const p = await Service.ExploreDirectory(cursor ?? "");
    return {
      next: p.next,
      publications: (p.publications ?? []).map((x) => ({
        id: x.id,
        name: x.name,
        description: x.description,
        siteUrl: x.siteURL,
        address: x.address,
        followed: x.followed,
      })),
    };
  },
  followFeeds: (items, folder) =>
    Service.FollowFeeds(
      items.map(
        (i) =>
          new BoundSubscribeInput({
            kind: i.kind,
            url: i.url,
            title: i.title ?? "",
            folder: i.folder ?? "",
            limit: 0,
          }),
      ),
      folder,
    ),
  refreshFeeds: async (sourceIds) =>
    ((await Service.RefreshFeeds(sourceIds ?? [])) ?? []).map((r) => ({
      sourceId: r.sourceID,
      added: r.added,
      error: r.error,
    })),
  listFeedItems: async (q) =>
    (
      (await Service.ListFeedItems(
        new BoundFeedItemQuery({
          sourceID: q?.sourceId ?? "",
          folder: q?.folder ?? "",
          unreadOnly: q?.unreadOnly ?? false,
          limit: q?.limit ?? 0,
        }),
      )) ?? []
    ).map(toFeedItem),
  getFeedItem: async (sourceId, itemId) => {
    const x = await Service.GetFeedItem(sourceId, itemId);
    return { ...toFeedItem(x), content: x.content };
  },
  markFeedItem: (sourceId, itemId, read) => Service.MarkFeedItem(sourceId, itemId, read),
  getReactions: async (sourceId, itemId) =>
    toReactions(await Service.GetReactions(sourceId, itemId)),
  likeFeedItem: async (sourceId, itemId, identityId, like) =>
    toReactions(await Service.LikeFeedItem(sourceId, itemId, identityId, like)),
  replyToFeedItem: async (sourceId, itemId, identityId, text) => {
    const r = await Service.ReplyToFeedItem(sourceId, itemId, identityId, text);
    return { uri: r.uri, url: r.url };
  },
  markFeedItems: (items, read) =>
    Service.MarkFeedItems(
      items.map((i) => new BoundFeedItemRef({ sourceID: i.sourceId, itemID: i.itemId })),
      read,
    ),
  markFeedsRead: (sourceId, folder) => Service.MarkFeedsRead(sourceId, folder),
  markFeedsReadBefore: (sourceId, folder, before) =>
    Service.MarkFeedsReadBefore(sourceId, folder, before),
  setFeedOptions: (sourceId, o) => Service.SetFeedOptions(sourceId, new BoundFeedOptions({ ...o })),
  listCleanupPlans: async () =>
    ((await Service.ListCleanupPlans()) ?? []).map((p) => ({
      id: p.id,
      createdAt: goTime(p.createdAt),
      entries: p.entries,
    })),
  getCleanupPlan: async (id) => {
    const p = await Service.GetCleanupPlan(id);
    return {
      id: p.id,
      createdAt: goTime(p.createdAt),
      entries: (p.entries ?? []).map((e) => ({
        sourceId: e.sourceID,
        title: e.title,
        url: e.url,
        action: e.action as "remove" | "replace_address",
        reason: e.reason,
        newAddress: e.newAddress,
        keep: e.keep,
        review: e.review,
        problem: e.problem,
        evidence: (e.evidence ?? []).map((v) => ({
          kind: v.kind as "failing" | "moved" | "duplicate" | "stale",
          failingSince: goTime(v.failingSince),
          failures: v.failures,
          status: v.status,
          error: v.error,
          movedTo: v.movedTo,
          newestPost: goTime(v.newestPost),
          duplicateOf: v.duplicateOf ?? [],
        })),
      })),
    };
  },
  applyCleanupPlan: async (id, sourceIds) => {
    const r = await Service.ApplyCleanupPlan(id, sourceIds);
    return {
      removed: r.removed,
      replaced: r.replaced,
      skipped: (r.skipped ?? []).map((k) => ({
        sourceId: k.sourceID,
        title: k.title,
        reason: k.reason,
      })),
    };
  },
  discardCleanupPlan: (id) => Service.DiscardCleanupPlan(id),
  getReaderFilters: async () => {
    const f = await Service.GetReaderFilters();
    return { words: f.words ?? [], domains: f.domains ?? [], minHNPoints: f.minHNPoints ?? 0 };
  },
  saveReaderFilters: (f) => Service.SaveReaderFilters(new BoundReaderFilters({ ...f })),
  syncLibrary: async () => toLibrary(await Service.SyncLibrary()),
  getLibrarySyncState: async () => {
    const s = await Service.GetLibrarySyncState();
    return { pending: s.pending, revision: s.revision, conflicts: s.conflicts ?? [] };
  },
  resolveLibraryFiles: async (expectedRevision, choices) => {
    const s = await Service.ResolveLibraryFiles(
      expectedRevision,
      choices.map((x) => new BoundLibraryFileChoice({ path: x.path, choice: x.choice })),
    );
    return { pending: s.pending, revision: s.revision, conflicts: s.conflicts ?? [] };
  },
  listNotes: async () => {
    const x = await Service.ListNotes();
    return { notes: (x.notes ?? []).map(toNoteSummary), diagnostics: x.diagnostics ?? [] };
  },
  getNote: async (id) => toLibraryNote(await Service.GetNote(id)),
  createNote: async (input) =>
    toLibraryNote(
      await Service.CreateNote(
        new BoundNoteCreate({
          title: input.title ?? "",
          body: input.body ?? "",
          tags: input.tags ?? [],
        }),
      ),
    ),
  updateNote: async (id, expectedRevision, edit) =>
    toLibraryNote(
      await Service.UpdateNote(
        id,
        expectedRevision,
        new BoundNoteEdit({
          title: edit.title ?? null,
          body: edit.body ?? null,
          tags: edit.tags ?? null,
        }),
      ),
    ),
  deleteNote: (id, expectedRevision) => Service.DeleteNote(id, expectedRevision),
  listMaps: async () => Service.ListMaps(),
  getMap: async (id) => toMapView(await Service.GetMap(id)),
  createMap: async (input) => toMapView(await Service.CreateMap(input)),
  deleteMap: async (id, expectedRevision) => Service.DeleteMap(id, expectedRevision),
  refreshMap: async (id) => toMapView(await Service.RefreshMap(id)),
  exportMap: async (id) => ({ ...(await Service.ExportMap(id)) }),
  renderMap: async (id) => ({ ...(await Service.RenderMap(id)) }),
  editMap: async (id, expectedRevision, ops) =>
    toMapView(await Service.EditMap(id, expectedRevision, ops.map(toBoundMapOp))),
  saveMapLayout: async (id, expectedRevision, layout) =>
    toMapView(await Service.SaveMapLayout(id, expectedRevision, layout)),
  updateMapScope: async (id, expectedRevision, scope) =>
    toMapView(await Service.UpdateMapScope(id, expectedRevision, scope)),
  getScratchpad: async () => toLibraryNote(await Service.GetScratchpad()),
  saveScratchpad: async (expectedRevision, body) =>
    toLibraryNote(await Service.SaveScratchpad(expectedRevision, body)),
  extractScratchpad: async (input) => {
    const x = await Service.ExtractScratchpad(new BoundScratchpadExtract({ ...input }));
    return { note: toLibraryNote(x.note), scratchpad: toLibraryNote(x.scratchpad) };
  },
  tryExtractScratchpad: async (input): Promise<ScratchpadExtractionAttempt> => {
    const attempt = await Service.TryExtractScratchpad(new BoundScratchpadExtract({ ...input }));
    return {
      extraction: {
        note: toLibraryNote(attempt.extraction.note),
        scratchpad: toLibraryNote(attempt.extraction.scratchpad),
      },
      scratchpad: toLibraryNote(attempt.scratchpad),
      rejected: attempt.rejected,
      error: attempt.error,
    };
  },
  saveItem: async (input) =>
    toSaved(
      await Service.SaveItem(
        new BoundSaveItemInput({
          url: input.url,
          note: input.note ?? "",
          highlights: input.highlights ?? [],
          quotes: (input.quotes ?? []).map(
            (q) => new BoundQuoteInput({ text: q.text, note: q.note ?? "" }),
          ),
        }),
      ),
    ),
  listSaved: async () => (await Service.ListSaved()).map(toSavedSummary),
  getSaved: async (id) => toSaved(await Service.GetSaved(id)),
  updateSaved: async (id, e) =>
    toSaved(
      await Service.UpdateSaved(
        id,
        new BoundSavedItemEdit({
          note: e.note ?? null,
          copyText: e.copyText ?? null,
          highlights: e.highlights
            ? e.highlights.map(
                (h) => new BoundHighlight({ text: h.text, added: h.added, note: h.note ?? "" }),
              )
            : null,
        }),
      ),
    ),
  refetchCopy: async (id) => toSaved(await Service.RefetchCopy(id)),
  deleteSaved: (id) => Service.DeleteSaved(id),
  saveDraft: async (siteId, edit) => {
    const r = await Service.SaveDraft(siteId, toBoundEdit(edit));
    return { draft: toDraftRef(r.draft), changed: r.changed };
  },
  listDrafts: async (siteId) => (await Service.ListDrafts(siteId)).map(toDraftSummary),
  publish: async (siteId, draft, opts) => {
    const r = await Service.Publish(siteId, toBoundDraft(draft), {
      ...(opts?.atproto === undefined ? {} : { atproto: opts.atproto }),
      ...(opts?.message ? { message: opts.message } : {}),
      ...(opts?.crosspostText ? { crosspostText: opts.crosspostText } : {}),
      ...(opts?.crosspostAsk ? { crosspostAsk: opts.crosspostAsk } : {}),
    });
    return {
      mainRev: r.mainRev,
      entry: toRef(r.entry),
      ...(r.atproto ? { atproto: toOutcome(r.atproto) } : {}),
      ...(r.crosspost?.length ? { crosspost: r.crosspost.map(toCrossOutcome) } : {}),
      ...(r.queued ? { queued: true } : {}),
      ...(r.pushedHeld ? { pushedHeld: r.pushedHeld } : {}),
    };
  },
  getEntryAtproto: async (siteId, ref, rev) => {
    const r = await Service.GetEntryAtproto(siteId, new BoundEntryRef(ref), rev ?? "");
    return {
      enabled: r.enabled,
      optedIn: r.optedIn,
      ...(r.key ? { key: r.key } : {}),
      ...(r.mode ? { mode: r.mode === "explicit" ? ("explicit" as const) : ("all" as const) } : {}),
      ...(r.uri ? { uri: r.uri } : {}),
      ...(r.state ? { state: r.state as AtprotoState } : {}),
      ...(r.handle ? { handle: r.handle } : {}),
    };
  },
  getBlueskySettings: async (siteId) => toBlueskyStatus(await Service.GetBlueskySettings(siteId)),
  saveBlueskySettings: async (siteId, input) =>
    toBlueskyStatus(
      await Service.SaveBlueskySettings(
        siteId,
        BoundBlueskyInput.createFrom({ ...input, key: input.key ?? "" }),
      ),
    ),
  disableBluesky: (siteId) => Service.DisableBluesky(siteId),
  getEntryBluesky: async (siteId, ref) => {
    const r = await Service.GetEntryBluesky(siteId, new BoundEntryRef(ref));
    return {
      state:
        r.state === "posted" || r.state === "ready" || r.state === "signedout" ? r.state : "off",
      ...(r.post ? { post: { uri: r.post.uri, cid: r.post.cid, url: r.post.url } } : {}),
      ...(r.key ? { key: r.key } : {}),
    };
  },
  unlinkCrosspost: async (siteId, ref, dest) => {
    await Service.UnlinkCrosspost(siteId, new BoundEntryRef(ref), dest);
  },
  getEntryCrosspost: async (siteId, ref) => {
    const r = await Service.GetEntryCrosspost(siteId, new BoundEntryRef(ref));
    return {
      key: r.key,
      destinations: (r.destinations ?? []).map(toCrossDest),
    };
  },
  planCrosspost: async (siteId, refs, dests) =>
    toBulkPlan(
      await Service.PlanCrosspost(
        siteId,
        refs.map((r) => new BoundEntryRef(r)),
        dests ?? [],
      ),
    ),
  prepareSiteCopy: async (request: SiteCopyPrepareRequest) =>
    (await Service.PrepareSiteCopy(
      new BoundSiteCopyPrepareRequest(request),
    )) as unknown as SiteCopyPlan,
  reviewSiteCopy: async (request: SiteCopyReviewRequest) =>
    (await Service.ReviewSiteCopy(
      new BoundSiteCopyReviewRequest(request as unknown as Partial<BoundSiteCopyReviewRequest>),
    )) as unknown as SiteCopyReview,
  createSiteCopy: async (request: SiteCopyCreateRequest) =>
    (await Service.CreateSiteCopy(
      new BoundSiteCopyCreateRequest(request as unknown as Partial<BoundSiteCopyCreateRequest>),
    )) as unknown as SiteCopyResult,
  getSiteCopyOperation: async (operationId: string) =>
    (await Service.GetSiteCopyOperation(operationId)) as unknown as SiteCopyResult,
  planCatchUp: async (siteId, dest) => toBulkPlan(await Service.PlanCatchUp(siteId, dest)),
  listCrosspostStatus: async (siteId, collection) => {
    const r = await Service.ListCrosspostStatus(siteId, collection);
    const out: Record<string, CrossDest[]> = {};
    for (const [path, list] of Object.entries(r ?? {})) out[path] = (list ?? []).map(toCrossDest);
    return out;
  },
  enqueueCrosspost: async (siteId, items) =>
    toOutbox(
      await Service.EnqueueCrosspost(
        siteId,
        items.map((i) => new BoundOutboxItem({ ...i, ref: new BoundEntryRef(i.ref) })),
      ),
    ),
  getOutbox: async (siteId) => toOutbox(await Service.GetOutbox(siteId)),
  stopOutbox: async (siteId) => toOutbox(await Service.StopOutbox(siteId)),
  resumeOutbox: async (siteId) => toOutbox(await Service.ResumeOutbox(siteId)),
  retryOutbox: async (siteId, ids) => toOutbox(await Service.RetryOutbox(siteId, ids ?? [])),
  clearOutbox: async (siteId) => toOutbox(await Service.ClearOutbox(siteId)),
  discardOutboxJob: async (siteId, id) => toOutbox(await Service.DiscardOutboxJob(siteId, id)),
  previewCrosspost: async (siteId, draft) =>
    (await Service.PreviewCrosspost(siteId, toBoundDraft(draft))).map((p) => ({
      dest: p.dest,
      name: p.name,
      mode: p.mode === "auto" ? ("auto" as const) : ("explicit" as const),
      text: p.text,
      count: p.count,
      limit: p.limit,
      warnings: p.warnings ?? [],
      ...(p.blocked === "signedout" ? { blocked: "signedout" as const } : {}),
      skipped: p.skipped,
      ...(p.whole ? { whole: true } : {}),
      ...(p.images ? { images: p.images } : {}),
    })),
  countCrosspostText: async (dest, text) => {
    const c = await Service.CountCrosspostText(dest, text);
    return { count: c.count, limit: c.limit, over: c.over };
  },
  previewPostTemplate: async (siteId, input) => {
    const p = await Service.PreviewPostTemplate(siteId, new BoundPostTemplateInput(input));
    return { text: p.text, count: p.count, limit: p.limit, hasEntry: p.hasEntry, entry: p.entry };
  },
  previewBlueskyPost: async (siteId, ref) => {
    const p = await Service.PreviewBlueskyPost(siteId, new BoundEntryRef(ref));
    return {
      text: p.text,
      link: p.link,
      title: p.title,
      description: p.description,
      limit: p.limit,
      ...(p.image ? { image: p.image } : {}),
      ...(p.images?.length ? { images: p.images.map(toPostImage) } : {}),
    };
  },
  postToBluesky: async (siteId, ref, post) => {
    const p = await Service.PostToBluesky(siteId, new BoundEntryRef(ref), {
      ...post,
      images: !!post.images,
    });
    return { uri: p.uri, cid: p.cid, url: p.url };
  },
  retryAtproto: async (siteId, ref) =>
    toOutcome(await Service.RetryAtproto(siteId, new BoundEntryRef(ref))),
  discardDraft: (siteId, draft) => Service.DiscardDraft(siteId, toBoundDraft(draft)),
  restartDraft: async (siteId, draft, seenMain) =>
    toDraftRef(await Service.RestartDraft(siteId, toBoundDraft(draft), seenMain)),
  saveDirect: async (siteId, edit) => {
    const r = await Service.SaveDirect(siteId, toBoundEdit(edit));
    return {
      mainRev: r.mainRev,
      changed: r.changed,
      ...(r.atproto ? { atproto: toOutcome(r.atproto) } : {}),
    };
  },
  getPublished: async (siteId, ref) =>
    toEntry(await Service.GetPublished(siteId, new BoundEntryRef(ref))),
  addMedia: async (siteId, up) => {
    const r = await Service.AddMedia(
      siteId,
      new BoundMediaUpload({
        attachment: up.attachment ?? false,
        entry: new BoundEntryRef(up.entry),
        base: up.base,
        name: up.name,
        data: up.data,
        media: up.media ?? "",
      }),
    );
    return {
      url: r.url,
      path: r.path,
      width: r.width,
      height: r.height,
      ...(r.draft ? { draft: toDraftRef(r.draft) } : {}),
      ...(r.warnings?.length ? { warnings: [...r.warnings] } : {}),
      ...(r.boundTo ? { boundTo: r.boundTo } : {}),
    };
  },
  uploadMedia: async (siteId, up) => {
    const r = await Service.UploadMedia(
      siteId,
      new BoundMediaFileUpload({
        attachment: up.attachment ?? false,
        name: up.name,
        data: up.data,
        media: up.media ?? "",
        folder: up.folder ?? "",
      }),
    );
    return {
      url: r.url,
      path: r.path,
      width: r.width,
      height: r.height,
      ...(r.warnings?.length ? { warnings: [...r.warnings] } : {}),
    };
  },
  previewImageEdit: async (siteId, e) => {
    const r = await Service.PreviewImageEdit(
      siteId,
      BoundImageEdit.createFrom(JSON.parse(JSON.stringify(e))),
    );
    return {
      mime: r.mime,
      ext: r.ext,
      data: r.data,
      width: r.width,
      height: r.height,
      size: r.size,
      originalSize: r.originalSize,
    };
  },
  previewImageData: async (data, edit) => {
    const r = await Service.PreviewImageData(
      data,
      BoundMediaEdit.createFrom(JSON.parse(JSON.stringify(edit))),
    );
    return {
      mime: r.mime,
      ext: r.ext,
      data: r.data,
      width: r.width,
      height: r.height,
      size: r.size,
      originalSize: r.originalSize,
    };
  },
  saveImageEdit: async (siteId, e) => {
    const r = await Service.SaveImageEdit(
      siteId,
      BoundImageEdit.createFrom(JSON.parse(JSON.stringify(e))),
    );
    return { url: r.url, path: r.path, width: r.width, height: r.height };
  },
  convertImage: async (siteId, e) => {
    const r = await Service.ConvertImage(
      siteId,
      BoundImageEdit.createFrom(JSON.parse(JSON.stringify(e))),
    );
    return JSON.parse(JSON.stringify(r));
  },
  deleteMedia: async (siteId, paths) => {
    await Service.DeleteMedia(siteId, paths);
  },
  deleteStorageMedia: async (siteId, target, keys) => {
    await Service.DeleteStorageMedia(siteId, target, keys);
  },
  replaceMedia: async (siteId, up) => {
    const r = await Service.ReplaceMedia(
      siteId,
      new BoundMediaReplace({ path: up.path, data: up.data }),
    );
    return { url: r.url, path: r.path, width: r.width, height: r.height };
  },
  pdfThumbnail: async (siteId, target, name, revision) => {
    const r = await Service.PDFThumbnail(siteId, target, name, revision);
    return { mime: r.mime, data: r.data };
  },
  getMedia: async (siteId, ref, src) => {
    const r = await Service.GetMedia(siteId, new BoundEntryRef(ref), src);
    return { mime: r.mime, data: r.data };
  },
  listMedia: async (siteId, query) => {
    const page = await Service.ListMedia(siteId, new BoundMediaQuery(query));
    return {
      ...page,
      items: (page.items ?? []).map((item) => ({
        ...item,
        targets: item.targets ?? [],
        versions: item.versions ?? [],
        usage: item.usage ?? [],
        modified: item.modified ? String(item.modified) : undefined,
      })),
      targetStatuses: page.targetStatuses ?? [],
    };
  },
  saveMediaMetadata: async (siteId, edit) =>
    toDraftRef(
      await Service.SaveMediaMetadata(
        siteId,
        new BoundMediaMetadataEdit({
          ...edit,
          metadata: new BoundMediaMetadata(edit.metadata),
        }),
      ),
    ),
  mediaStatus: async (siteId) =>
    ((await Service.MediaStatus(siteId)) ?? []).map((t) => ({
      name: t.name,
      default: t.default,
      storage: t.storage === "s3" ? ("s3" as const) : ("repo" as const),
      input: t.input,
      output: t.output,
      inferred: t.inferred,
      ...(t.bucket ? { bucket: t.bucket } : {}),
      ...(t.endpoint ? { endpoint: t.endpoint } : {}),
      ...(t.boundTo ? { boundTo: t.boundTo } : {}),
    })),
  bindStorage: (siteId, media, storageId) => Service.BindStorage(siteId, media, storageId),
};

function toPostImage(i: { src: string; alt?: string; problem?: string }) {
  return {
    src: i.src,
    ...(i.alt ? { alt: i.alt } : {}),
    ...(i.problem ? { problem: i.problem } : {}),
  };
}
