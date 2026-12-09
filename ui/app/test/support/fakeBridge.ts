// An in-memory Bridge for tests and for running the interface without a core.
// It follows the core's contract (ADR 0011) closely enough to test screens:
// drafts per entry, stale bases refused, no-op saves reported. As in the core,
// an entry read from the publish branch has the branch's revision as its base
// (any commit to it changes every entry's base); conflicts compare the file.
import type {
  CleanupPlanView,
  CleanupResult,
  LocalFolder,
  HNThread,
  Highlight,
  ReaderFilters,
  ReactionState,
  Account,
  Bridge,
  FeedSettings,
  FeedStatus,
  Field,
  DraftRef,
  DraftSummary,
  Entry,
  EntryEdit,
  EntrySummary,
  RepositoryList,
  Schema,
  SignIn,
  SiteSummary,
  StorageIdentity,
  AtprotoIdentity,
  AtprotoSettings,
  BlueskySettings,
  CrossDest,
  CrossOutcome,
  BulkPlan,
  CrossCount,
  OutboxJob,
  OutboxState,
  CrossPreview,
  EntryBluesky,
  EntryCrosspost,
  FediverseIdentity,
  FediverseSettings,
  FediversePost,
  FediverseReply,
  FediverseCounts,
  EntryFediverse,
  MicropubIdentity,
  MicropubSettings,
  DeployConnection,
  DevtoIdentity,
  DevtoSettings,
  AtprotoOutcome,
  DeployStatus,
  DraftChanges,
  EntryRef,
  FieldValues,
  SEOStatus,
  SiteFile,
  LibraryStatus,
  LibraryNote,
  NoteCreate,
  NoteEdit,
  NoteList,
  MapCreate,
  MapExport,
  MapEdge,
  MapEdgeKind,
  MapGraph,
  MapGraphEdge,
  MapGraphNode,
  MapLayout,
  MapList,
  MapNode,
  MapOp,
  MapScope,
  MapView,
  ScratchpadExtract,
  ScratchpadExtraction,
  ScratchpadExtractionAttempt,
  LibrarySyncState,
  LibraryFileChoice,
  Subscription,
  FeedItem,
  SavedItem,
  HealthReport,
  FieldIssue,
  DraftCheck,
  EntryLinks,
  ExternalCheckStatus,
  Option,
  PreviewStatus,
  HeldChange,
  QueueItem,
  QueueStatus,
  SyncResult,
  PublishOptions,
  Link,
  SiteOverview,
  CloneProgress,
  SearchHit,
  LinkReport,
  MediaItem,
  TermCount,
  TermEdit,
} from "@omasiv/bridge";

/** The default commit message, as core/api builds it. */
const publishMessage = (path: string, files: number) =>
  `Publish ${path}` +
  (files === 2 ? " and 1 other file" : files > 2 ? ` and ${files - 1} other files` : "");

/** The collection name single files' drafts and published copies are kept under. */
const FILES = "_files";

export interface FakeSeed {
  sites?: SiteSummary[];
  /** probeLocalFolder reports commit.gpgsign on. */
  localSigning?: boolean;
  /** What probeLocalFolder adds to its usual answer (e.g. shallow: true). */
  localProbe?: Partial<LocalFolder>;
  /** What pickFolder returns; absent = null (cancelled). */
  pickedFolder?: string | null;
  /** Where saveExportFile "saves"; absent = the person cancels the dialog. */
  savePath?: string | null;
  /** The installed font families installedFonts returns. */
  installedFonts?: string[];
  /** Warnings the map renders carry, per format. */
  mapWarnings?: { svg?: string[]; mermaid?: string[] };
  /** saveExportFile fails with this message after the dialog. */
  saveError?: string;
  accounts?: Account[];
  storage?: StorageIdentity[];
  atproto?: AtprotoIdentity[];
  /** Site ID -> atproto settings, as if turned on. */
  atprotoSites?: Record<string, AtprotoSettings>;
  atprotoFailNext?: number;
  /** Fediverse accounts signed in on this device. */
  fediverse?: FediverseIdentity[];
  /** Site ID -> fediverse settings, as if turned on. */
  fediverseSites?: Record<string, FediverseSettings>;
  /** The dev.to account on this device. */
  devto?: DevtoIdentity;
  /** Site ID -> dev.to settings, as if turned on. */
  devtoSites?: Record<string, DevtoSettings>;
  /** Micropub accounts signed in on this device. */
  micropub?: MicropubIdentity[];
  /** Site ID -> Micropub settings, as if turned on. */
  micropubSites?: Record<string, MicropubSettings>;
  /** Site ID -> Bluesky cross-post settings, as if turned on. */
  blueskySites?: Record<string, BlueskySettings>;
  /** The server refuses the usual redirect: sign-in needs the pasted code. */
  fediverseNeedsCode?: boolean;
  repositories?: RepositoryList;
  schemas?: Record<string, Schema>;
  /** Site ID -> deploy status of the publish branch's newest commit. */
  deploys?: Record<string, Omit<DeployStatus, "rev">>;
  /** Site ID -> SEO status. Sites without one report a Hugo site with nothing set up. */
  seo?: Record<string, SEOStatus>;
  /** Site ID -> its feed. Sites without one report an unknown feed. */
  siteFeeds?: Record<string, FeedStatus>;
  /** siteId → path → entry as on the publish branch. */
  entries?: Record<string, Record<string, Entry>>;
  /** Feeds the fake internet serves, by address; subscribing fetches from here. */
  /** Hacker News discussions by story id, for getHNThread. */
  hnThreads?: Record<number, HNThread>;
  /** Readable copies of web pages by URL, for readArticle. */
  articles?: Record<string, { title: string; markdown: string }>;
  feeds?: Record<
    string,
    {
      kind?: "feed" | "bluesky" | "standard-site";
      title: string;
      siteUrl?: string;
      items: {
        id: string;
        title: string;
        url?: string;
        author?: string;
        published: string;
        enclosure?: FeedItem["enclosure"];
        summary?: string;
        content?: string;
      }[];
    }
  >;
  /** Subscriptions already followed (their feeds must be in `feeds`). */
  subscriptions?: { url: string; folder?: string; title?: string }[];
  /** Cleanup plans waiting in the inbox. An entry with a problem cannot be applied. */
  cleanupPlans?: CleanupPlanView[];
  /** Explore: curated lists, by source id, and the directory's pages (the first is "", the others are keyed by cursor). */
  explore?: {
    sources?: {
      id: string;
      title: string;
      description?: string;
      group?: string;
      stale?: boolean;
      feeds: { title: string; url: string; siteUrl?: string; category?: string }[];
    }[];
    directory?: Record<
      string,
      {
        publications: { name: string; description?: string; siteUrl: string; address: string }[];
        next?: string;
      }
    >;
  };
  /** Reactions: posts (by item id) the device already liked, and the text a reply to refuse. */
  likedPosts?: string[];
  /** Posts with no Bluesky post behind them (a Standard.site document without a link), by item id. */
  unlinkedPosts?: string[];
  /** A Reader repository already set up. */
  readerRepo?: { repoUrl: string; branch: string; accountId?: string };
  /** A library already set up. */
  library?: { repoUrl: string; branch: string; accountId?: string };
  /** Saved items in the library, newest first. */
  saved?: SavedItem[];
  mediaItems?: Record<string, MediaItem[]>;
}

type Method = keyof Bridge;

export type FakeBridge = Bridge & {
  calls: { method: string; args: unknown[] }[];
  fail(method: Method, err: Error, times?: number): void;
  /** Holds the next call to method until the returned function is called. */
  hold(method: Method): () => void;
  resolveSignIn(id: string): void;
  expireSignIn(id: string): void;
  /** Another device changes the published entry (visible to the next read). */
  editMainElsewhere(siteId: string, path: string, fields: Record<string, unknown>): void;
  /** Another device saves to the entry's draft. */
  editDraftElsewhere(siteId: string, path: string, fields: Record<string, unknown>): void;
  /** The report checkHealth returns next (default: nothing to fix). */
  setHealth(report: HealthReport): void;
  /** The report checkLinks returns next (default: no links). */
  setLinks(report: LinkReport): void;
  /** Replies and counts the fake instance has for an entry's post. */
  setFediverseReplies(
    siteId: string,
    ref: EntryRef,
    replies: FediverseReply[],
    counts?: Partial<FediverseCounts>,
  ): void;
  /** The instance deletes an entry's post. */
  deleteFediversePost(siteId: string, ref: EntryRef): void;
  /** A post the server has whose link never reached the entry (the write-back failed). */
  setFediverseUnlinked(siteId: string, ref: EntryRef): void;
  /** Another device's sign-in is gone: the account stays listed but its session is refused. */
  revokeFediverse(id: string): void;
  /** Keeps the Outbox's jobs waiting (true) or lets them send as soon as they are queued (false). */
  holdOutbox(siteId: string, hold?: boolean): void;
  /** Sends every waiting job of the site's Outbox now, in order. */
  runOutbox(siteId: string): Promise<void>;
  /** Progress shown by externalCheckStatus while a check runs. */
  setExternalProgress(siteId: string, done: number, total: number): void;
  /** Ends the running external check; the report is replaced when one is given. */
  finishExternalCheck(report?: LinkReport): void;
  /** No connection: sync rejects with an offline error and publish waits as a request. */
  setOffline(on: boolean): void;
  /** Replaces the queue listQueue returns for a site (default: the publishes waiting, derived). */
  setQueue(siteId: string, queue: QueueStatus): void;
  /** Replaces the site's waiting changes (ADR 0062); saveDirect adds to them, pushHeld and publish send them. */
  setHeld(siteId: string, held: HeldChange[]): void;
  /** Tells the held-changes listeners for a site that its waiting changes moved (what the core announces). */
  emitHeldChanged(siteId: string): void;
  /** Tells the Outbox listeners for a site that its Outbox moved (what the core announces). */
  emitOutboxChanged(siteId: string): void;
  /** Tells the external-check listeners for a site that its pass moved (what the core announces). */
  emitExternalCheckChanged(siteId: string): void;
  /** Tells the deploy listeners for a site that the watcher read it again (what the core announces). */
  emitDeploysChanged(siteId: string): void;
  /** Tells the feed listeners that the watcher's check brought news (what the core announces). */
  emitFeedsChanged(): void;
  /** What validateEntry returns for an entry (by path); default: no issues. */
  setValidation(path: string, issues: FieldIssue[]): void;
  /** What checkDraft returns for a draft's entry (default: nothing to fix). */
  setDraftCheck(ref: EntryRef, check: DraftCheck): void;
  /** Where startPreview leads for a site (default: ready at http://127.0.0.1:4321). */
  setPreviewOutcome(siteId: string, status: PreviewStatus): void;
  /** The records dataRefOptions returns for a data file (any key). */
  setDataRefOptions(file: string, options: Option[]): void;
  /** What entryLinks returns for an entry. */
  setEntryLinks(ref: EntryRef, links: EntryLinks): void;
  /** What entryHeadings returns for an entry. */
  setHeadings(ref: EntryRef, headings: string[]): void;
  /** Images stored, by repo path (draft ones included). */
  images(siteId: string): Record<string, { data: string; draftOf?: string }>;
  /** Files written through saveExportFile, in order. */
  savedFiles: { suggestedName: string; kind: "svg" | "mermaid"; data: string; name: string }[];
  /** Mind maps: what discovery finds in a map's scope now (a refresh stores it, as the core does). */
  maps: {
    seedDiscovered(id: string, layer: { nodes: MapNode[]; edges: MapEdge[] }): void;
    /** The layout as stored, including positions of nodes the graph does not show. */
    storedLayout(id: string): MapLayout;
  };
};

const imageMime = (b64: string): string => {
  let head = "";
  try {
    head = atob(b64.slice(0, 16));
  } catch {
    return "";
  }
  if (head.startsWith("\xFF\xD8\xFF")) return "image/jpeg";
  if (head.startsWith("\x89PNG")) return "image/png";
  if (head.startsWith("GIF8")) return "image/gif";
  return "";
};

interface Draft {
  entry: Entry;
  updatedAt: string;
  isNew: boolean;
  /** The published entry's base when the draft started; "" for new entries. */
  mainBase: string;
  /** The draft deletes the entry, or moves it here from `from`. */
  action?: "delete" | "move";
  from?: string;
  /** A single file's draft: the file's name. */
  file?: string;
}

const conflict = (kind: "stale" | "path" | "has-draft", path: string, msg: string) =>
  new Error(`${msg} [conflict:${kind}:${path}]`);

const clone = <T>(v: T): T => structuredClone(v);
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

export function sampleSeed(): FakeSeed {
  const site: SiteSummary = {
    id: "site1",
    name: "octocat/site",
    host: "github.com",
    repoUrl: "https://github.com/octocat/site.git",
    branch: "main",
    lastSync: "2026-11-16T10:00:00Z",
    accountId: "acc1",
  };
  const entry = (path: string, title: string, date: string, body: string): Entry => ({
    ref: { collection: "posts", path },
    slug: path.split("/").pop()!.replace(/\.md$/, ""),
    fields: { title, date },
    keys: ["title", "date"],
    body,
    format: "yaml-frontmatter",
    source: "main",
    base: "rev1",
    readOnly: false,
  });
  return {
    sites: [site],
    accounts: [
      {
        id: "acc1",
        host: "github.com",
        kind: "github",
        username: "octocat",
        label: "octocat",
        createdAt: "2026-11-16T09:00:00Z",
        auth: "github-app",
        remoteId: "42",
      },
    ],
    repositories: {
      repositories: [],
      installUrl: "https://github.com/apps/test/installations/new",
      truncated: false,
    },
    schemas: {
      site1: {
        source: "omasiv.yml",
        sourcePath: "omasiv.yml",
        media: [{ name: "default", input: "static/images", output: "/images", storage: "repo" }],
        files: [
          {
            name: "site",
            label: "Site",
            path: "hugo.toml",
            format: "toml",
            fields: [{ name: "title", label: "Title", type: "string" }],
          },
          {
            name: "about",
            label: "About",
            path: "content/about.md",
            format: "yaml-frontmatter",
            fields: [
              { name: "title", label: "Title", type: "string" },
              { name: "body", type: "markdown" },
            ],
          },
        ],
        collections: [
          {
            name: "posts",
            label: "Posts",
            path: "content/posts",
            filename: "{slug}.md",
            urlGuess: "/posts/{slug}/",
            format: "yaml-frontmatter",
            fields: [
              { name: "title", label: "Title", type: "string", required: true },
              { name: "date", type: "date" },
              { name: "body", type: "markdown" },
            ],
          },
          {
            name: "pages",
            path: "content/pages",
            filename: "{slug}.md",
            format: "yaml-frontmatter",
            fields: [{ name: "title", type: "string" }],
          },
        ],
      },
    },
    entries: {
      site1: {
        "content/posts/hello.md": entry(
          "content/posts/hello.md",
          "Hello",
          "2026-01-05",
          "\nHello body.\n",
        ),
        "content/posts/older.md": entry("content/posts/older.md", "Older", "2025-06-01", "Old.\n"),
        "hugo.toml": {
          ...entry("hugo.toml", "My blog", "", ""),
          ref: { collection: FILES, path: "hugo.toml" },
          slug: "site",
          fields: { title: "My blog" },
          keys: ["title"],
        },
      },
    },
  };
}

/** A collection posts (by hand with "explicit", on publish with "auto"). */
const postsOn = (mode?: string) => mode === "explicit" || mode === "auto";

function normalizeFakeTags(tags: string[]): string[] {
  const out: string[] = [];
  const seen = new Set<string>();
  for (const raw of tags) {
    const tag = raw.trim();
    const key = tag.toLocaleLowerCase();
    if (tag && !seen.has(key)) {
      seen.add(key);
      out.push(tag);
    }
  }
  return out;
}

function hasUnclosedFence(body: string): boolean {
  let marker = "";
  let length = 0;
  for (const raw of body.split("\n")) {
    const line = raw.replace(/\r$/, "");
    const trimmed = line.replace(/^ +/, "");
    const indent = line.length - trimmed.length;
    const match = /^(`{3,}|~{3,})(.*)$/.exec(trimmed);
    if (indent > 3 || !match) continue;
    const ticks = match[1]!;
    const rest = match[2]!;
    if (!marker) {
      if (ticks[0] === "`" && rest.includes("`")) continue;
      marker = ticks[0]!;
      length = ticks.length;
    } else if (ticks[0] === marker && ticks.length >= length && !rest.trim()) {
      marker = "";
      length = 0;
    }
  }
  return marker !== "";
}

// Mind maps in the fake: the author layer (nodes, edges, exclusions, annotations, layout, scope)
// and the discovered layer. The core's revision hashes map.yml and layout.yml; the fake bumps
// one counter on each write, and refresh leaves it alone, as the core does.
interface FakeDiscovered {
  nodes: MapNode[];
  edges: MapEdge[];
}

interface FakeMap {
  id: string;
  title: string;
  purpose: string;
  scope: MapScope;
  revision: string;
  updated: string;
  nodes: MapNode[];
  edges: MapEdge[];
  exclusions: string[];
  dismissed: string[];
  annotations: Record<string, string>;
  layout: MapLayout;
  /** What discovery finds now; set by the tests. */
  found: FakeDiscovered;
  /** The discovered layer as of the last refresh or scope change. */
  discovered: FakeDiscovered;
  /** The renders stored by the last export, as one string; unset before the first export. */
  rendered?: string;
}

const cmp = (a: string, b: string) => (a < b ? -1 : a > b ? 1 : 0);
const mapEdgeId = (e: Pick<MapEdge, "from" | "to" | "kind">) => `${e.from}|${e.to}|${e.kind}`;
const mapInvalid = (detail: string) => new Error(`map edit is invalid: ${detail}`);

/** The layout as the core stores it: version 1, positions in key order. */
const storedLayout = (l: MapLayout): MapLayout => ({
  version: 1,
  positions: Object.fromEntries(Object.entries(l.positions ?? {}).sort(([a], [b]) => cmp(a, b))),
  view: { x: l.view.x, y: l.view.y, zoom: l.view.zoom },
});

/** Positions and the view must be finite numbers, as the core checks before it writes. */
const checkFiniteLayout = (l: MapLayout) => {
  const check = (v: number, what: string) => {
    if (!Number.isFinite(v)) throw mapInvalid(`${what} must be a finite number`);
  };
  for (const [key, p] of Object.entries(l.positions ?? {})) {
    check(p.x, `position x of ${key}`);
    check(p.y, `position y of ${key}`);
  }
  check(l.view.x, "view x");
  check(l.view.y, "view y");
  check(l.view.zoom, "view zoom");
};

/** The parts of a map that an edit can change, as a comparable string. */
const authorState = (m: FakeMap): string =>
  JSON.stringify([m.nodes, m.edges, m.exclusions, m.dismissed, m.annotations, m.layout.positions]);

/** Re-keys an edge ID's endpoints, as the core does when a node is relinked. */
const rekeyEdgeId = (id: string, oldKey: string, newKey: string): string => {
  const [from = "", to = "", kind = ""] = id.split("|");
  const swap = (k: string) => (k === oldKey ? newKey : k);
  return mapEdgeId({ from: swap(from), to: swap(to), kind: kind as MapEdgeKind });
};

const normalizeMapScope = (s: MapScope): MapScope =>
  clone({
    sites: (s.sites ?? []).map((x) => ({ siteId: x.siteId, collections: x.collections ?? [] })),
    library: { notes: !!s.library?.notes, saved: !!s.library?.saved },
    tags: s.tags ?? [],
    seeds: s.seeds ?? [],
  });

/** The map as drawn: discovered and manual nodes and edges merged, exclusions applied, layout attached. */
/** Small canned renders of a map: its title and nodes. */
function fakeMapRenders(m: FakeMap): { svg: string; mermaid: string } {
  const nodes = fakeMapGraph(m).nodes;
  return {
    svg: `<svg xmlns="http://www.w3.org/2000/svg"><title>${m.title}</title><!-- ${nodes.length} nodes --></svg>\n`,
    mermaid: `%% ${m.title}\nflowchart LR\n${nodes.map((n, i) => `  n${i + 1}["${n.title}"]`).join("\n")}\n`,
  };
}

function fakeMapGraph(m: FakeMap): MapGraph {
  const nodes = new Map<string, MapGraphNode>();
  for (const n of m.discovered.nodes)
    nodes.set(n.key, { ...n, missing: false, manual: false, x: null, y: null });
  for (const n of m.nodes)
    nodes.set(n.key, { ...n, missing: false, manual: true, x: null, y: null });
  for (const [key, n] of nodes) {
    const p = m.layout.positions[key];
    if (p) {
      n.x = p.x;
      n.y = p.y;
    }
  }
  const excluded: MapEdge[] = [];
  const edges: MapGraphEdge[] = [];
  for (const e of m.discovered.edges) {
    const id = mapEdgeId(e);
    if (m.exclusions.includes(id)) {
      excluded.push(clone(e));
      continue;
    }
    edges.push({
      ...clone(e),
      label: m.annotations[id] ?? "",
      manual: false,
      annotated: id in m.annotations,
      vanished: false,
      excluded: false,
    });
  }
  // An annotated edge discovery no longer finds stays on the map, marked vanished, unless the
  // author excluded or dismissed it.
  const found = new Set(m.discovered.edges.map(mapEdgeId));
  for (const [id, label] of Object.entries(m.annotations)) {
    if (found.has(id) || m.exclusions.includes(id) || m.dismissed.includes(id)) continue;
    const [from = "", to = "", kind = ""] = id.split("|");
    edges.push({
      from,
      to,
      kind: kind as MapEdgeKind,
      reason: "",
      label,
      manual: false,
      annotated: true,
      vanished: true,
      excluded: false,
    });
  }
  for (const e of m.edges)
    edges.push({ ...clone(e), manual: true, annotated: false, vanished: false, excluded: false });
  return {
    nodes: [...nodes.values()].sort((a, b) => cmp(a.key, b.key)),
    edges: edges.sort((a, b) => cmp(mapEdgeId(a), mapEdgeId(b))),
    excluded: excluded.sort((a, b) => cmp(mapEdgeId(a), mapEdgeId(b))),
    view: clone(m.layout.view),
    truncated: false,
    warnings: [],
  };
}

const mapViewOf = (m: FakeMap): MapView =>
  clone({
    id: m.id,
    title: m.title,
    purpose: m.purpose,
    revision: m.revision,
    scope: m.scope,
    graph: fakeMapGraph(m),
    diagnostics: [],
  });

/** Applies ops in order to m, which the caller passes as a copy: a throw leaves the stored map alone. */
function applyMapOps(m: FakeMap, ops: MapOp[], newPlanKey: () => string): void {
  const manualNode = (key: string) => m.nodes.findIndex((n) => n.key === key);
  const manualEdge = (e: MapEdge) => m.edges.findIndex((x) => x.from === e.from && x.to === e.to);
  const discoveredEdge = (e: MapEdge | null | undefined): MapEdge => {
    if (!e) throw mapInvalid("this op needs an edge");
    if (e.kind === "manual")
      throw mapInvalid(
        `edge ${e.from} -> ${e.to} is a manual edge; this op needs a discovered edge`,
      );
    return e;
  };
  for (const op of ops) {
    switch (op.op) {
      case "addNode": {
        const n = op.node;
        if (!n) throw mapInvalid("addNode needs a node");
        const key = n.key || (n.type === "plan" ? newPlanKey() : "");
        if (!key) throw mapInvalid(`a ${n.type} node needs a key`);
        if (manualNode(key) >= 0) throw mapInvalid(`node "${key}" is already on the map`);
        m.nodes.push({ ...n, key });
        break;
      }
      case "removeNode": {
        const key = op.key ?? "";
        const i = manualNode(key);
        if (i < 0) throw mapInvalid(`"${key}" is not a manual node on this map`);
        m.nodes.splice(i, 1);
        m.edges = m.edges.filter((e) => e.from !== key && e.to !== key);
        break;
      }
      case "updateNode": {
        const n = op.node;
        if (!n) throw mapInvalid("updateNode needs a node");
        const key = op.key || n.key;
        const i = manualNode(key);
        if (i < 0) throw mapInvalid(`node "${key}" is not a manual node on this map`);
        if (m.nodes[i]!.type !== n.type)
          throw mapInvalid(
            `node "${key}" cannot change type from ${m.nodes[i]!.type} to ${n.type}`,
          );
        m.nodes[i] = { ...n, key };
        break;
      }
      case "addEdge": {
        const e = op.edge;
        if (!e) throw mapInvalid("addEdge needs an edge");
        if (manualEdge(e) >= 0) throw mapInvalid(`edge ${e.from} -> ${e.to} is already on the map`);
        m.edges.push({ ...clone(e), kind: "manual" });
        break;
      }
      case "removeEdge": {
        const e = op.edge;
        if (!e) throw mapInvalid("removeEdge needs an edge");
        const i = manualEdge(e);
        if (i < 0) throw mapInvalid(`no manual edge ${e.from} -> ${e.to} to remove`);
        m.edges.splice(i, 1);
        break;
      }
      case "excludeEdge": {
        const id = mapEdgeId(discoveredEdge(op.edge));
        if (!m.exclusions.includes(id)) m.exclusions = [...m.exclusions, id].sort(cmp);
        break;
      }
      case "restoreEdge": {
        const id = mapEdgeId(discoveredEdge(op.edge));
        m.exclusions = m.exclusions.filter((x) => x !== id);
        break;
      }
      case "annotateEdge": {
        const e = op.edge;
        if (!e) throw mapInvalid("annotateEdge needs an edge");
        const text = op.text ?? "";
        if (e.kind === "manual") {
          const i = manualEdge(e);
          if (i < 0) throw mapInvalid(`no manual edge ${e.from} -> ${e.to} to annotate`);
          m.edges[i]!.label = text;
        } else if (text) {
          m.annotations[mapEdgeId(e)] = text;
        } else {
          delete m.annotations[mapEdgeId(e)];
        }
        break;
      }
      case "dismissEdge": {
        const e = op.edge;
        if (!e) throw mapInvalid("dismissEdge needs an edge");
        const id = mapEdgeId(e);
        if (!m.dismissed.includes(id)) m.dismissed = [...m.dismissed, id].sort(cmp);
        delete m.annotations[id];
        break;
      }
      case "relinkNode": {
        const key = op.key ?? "";
        const newKey = op.newKey ?? "";
        if (!key || !newKey) throw mapInvalid("relinkNode needs a key and a newKey");
        if (key === newKey) throw mapInvalid("relink needs two different keys");
        const i = manualNode(key);
        if (i < 0) throw mapInvalid(`node "${key}" is not a manual node on this map`);
        if (manualNode(newKey) >= 0) throw mapInvalid(`node "${newKey}" is already on the map`);
        m.nodes[i] = { ...m.nodes[i]!, key: newKey };
        const swap = (k: string) => (k === key ? newKey : k);
        m.edges = m.edges.map((e) => ({ ...e, from: swap(e.from), to: swap(e.to) }));
        m.exclusions = [...new Set(m.exclusions.map((id) => rekeyEdgeId(id, key, newKey)))].sort(
          cmp,
        );
        m.dismissed = [...new Set(m.dismissed.map((id) => rekeyEdgeId(id, key, newKey)))].sort(cmp);
        m.annotations = Object.fromEntries(
          Object.entries(m.annotations).map(([id, text]) => [rekeyEdgeId(id, key, newKey), text]),
        );
        const p = m.layout.positions[key];
        if (p) {
          m.layout.positions[newKey] = p;
          delete m.layout.positions[key];
        }
        break;
      }
      default:
        throw mapInvalid(`unknown op "${op.op}"`);
    }
  }
}

export function createFakeBridge(seed: FakeSeed = {}): FakeBridge {
  const savedFiles: FakeBridge["savedFiles"] = [];
  const fakeWarnings = () => ({
    warnings: [...(seed.mapWarnings?.svg ?? []), ...(seed.mapWarnings?.mermaid ?? [])],
    svgWarnings: [...(seed.mapWarnings?.svg ?? [])],
    mermaidWarnings: [...(seed.mapWarnings?.mermaid ?? [])],
  });
  const mediaItems = clone(seed.mediaItems ?? {});
  let sites = clone(seed.sites ?? []);
  const localSigning = seed.localSigning ?? false;
  let accounts = clone(seed.accounts ?? []);
  const schemas = clone(seed.schemas ?? {});
  const feeds = clone(seed.siteFeeds ?? {});
  const seo = clone(seed.seo ?? {});
  const liveUrls: Record<string, string> = {};
  const deployLinks: Record<string, import("@omasiv/bridge").DeployHostLink> = {};
  // Deploy tokens: "good-token" reads acc1, "good-token-2" reads acc2.
  let deployConns: DeployConnection[] = [];
  const buildMarkers: Record<string, import("@omasiv/bridge").BuildMarker> = {};
  const defaultSeo = (): SEOStatus => ({
    generator: "hugo",
    siteUrl: "https://blog.example.com/",
    sitemap: { state: "on", how: "Hugo's built-in sitemap", path: "/sitemap.xml", can: true },
    robots: {
      state: "none",
      how: "Hugo can make one (enableRobotsTXT)",
      path: "/robots.txt",
      can: true,
    },
    social: {
      state: "none",
      how: "no sharing tags were found in the site's templates; the app can add them to layouts/_default/baseof.html",
      can: true,
    },
    fields: [
      {
        collection: "posts",
        missing: [
          { name: "description", label: "Description", type: "text" },
          { name: "images", label: "Images", type: "list", of: "image" },
        ],
      },
    ],
    recommended: [
      { name: "description", label: "Description", type: "text" },
      { name: "images", label: "Images", type: "list", of: "image" },
    ],
    key: "on|none|none|https://blog.example.com/",
  });
  const overviewCache: Record<string, Pick<SiteOverview, "health" | "deploy">> = {};
  const cloneListeners = new Map<string, Set<(progress: CloneProgress) => void>>();
  // held and Outbox change listeners by site, as the core's events reach the page
  const changeListeners = (
    map: Map<string, Set<() => void>>,
    siteId: string,
    callback: () => void,
  ) => {
    const listeners = map.get(siteId) ?? new Set();
    listeners.add(callback);
    map.set(siteId, listeners);
    return () => {
      listeners.delete(callback);
      if (!listeners.size) map.delete(siteId);
    };
  };
  const heldListeners = new Map<string, Set<() => void>>();
  const outboxListeners = new Map<string, Set<() => void>>();
  const externalListeners = new Map<string, Set<() => void>>();
  const deployListeners = new Map<string, Set<() => void>>();
  const feedListeners = new Set<() => void>();
  const announceExternal = (siteId: string) => externalListeners.get(siteId)?.forEach((cb) => cb());
  const activity: import("@omasiv/bridge").ActivityItem[] = [];
  const main = clone(seed.entries ?? {});
  let library: LibraryStatus | null = seed.library
    ? {
        set: true,
        repoUrl: seed.library.repoUrl,
        branch: seed.library.branch,
        accountId: seed.library.accountId ?? "",
        lastSync: new Date().toISOString(),
      }
    : null;
  let readerRepo: LibraryStatus | null = seed.readerRepo
    ? {
        set: true,
        repoUrl: seed.readerRepo.repoUrl,
        branch: seed.readerRepo.branch,
        accountId: seed.readerRepo.accountId ?? "",
        lastSync: new Date().toISOString(),
      }
    : null;
  const needReaderRepo = () => {
    if (!readerRepo) throw new Error("api: no reader repository set up");
  };
  type FakeFeedItem = {
    id: string;
    title: string;
    url?: string;
    author?: string;
    published: string;
    summary?: string;
    content?: string;
    enclosure?: FeedItem["enclosure"];
  };
  const fakeSubs: Subscription[] = [];
  let cleanupPlans: CleanupPlanView[] = clone(seed.cleanupPlans ?? []);
  let replacedN = 0;
  const fakeItems = new Map<string, (FakeFeedItem & { read: boolean })[]>();
  const followFake = (url: string, folder = "", title = "") => {
    const feed = seed.feeds?.[url];
    if (!feed) throw new Error("api: subscribe: not a feed");
    const id = `src-${fakeSubs.length + 1}`;
    const sub: Subscription = {
      id,
      kind: feed.kind ?? "feed",
      url,
      title: title || feed.title,
      siteUrl: feed.siteUrl ?? "",
      folder,
      unread: 0,
      lastFetch: new Date().toISOString(),
      error: "",
      errorStatus: 0,
      lastPost:
        feed.items
          .map((i) => i.published)
          .sort()
          .at(-1) ?? "",
      options: { paused: false, everyMinutes: 0, readable: false },
    };
    fakeSubs.push(sub);
    fakeItems.set(
      id,
      feed.items.map((i) => ({ ...i, read: false })),
    );
    return sub;
  };
  const likedPosts = new Set(seed.likedPosts ?? []);
  const replies: string[] = [];
  const reactionsFor = (sourceId: string, itemId: string): ReactionState => {
    const sub = fakeSubs.find((x) => x.id === sourceId);
    if (!sub) throw new Error("not found");
    const identities = clone(atproto).map((x) => ({ ...x, canReact: x.canReact ?? true }));
    const base = {
      liked: likedPosts.has(itemId),
      canReact: identities.some((x) => x.canReact),
      identities,
    };
    if (sub.kind === "feed")
      return {
        ...base,
        available: false,
        reason: "Likes and replies work on Bluesky and Standard.site posts.",
      };
    if (seed.unlinkedPosts?.includes(itemId))
      return {
        ...base,
        available: false,
        reason: "This post has no Bluesky post to like or reply to.",
      };
    return { ...base, available: true, reason: "" };
  };
  for (const s of seed.subscriptions ?? []) followFake(s.url, s.folder, s.title);
  let filters: ReaderFilters = { words: [], domains: [], minHNPoints: 0 };
  const muted = (i: FakeFeedItem) => {
    const text = `${i.title}\n${i.summary ?? ""}`.toLowerCase();
    if (
      filters.words.some((w) =>
        new RegExp(`(^|\\W)${w.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")}($|\\W)`, "i").test(text),
      )
    )
      return true;
    let host = "";
    try {
      host = new URL(i.url ?? "").hostname.replace(/^www\./, "");
    } catch {
      /* no link */
    }
    return !!host && filters.domains.some((d) => host === d || host.endsWith(`.${d}`));
  };
  const withUnread = (s: Subscription): Subscription => ({
    ...s,
    unread: (fakeItems.get(s.id) ?? []).filter((i) => !i.read && !muted(i)).length,
  });
  const toFeedItem = (s: Subscription, i: FakeFeedItem & { read: boolean }): FeedItem => ({
    id: i.id,
    sourceId: s.id,
    sourceTitle: s.title,
    title: i.title,
    url: i.url ?? "",
    author: i.author ?? "",
    published: i.published,
    summary: i.summary ?? "",
    read: i.read,
    words: (i.content || i.summary || "").split(/\s+/).filter(Boolean).length,
    points: Number((i.summary ?? "").match(/Points:\s*(\d+)/)?.[1] ?? 0),
    comments: "",
    tags: [],
    votes: 0,
    replies: 0,
    image: (i.content ?? "").match(/!\[[^\]]*\]\(([^)\s]+)/)?.[1] ?? "",
    ...(i.enclosure ? { enclosure: i.enclosure } : {}),
  });
  const fakeItem = (sourceId: string, itemId: string) => {
    const s = fakeSubs.find((x) => x.id === sourceId);
    const i = fakeItems.get(sourceId)?.find((x) => x.id === itemId);
    if (!s || !i) throw new Error("not found");
    return { s, i };
  };
  let saved: SavedItem[] = clone(seed.saved ?? []);
  let savedSeq = 0;
  let libraryNotes: LibraryNote[] = [];
  let noteSeq = 0;
  let noteRevision = 0;
  let fakeScratchpad: LibraryNote | null = null;
  const extractionOperations = new Map<string, { payload: string; noteId: string }>();
  let fakeMaps: FakeMap[] = [];
  let mapSeq = 0;
  let planSeq = 0;
  let mapRevisionSeq = 0;
  const mapOf = (id: string): FakeMap => {
    const m = fakeMaps.find((x) => x.id === id);
    if (!m) throw new Error("map not found");
    return m;
  };
  const checkMapRevision = (m: FakeMap, expectedRevision: string) => {
    if (m.revision !== expectedRevision)
      throw new Error("map changed elsewhere since it was opened");
  };
  const bumpMap = (m: FakeMap) => {
    m.revision = `map-r${++mapRevisionSeq}`;
    m.updated = now();
  };
  const needLibrary = () => {
    if (!library) throw new Error("api: no library set up");
  };
  const savedItem = (id: string): SavedItem => {
    const it = saved.find((x) => x.id === id);
    if (!it) throw new Error(`saved item ${id}: not found`);
    return it;
  };
  const drafts: Record<string, Record<string, Draft>> = {};
  const failures = new Map<Method, { err: Error; times: number }>();
  const holds = new Map<Method, Promise<void>>();
  const signIns = new Map<
    string,
    { host?: string; resolve(a: Account): void; reject(e: Error): void; done?: Account | Error }
  >();
  const calls: FakeBridge["calls"] = [];
  let health: HealthReport | undefined;
  let linkReport: LinkReport | undefined;
  const externalRuns: Record<string, ExternalCheckStatus> = {};
  const headings: Record<string, string[]> = {};
  const entryLinks: Record<string, EntryLinks> = {};
  const dataRefs: Record<string, Option[]> = {};
  const draftChecks: Record<string, DraftCheck> = {};
  const validations: Record<string, FieldIssue[]> = {};
  const unsynced = new Set<string>(); // "<site>:<draft>": saved on this device, not sent to the host yet
  let offline = false;
  const queues: Record<string, QueueStatus> = {};
  const held: Record<string, HeldChange[]> = {};
  const heldOf = (siteId: string) => (held[siteId] ??= []);
  const visibleHeld = (siteId: string) => heldOf(siteId).filter((h) => !h.quiet).length;
  const requests: Record<
    string,
    { draft: DraftRef; opts?: PublishOptions; title: string; at: string }[]
  > = {};
  const saveHistory: Record<string, "each" | "squash"> = {};
  const stoppedPreview = (): PreviewStatus => ({ state: "stopped", needs: [], limits: [] });
  const previews: Record<string, PreviewStatus> = {};
  const previewOutcomes: Record<string, PreviewStatus> = {};
  const imgs: Record<string, Record<string, { data: string; draftOf?: string }>> = {};
  const imagesOf = (siteId: string) => (imgs[siteId] ??= {});
  let storage: StorageIdentity[] = clone(seed.storage ?? []);
  let storageN = storage.length;
  let atproto: AtprotoIdentity[] = clone(seed.atproto ?? []);
  const atprotoSignIns = new Map<string, string>();
  const atprotoSites = new Map<string, AtprotoSettings>(
    Object.entries(clone(seed.atprotoSites ?? {})),
  );
  const atprotoRecords = new Set<string>();
  const atprotoNames = new Map<string, { name: string; description?: string }>();
  let fediverse: FediverseIdentity[] = clone(seed.fediverse ?? []);
  const fediverseSignIns = new Map<string, { instance: string; code: boolean }>();
  const fediverseSites = new Map<string, FediverseSettings>(
    Object.entries(clone(seed.fediverseSites ?? {})),
  );
  const blueskySites = new Map<string, BlueskySettings>(
    Object.entries(clone(seed.blueskySites ?? {})),
  );
  const blueskySuggestion = (siteId: string): BlueskySettings => ({
    did: "",
    url: "",
    key: "bluesky",
    collections: Object.fromEntries(
      (schemas[siteId]?.collections ?? []).map((c) => [
        c.name,
        {
          post: "off" as const,
          url: `/${c.name}/{slug}/`,
          template: "{title} {url}",
          linkCard: true,
        },
      ]),
    ),
  });
  const blueskyStatus = (siteId: string) => {
    const b = blueskySites.get(siteId);
    const x = b && atproto.find((y) => y.did === b.did);
    return {
      on: !!b,
      ...(b ? { settings: clone(b) } : {}),
      suggestion: blueskySuggestion(siteId),
      ...(x ? { identity: clone(x) } : {}),
    };
  };
  // dev.to accounts; a key "key-<name>" signs in as <name>, any other as "tester".
  let devtos: DevtoIdentity[] = seed.devto ? [clone(seed.devto)] : [];
  // The account a site posts as: the one its settings name, else the only one.
  const devtoFor = (siteId: string): DevtoIdentity | undefined => {
    const a = devtoSites.get(siteId)?.account;
    if (!a) return devtos.length === 1 ? devtos[0] : undefined;
    return devtos.find((x) => x.username.toLowerCase() === a.toLowerCase());
  };
  const devtoSites = new Map<string, DevtoSettings>(Object.entries(clone(seed.devtoSites ?? {})));
  const devtoPosts = new Map<string, { url: string; id: number }>(); // siteId + path
  let devtoN = 0;
  const devtoStatus = (siteId: string) => {
    const d = devtoSites.get(siteId);
    return {
      on: !!d,
      ...(d ? { settings: clone(d) } : {}),
      suggestion: {
        url: "",
        key: "devto",
        collections: Object.fromEntries(
          (schemas[siteId]?.collections ?? []).map((c) => [
            c.name,
            {
              post: "off" as const,
              url: `/${c.name}/{slug}/`,
              publish: false,
              tags: false,
              cover: false,
            },
          ]),
        ),
      },
      ...(devtoFor(siteId) ? { identity: clone(devtoFor(siteId)!) } : {}),
      identities: clone(devtos),
    };
  };
  let micropub: MicropubIdentity[] = clone(seed.micropub ?? []);
  const micropubSites = new Map<string, MicropubSettings>(
    Object.entries(clone(seed.micropubSites ?? {})),
  );
  const micropubPosts = new Map<string, string>(); // siteId + path -> post address
  let micropubN = 0;
  const micropubStatus = (siteId: string) => {
    const m = micropubSites.get(siteId);
    const x = m && micropub.find((y) => y.endpoint === m.endpoint);
    return {
      on: !!m,
      ...(m ? { settings: clone(m) } : {}),
      suggestion: {
        endpoint: "",
        url: "",
        key: "micropub",
        collections: Object.fromEntries(
          (schemas[siteId]?.collections ?? []).map((c) => [
            c.name,
            {
              post: "off" as const,
              url: `/${c.name}/{slug}/`,
              template: "{title} {url}",
              title: false,
              tags: false,
            },
          ]),
        ),
      },
      ...(x ? { identity: clone(x) } : {}),
    };
  };
  const outboxJobs = new Map<string, OutboxJob[]>(); // by siteId
  const outboxHeld = new Set<string>();
  let outboxN = 0;
  const outboxOf = (siteId: string): OutboxState => {
    const jobs = outboxJobs.get(siteId) ?? [];
    return {
      jobs: clone(jobs),
      running: jobs.some((j) => j.state === "waiting" || j.state === "sending"),
      stopped: jobs.some((j) => j.state === "stopped"),
      offline: false,
      done: jobs.filter((j) => ["posted", "failed", "signedout", "leftout"].includes(j.state))
        .length,
      total: jobs.length,
      paceSeconds: 30,
    };
  };
  const fediversePosts = new Map<string, FediversePost>(); // siteId + path
  const fediverseUnlinked = new Map<string, FediversePost>(); // posted, link not saved yet
  const fediverseThreads = new Map<
    string,
    { replies: FediverseReply[]; counts: FediverseCounts }
  >(); // post id
  const fediverseGone = new Set<string>();
  const fediverseRevoked = new Set<string>();
  let fediverseN = 0;
  const fediverseKey = (siteId: string, path: string) => `${siteId}\0${path}`;
  const fediverseSuggestion = (siteId: string): FediverseSettings => ({
    acct: "",
    instance: "",
    url: "",
    key: "fediverse",
    collections: Object.fromEntries(
      (schemas[siteId]?.collections ?? []).map((c) => [
        c.name,
        {
          post: "off" as const,
          url: `/${c.name}/{slug}/`,
          template: "{title}\n\n{url}",
          visibility: "public" as const,
        },
      ]),
    ),
  });
  const fediverseStatus = (siteId: string) => {
    const f = fediverseSites.get(siteId);
    const x = f && fediverse.find((y) => y.acct === f.acct);
    return {
      on: !!f,
      ...(f ? { settings: clone(f) } : {}),
      suggestion: fediverseSuggestion(siteId),
      ...(x ? { identity: clone(x) } : {}),
    };
  };
  const fediverseCount = (text: string) => text.replace(/https?:\/\/\S+/g, "x".repeat(23)).length;
  /** Fails the next record write, for "pending" (set by tests). */
  let atprotoFailNext = seed.atprotoFailNext ?? 0;
  // Writes the entry's link and "puts" its record, as Publish does.
  const linkAtproto = (
    siteId: string,
    e: Entry,
    opt: boolean | undefined,
    retry = false,
  ): AtprotoOutcome | undefined => {
    const a = atprotoSites.get(siteId);
    const c = a?.collections[e.ref.collection];
    if (!a || !c) return undefined;
    const link = { ...((e.fields[a.key] ?? {}) as Record<string, unknown>) };
    if (opt !== undefined) link.publish = opt;
    const publishes = typeof link.publish === "boolean" ? link.publish : c.publish === "all";
    if (!publishes) return undefined;
    if (opt && c.publish === "explicit") link.publish = true;
    if (typeof link.uri !== "string")
      link.uri = `at://${a.did}/site.standard.document/3fake${atprotoRecords.size}${Date.now() % 1000}`;
    if (!(a.key in e.fields)) e.keys.push(a.key);
    e.fields[a.key] = link;
    const uri = link.uri as string;
    if (!atproto.some((y) => y.did === a.did))
      return { state: "signed-out", uri, detail: "this atproto account needs signing in again" };
    if (atprotoFailNext > 0 && !retry) {
      atprotoFailNext--;
      return { state: "pending", uri, detail: "UpstreamFailure" };
    }
    atprotoRecords.add(uri);
    return { state: "published", uri };
  };
  const atprotoStatus = (siteId: string) => {
    const a = atprotoSites.get(siteId);
    const x = a && atproto.find((y) => y.did === a.did);
    return {
      ...(a ? { settings: clone(a) } : {}),
      suggestion: {
        did: "",
        publication: "",
        url: "",
        key: "atproto",
        wellKnown: "static/.well-known/site.standard.publication",
        collections: { posts: { publish: "all" as const, url: "/posts/{slug}/" } },
      },
      ...(x ? { identityId: x.id, handle: x.handle } : {}),
      ...(a
        ? {
            name: atprotoNames.get(siteId)?.name,
            description: atprotoNames.get(siteId)?.description,
          }
        : {}),
    };
  };
  let rev = 1;
  let clock = Date.parse("2026-11-16T10:00:00Z");
  const nextRev = () => `rev${++rev}`;
  // Inside, a published entry's base is its file's revision; readers get mainRev.
  let mainRev = "rev1";
  const hist: Record<string, Record<string, string>> = {};
  const snap = () => {
    const m: Record<string, string> = {};
    for (const [sid, files] of Object.entries(main))
      for (const [p, e] of Object.entries(files)) m[`${sid}:${p}`] = e.base;
    hist[mainRev] = m;
  };
  snap();
  const bumpMain = () => {
    mainRev = nextRev();
    snap();
  };
  const fileAt = (at: string, siteId: string, path: string) => hist[at]?.[`${siteId}:${path}`];
  const view = (e: Entry): Entry => ({ ...clone(e), base: mainRev });
  const now = () => new Date((clock += 60_000)).toISOString();

  const draftsOf = (siteId: string) => (drafts[siteId] ??= {});
  const taxonomyDrafts: Record<string, { ref: DraftRef; edits: Entry[]; updatedAt: string }> = {};
  const taxonomyKey = (siteId: string, name: string) => JSON.stringify([siteId, name]);
  const taxonomyFor = (siteId: string) =>
    Object.entries(taxonomyDrafts)
      .filter(([key]) => JSON.parse(key)[0] === siteId)
      .map(([, draft]) => draft);
  const taxonomyEntry = (siteId: string, path: string): Draft | undefined => {
    for (const bulk of taxonomyFor(siteId)) {
      const entry = bulk.edits.find((item) => item.ref.path === path);
      if (entry)
        return {
          entry: { ...entry, source: "draft", base: bulk.ref.rev },
          updatedAt: bulk.updatedAt,
          isNew: false,
          mainBase: entry.base,
        };
    }
  };
  const listTerms = (siteId: string, collection: string, field: string) => {
    site(siteId);
    const spec = schemas[siteId]?.collections
      .find((item) => item.name === collection)
      ?.fields.find((item) => item.name === field);
    if (
      !spec ||
      (spec.type !== "string" && (spec.type !== "list" || (spec.of ?? "string") !== "string"))
    ) {
      throw new Error("field is not a string or list of strings");
    }
    const terms = new Map<string, TermCount>();
    for (const entry of Object.values(main[siteId] ?? {})) {
      if (entry.ref.collection !== collection) continue;
      const value = entry.fields[field];
      for (const term of new Set(Array.isArray(value) ? value : [value])) {
        if (typeof term !== "string" || !term.trim()) continue;
        const row = terms.get(term) ?? { value: term, count: 0, entries: [], blocked: [] };
        row.count++;
        row.entries.push(entry.ref.path);
        if (
          entry.readOnly ||
          draftsOf(siteId)[entry.ref.path] ||
          taxonomyFor(siteId).some((draft) =>
            draft.edits.some((edit) => edit.ref.path === entry.ref.path),
          )
        ) {
          row.blocked.push(entry.ref.path);
        }
        terms.set(term, row);
      }
    }
    return {
      rev: mainRev,
      terms: [...terms.values()].sort((a, b) => a.value.localeCompare(b.value)),
      incomplete: false,
      unreadable: [],
    };
  };
  const changeTerms = (siteId: string, edit: TermEdit, merge: boolean): DraftRef => {
    const { rev, terms } = listTerms(siteId, edit.collection, edit.field);
    if (rev !== edit.base) throw conflict("stale", "", "published terms changed");
    const sources = new Set(edit.sources);
    const matches = terms.filter((term) => sources.has(term.value));
    if (
      !edit.target.trim() ||
      sources.has(edit.target) ||
      sources.size !== edit.sources.length ||
      !sources.size ||
      (!merge && sources.size !== 1) ||
      matches.length !== sources.size ||
      terms.some((term) => term.value === edit.target) !== merge
    )
      throw new Error("invalid taxonomy edit");
    const blocked = matches.flatMap((term) => term.blocked);
    if (blocked.length) throw conflict("has-draft", blocked[0], "taxonomy edit is blocked");
    const edits = [...new Set(matches.flatMap((term) => term.entries))].map((path) => {
      const entry = clone(main[siteId][path]);
      const original = entry.fields[edit.field];
      if (Array.isArray(original)) {
        const hasTarget = original.includes(edit.target);
        let inserted = false;
        entry.fields[edit.field] = original.flatMap((item) => {
          if (typeof item !== "string" || (item !== edit.target && !sources.has(item)))
            return [item];
          if (inserted || (hasTarget && item !== edit.target)) return [];
          inserted = true;
          return [edit.target];
        });
      } else {
        entry.fields[edit.field] = edit.target;
      }
      return entry;
    });
    const tip = nextRev();
    const ref = { name: `_taxonomies/${tip}`, rev: tip, entry: clone(edits[0].ref) };
    taxonomyDrafts[taxonomyKey(siteId, ref.name)] = { ref, edits, updatedAt: now() };
    return clone(ref);
  };
  const draftNamed = (siteId: string, name: string): [string, Draft] => {
    const hit = Object.entries(draftsOf(siteId)).find(
      ([, d]) => `${d.entry.ref.collection}/${d.entry.slug}` === name,
    );
    if (!hit) throw new Error(`draft ${name}: not found`);
    return hit;
  };
  const seenDraft = (siteId: string, ref: DraftRef): [string, Draft] => {
    const [path, d] = draftNamed(siteId, ref.name);
    if (d.entry.base !== ref.rev)
      throw conflict("stale", path, `draft ${ref.name} changed since it was opened; reload it`);
    return [path, d];
  };
  const site = (siteId: string) => {
    const s = sites.find((x) => x.id === siteId);
    if (!s) throw new Error(`site ${siteId}: not found`);
    return s;
  };
  const boundOf = (s: SiteSummary, media: string): string | undefined => {
    const b = s.storageBindings ?? {};
    const id = b[media];
    return id && storage.some((x) => x.id === id) ? id : undefined;
  };
  const current = (siteId: string, path: string): Entry | undefined => {
    const d = draftsOf(siteId)[path];
    if (d) return d.entry;
    const e = main[siteId]?.[path];
    return e && view(e);
  };
  const summary = (e: Entry, d?: Draft, pending?: "delete" | "move"): EntrySummary => ({
    ref: clone(e.ref),
    slug: e.slug,
    title: String(e.fields.title ?? e.slug),
    date: String(e.fields.date ?? ""),
    hasDraft: !!d || !!pending,
    draftOnly: !!d?.isNew,
    ...(pending ? { pending } : {}),
    fields: Object.fromEntries(
      Object.entries(e.fields).filter(
        ([k, v]) =>
          k !== "body" &&
          (typeof v !== "object" ||
            v === null ||
            (Array.isArray(v) && v.every((x) => typeof x !== "object"))),
      ),
    ),
    words: e.body.split(/\s+/).filter(Boolean).length,
    ...(d ? { editedAt: d.updatedAt } : {}),
  });
  /** The move draft that takes the entry at path away, if any. */
  const moveFrom = (siteId: string, path: string) =>
    Object.values(draftsOf(siteId)).find((d) => d.action === "move" && d.from === path);
  // Published versions per entry, oldest first, for history.
  const versions: Record<string, { rev: string; entry: Entry; message: string; when: string }[]> =
    {};
  const record = (siteId: string, path: string, e: Entry, message: string) =>
    (versions[`${siteId}:${path}`] ??= []).push({
      rev: `c${Object.keys(versions).length}${Math.random().toString(36).slice(2, 8)}`,
      entry: clone(e),
      message,
      when: now(),
    });
  for (const [sid, files] of Object.entries(main))
    for (const [p, e] of Object.entries(files)) record(sid, p, e, "Initial version");
  const slugOf = (s: string) =>
    s
      .toLowerCase()
      .replace(/[^a-z0-9_]+/g, "-")
      .replace(/^-|-$/g, "") || "entry";
  const claimFree = (siteId: string, path: string) => {
    if (draftsOf(siteId)[path] || moveFrom(siteId, path))
      throw conflict("has-draft", path, `${path} has a draft; publish or discard it first`);
  };
  const copyTo = (
    siteId: string,
    ref: EntryRef,
    to: { collection?: string; slug: string },
    move: boolean,
  ): DraftRef => {
    const src = move ? main[siteId]?.[ref.path] : current(siteId, ref.path);
    if (!src) throw new Error(`entry ${ref.path}: not found`);
    if (move) claimFree(siteId, ref.path);
    const col = schemas[siteId]?.collections.find(
      (c) => c.name === (to.collection || ref.collection),
    );
    if (!col) throw new Error(`collection ${to.collection}: not found`);
    if (!to.slug.trim()) throw new Error("the new slug is empty");
    const slug = slugOf(to.slug);
    const path = `${col.path}/${col.filename.replace("{slug}", slug)}`;
    if (path === ref.path) throw new Error("the entry is already there");
    if (current(siteId, path)) throw new Error(`an entry with this name already exists: ${path}`);
    const next = clone(src);
    next.ref = { collection: col.name, path };
    next.slug = slug;
    next.source = "draft";
    next.base = nextRev();
    if (!move) {
      const key = atprotoSites.get(siteId)?.key ?? "atproto";
      delete next.fields[key];
      next.keys = next.keys.filter((k) => k !== key);
    }
    draftsOf(siteId)[path] = {
      entry: next,
      updatedAt: now(),
      isNew: true,
      mainBase: "",
      ...(move ? { action: "move" as const, from: ref.path } : {}),
    };
    return { name: `${col.name}/${slug}`, rev: next.base, entry: clone(next.ref) };
  };

  const siteCopyOperations = new Map<
    string,
    { payload: string; result: import("@omasiv/bridge").SiteCopyResult }
  >();
  const impl: Bridge = {
    version: async () => "fake",
    openUrl: async () => {},
    toggleFullscreen: async () => {},
    siteOverview: async (siteId) => {
      site(siteId);
      const ordinary = Object.values(draftsOf(siteId));
      const bulk = taxonomyFor(siteId);
      return {
        rev: mainRev,
        draftCount: ordinary.length + bulk.length,
        conflictCount:
          ordinary.filter((draft) => main[siteId]?.[draft.entry.ref.path]?.base !== draft.mainBase)
            .length +
          bulk.filter((draft) =>
            draft.edits.some((entry) => main[siteId]?.[entry.ref.path]?.base !== entry.base),
          ).length,
        ...(overviewCache[siteId] ?? { health: null, deploy: null }),
      };
    },
    onHeldChanged: (siteId, callback) => changeListeners(heldListeners, siteId, callback),
    onOutboxChanged: (siteId, callback) => changeListeners(outboxListeners, siteId, callback),
    onCloneProgress: (id, callback) => {
      const listeners = cloneListeners.get(id) ?? new Set();
      listeners.add(callback);
      cloneListeners.set(id, listeners);
      return () => {
        listeners.delete(callback);
        if (!listeners.size) cloneListeners.delete(id);
      };
    },
    addSiteTracked: async (request, signal) => {
      if (signal?.aborted) throw new DOMException("Adding site cancelled", "AbortError");
      const emit = (phase: string, siteId?: string) =>
        cloneListeners
          .get(request.operationId)
          ?.forEach((callback) => callback({ operationId: request.operationId, phase, siteId }));
      emit("validating");
      emit("cloning");
      const cancelled = new Promise<never>((_, reject) =>
        signal?.addEventListener(
          "abort",
          () => reject(new DOMException("Adding site cancelled", "AbortError")),
          { once: true },
        ),
      );
      try {
        const result = await Promise.race([
          bridge.addSite(
            request.repoUrl,
            request.branch,
            request.accountId || undefined,
            request.root || undefined,
          ),
          cancelled,
        ]);
        if (request.name)
          ((sites = sites.map((x) => (x.id === result.id ? { ...x, name: request.name! } : x))),
            (result.name = request.name));
        emit("checking");
        emit("registering");
        emit("completed", result.id);
        return result;
      } catch (error) {
        emit(signal?.aborted ? "cancelled" : "failed");
        throw error;
      }
    },
    listActivity: async (query) => {
      let items = activity
        .filter(
          (item) =>
            (!query.siteId || item.siteId === query.siteId) &&
            sites.some((site) => site.id === item.siteId),
        )
        .slice()
        .reverse();
      if (query.cursor) {
        let cursor: { site: string; id: string };
        try {
          cursor = JSON.parse(atob(query.cursor));
        } catch {
          throw new Error("invalid activity cursor");
        }
        if (cursor.site !== (query.siteId ?? "")) throw new Error("invalid activity cursor");
        const index = items.findIndex((item) => item.id === cursor.id);
        if (index < 0) throw new Error("activity cursor expired");
        items = items.slice(index + 1);
      }
      const limit = Math.min(query.limit && query.limit > 0 ? query.limit : 30, 100);
      return {
        items: clone(items.slice(0, limit)),
        available: true,
        ...(items.length > limit
          ? {
              nextCursor: btoa(
                JSON.stringify({ site: query.siteId ?? "", id: items[limit - 1].id }),
              ),
            }
          : {}),
      };
    },
    listSitesWithStats: async () => ({
      sites: await Promise.all(
        sites.map(async (item) => {
          try {
            return { site: clone(item), overview: await bridge.siteOverview(item.id) };
          } catch {
            return { site: clone(item), overview: null, unavailable: "site status unavailable" };
          }
        }),
      ),
    }),
    searchAll: async (query) => {
      const needle = query.text.trim().toLowerCase();
      const hits: (SearchHit & { score: number })[] = [];
      const seenTags = new Set<string>();
      if (!needle) return { hits: [], coverage: [] };
      if ([...query.text.trim()].length > 200) throw new Error("search query is too long");
      if (query.kinds?.some((kind) => !["site", "entry", "tag"].includes(kind)))
        throw new Error("unknown search kind");
      if (query.siteId && !sites.some((item) => item.id === query.siteId))
        throw new Error("site not found");
      const include = (kind: "site" | "entry" | "tag") =>
        !query.kinds?.length || query.kinds.includes(kind);
      for (const item of sites) {
        if (query.siteId && query.siteId !== item.id) continue;
        if (include("site") && item.name.toLowerCase().includes(needle))
          hits.push({ siteId: item.id, kind: "site", title: item.name, score: 2 });
        const paths = new Set([
          ...Object.keys(main[item.id] ?? {}),
          ...Object.keys(draftsOf(item.id)),
        ]);
        for (const path of paths) {
          const draft = draftsOf(item.id)[path];
          if (draft?.action === "delete" || moveFrom(item.id, path)) continue;
          const value =
            taxonomyEntry(item.id, path)?.entry ?? draft?.entry ?? main[item.id]?.[path];
          if (!value) continue;
          const title = String(value.fields.title ?? value.slug);
          const lower = title.toLowerCase();
          const score =
            lower === needle
              ? 5
              : lower.startsWith(needle)
                ? 4
                : lower.includes(needle)
                  ? 3
                  : value.body.toLowerCase().includes(needle)
                    ? 1
                    : 0;
          if (include("entry") && score)
            hits.push({
              siteId: item.id,
              kind: "entry",
              title,
              entry: value.ref,
              draft: !!draft || !!taxonomyEntry(item.id, path),
              snippet: value.body.slice(0, 180),
              score,
            });
          if (include("tag")) {
            const collection = schemas[item.id]?.collections.find(
              (col) => col.name === value.ref.collection,
            );
            for (const field of collection?.fields ?? []) {
              if (field.type !== "list" || (field.of ?? "string") !== "string") continue;
              const raw = value.fields[field.name];
              for (const tag of new Set(Array.isArray(raw) ? raw : [raw])) {
                if (typeof tag === "string" && tag.toLowerCase().includes(needle)) {
                  const id = JSON.stringify([item.id, value.ref.collection, field.name, tag]);
                  if (!seenTags.has(id)) {
                    seenTags.add(id);
                    hits.push({
                      siteId: item.id,
                      kind: "tag",
                      title: tag,
                      entry: value.ref,
                      collection: value.ref.collection,
                      field: field.name,
                      score: 2,
                    });
                  }
                }
              }
            }
          }
        }
      }
      hits.sort(
        (a, b) =>
          b.score - a.score ||
          a.siteId.localeCompare(b.siteId) ||
          (a.entry?.path ?? "").localeCompare(b.entry?.path ?? "") ||
          a.kind.localeCompare(b.kind),
      );
      return {
        hits: hits
          .slice(0, Math.min(query.limit && query.limit > 0 ? query.limit : 30, 100))
          .map(({ score: _, ...hit }) => hit),
        coverage: sites
          .filter((item) => !query.siteId || query.siteId === item.id)
          .map((item) => ({ siteId: item.id, complete: true, skipped: 0 })),
      };
    },
    listSites: async () =>
      clone(sites).map((s) => ({
        ...s,
        ...(visibleHeld(s.id) ? { held: visibleHeld(s.id) } : {}),
        saveHistory: saveHistory[s.id] ?? s.saveHistory ?? "each",
        ...(liveUrls[s.id] ? { liveUrl: liveUrls[s.id] } : {}),
      })),
    addSite: async (repoUrl, branch, accountId, rawRoot) => {
      const root = (rawRoot ?? "").trim().replace(/^\/+|\/+$/g, "");
      if (root.split("/").some((p) => p === ".." || p.startsWith(".")))
        throw new Error(
          `api: site folder "${root}" must be a relative path in the repository, like apps/blog`,
        );
      const overlap = (a: string, b: string) =>
        a === "" || b === "" || a === b || a.startsWith(`${b}/`) || b.startsWith(`${a}/`);
      if (sites.some((s) => s.repoUrl === repoUrl && overlap(s.root ?? "", root)))
        throw new Error(`${repoUrl} is already a site`);
      const name =
        repoUrl.replace(/^https:\/\/[^/]+\//, "").replace(/\.git$/, "") + (root ? `/${root}` : "");
      const s: SiteSummary = {
        id: `site${sites.length + 1}`,
        name,
        host: new URL(repoUrl).host,
        repoUrl,
        branch,
        lastSync: now(),
        ...(accountId ? { accountId } : {}),
        ...(root ? { root } : {}),
      };
      sites = [...sites, s];
      return clone(s);
    },
    listRepositories: async () =>
      clone(seed.repositories ?? { repositories: [], installUrl: "", truncated: false }),
    remoteInfo: async (repoUrl) => {
      const r = seed.repositories?.repositories.find((x) => x.cloneUrl === repoUrl);
      const b = r?.defaultBranch ?? "main";
      return { defaultBranch: b, branches: [...new Set([b, "dev"])].sort() };
    },
    sync: async (siteId) => {
      const s = site(siteId);
      if (offline) throw new Error("no connection to the host [offline]");
      const published: string[] = [];
      for (const r of requests[siteId] ?? []) {
        await bridge.publish(siteId, r.draft, r.opts);
        published.push(r.draft.name);
      }
      delete requests[siteId];
      s.lastSync = now();
      for (const k of [...unsynced]) if (k.startsWith(`${siteId}:`)) unsynced.delete(k);
      return { site: clone(s), mainRev, published, pushed: [], blocked: [] } satisfies SyncResult;
    },
    listAccounts: async () => clone(accounts),
    addAccount: async (req) => {
      const a: Account = {
        id: `acc${accounts.length + 1}`,
        host: req.host,
        kind: req.kind ?? "generic",
        label: req.label || req.host,
        createdAt: now(),
        auth: "token",
        ...(req.username ? { username: req.username } : {}),
      };
      accounts = [...accounts, a];
      return clone(a);
    },
    removeAccount: async (id) => {
      const users = sites
        .filter((s) => s.accountId === id)
        .map((s) => s.name)
        .sort();
      if (users.length)
        throw new Error(`api: remove account: account is used by a site: ${users.join(", ")}`);
      accounts = accounts.filter((a) => a.id !== id);
    },
    listAtproto: async () => clone(atproto),
    atprotoStatus: async (siteId) => atprotoStatus(siteId),
    enableAtproto: async (siteId, input) => {
      const x = atproto.find((y) => y.id === input.identityId);
      if (!x) throw new Error("api: enable atproto: identity: not found");
      if (atprotoSites.has(siteId)) throw new Error("atproto is already on for this site");
      if (!input.name.trim()) throw new Error("the site needs a name (up to 300 characters)");
      if (!/^https:\/\/[^/]+/.test(input.url))
        throw new Error(
          `schema: invalid config: .omasiv/atproto.yml: url must be the site's https address, got "${input.url}"`,
        );
      atprotoSites.set(siteId, {
        did: x.did,
        publication: `at://${x.did}/site.standard.publication/3fake${atprotoSites.size}`,
        url: input.url.replace(/\/$/, ""),
        key: input.key || "atproto",
        wellKnown: input.wellKnown || "static/.well-known/site.standard.publication",
        collections: clone(input.collections),
      });
      sites = sites.map((s) => (s.id === siteId ? { ...s, atprotoDid: x.did } : s));
      atprotoNames.set(siteId, { name: input.name, description: input.description });
      return atprotoStatus(siteId);
    },
    updateAtproto: async (siteId, input) => {
      const a = atprotoSites.get(siteId);
      if (!a) throw new Error("atproto is not turned on for this site");
      if (input.key && input.key !== a.key)
        throw new Error("the frontmatter key can't be changed once atproto is on");
      atprotoNames.set(siteId, { name: input.name, description: input.description });
      atprotoSites.set(siteId, {
        ...a,
        url: input.url.replace(/\/$/, ""),
        key: input.key || a.key,
        collections: clone(input.collections),
      });
      return atprotoStatus(siteId);
    },
    disableAtproto: async (siteId) => {
      if (!atprotoSites.delete(siteId)) throw new Error("atproto is not turned on for this site");
      sites = sites.map((s) => (s.id === siteId ? { ...s, atprotoDid: undefined } : s));
    },
    listDevto: async () => clone(devtos),
    addDevto: async (key, name) => {
      if (!key.trim()) throw new Error("paste the API key from your dev.to settings");
      if (key.trim() === "wrong") throw new Error("dev.to refused this key");
      const username = key.trim().startsWith("key-") ? key.trim().slice(4) : "tester";
      const had = devtos.find((x) => x.username === username);
      const x: DevtoIdentity = had
        ? { ...had, signedOut: undefined, label: name?.trim() || had.label }
        : {
            id: `devto-${username}`,
            username,
            label: name?.trim() || `@${username}`,
            createdAt: "2026-11-22T00:00:00Z",
          };
      devtos = had ? devtos.map((d) => (d.id === x.id ? x : d)) : [...devtos, x];
      return clone(x);
    },
    removeDevto: async (id) => {
      if (!devtos.some((x) => x.id === id)) throw new Error("not found");
      const users = sites.filter((s) => s.devtoOn && devtoFor(s.id)?.id === id).map((s) => s.name);
      if (users.length)
        throw new Error(
          `api: remove dev.to account: the dev.to account is used by a site: ${users.join(", ")}`,
        );
      devtos = devtos.filter((x) => x.id !== id);
    },
    getDevtoSettings: async (siteId) => devtoStatus(siteId),
    saveDevtoSettings: async (siteId, input) => {
      site(siteId);
      const cur = devtoSites.get(siteId);
      const url = (input.url.trim() || cur?.url || "").replace(/\/$/, "");
      if (!url)
        throw new Error(
          "enter the site's address (https://…), so articles can link back to entries",
        );
      if (!/^https:\/\/[^/]+/.test(url))
        throw new Error(
          `schema: invalid config: .omasiv/devto.yml: url must be the site's https address, got "${url}"`,
        );
      const account =
        (input.account ?? "").replace(/^@/, "") ||
        cur?.account ||
        (devtos.length === 1 ? devtos[0].username : undefined);
      devtoSites.set(siteId, {
        ...(account ? { account } : {}),
        url,
        key: cur?.key ?? (input.key || "devto"),
        collections: clone(input.collections),
      });
      sites = sites.map((s) =>
        s.id === siteId
          ? { ...s, devtoOn: true, ...(account ? { devtoAccount: account } : {}) }
          : s,
      );
      return devtoStatus(siteId);
    },
    disableDevto: async (siteId) => {
      if (!devtoSites.delete(siteId))
        throw new Error("dev.to posting is not turned on for this site");
      sites = sites.map((s) =>
        s.id === siteId ? { ...s, devtoOn: undefined, devtoAccount: undefined } : s,
      );
    },
    previewDevtoArticle: async (siteId, ref) => {
      const d = devtoSites.get(siteId);
      const c = d?.collections[ref.collection];
      if (!d) throw new Error("dev.to posting is not turned on for this site");
      if (!c || !postsOn(c.post)) throw new Error("this collection does not post to dev.to");
      const e = main[siteId]?.[ref.path];
      if (!e) throw new Error(`entry ${ref.path}: not found`);
      const markdown = e.body.trim();
      if (!markdown) throw new Error("the entry has no text to post");
      return {
        title: String(e.fields.title ?? e.slug),
        markdown,
        canonicalUrl: d.url + c.url.replace("{slug}", e.slug),
        tags: c.tags && Array.isArray(e.fields.tags) ? (e.fields.tags as string[]).slice(0, 4) : [],
        publish: c.publish,
        warnings: [...markdown.matchAll(/\{\{[<%].*?[>%]\}\}|\{%.*?%\}/g)].map(
          (m) => `${m[0]} is a site shortcode and will not render on the platform`,
        ),
      };
    },
    postEntryToDevto: async (siteId, ref) => {
      const d = devtoSites.get(siteId);
      if (!d) throw new Error("dev.to posting is not turned on for this site");
      const k = `${siteId}\0${ref.path}`;
      if (devtoPosts.has(k)) throw new Error("this entry is already posted to dev.to");
      const p = { url: `https://dev.to/tester/post-${++devtoN}`, id: devtoN };
      devtoPosts.set(k, p);
      return clone(p);
    },
    listMicropub: async () => clone(micropub),
    addMicropub: async (endpoint, token) => {
      if (!/^https:\/\/[^/]+/.test(endpoint.trim()))
        throw new Error(
          "the Micropub endpoint must be an https address, like https://micro.blog/micropub",
        );
      if (!token.trim()) throw new Error("paste the access token the server gave you");
      if (token.trim() === "wrong") throw new Error("the server refused this token");
      const url = endpoint.trim();
      const have = micropub.find((y) => y.endpoint === url);
      if (have) return clone(have);
      const x: MicropubIdentity = {
        id: `mp${++micropubN}`,
        endpoint: url,
        label: url.replace(/^https:\/\//, "").replace(/\/.*$/, ""),
        createdAt: "2026-11-22T00:00:00Z",
      };
      micropub = [...micropub, x];
      return clone(x);
    },
    removeMicropub: async (id) => {
      const x = micropub.find((y) => y.id === id);
      if (!x) throw new Error("not found");
      const users = sites.filter((s) => s.micropubEndpoint === x.endpoint).map((s) => s.name);
      if (users.length)
        throw new Error(
          `api: remove Micropub account: Micropub account is used by a site: ${users.join(", ")}`,
        );
      micropub = micropub.filter((y) => y.id !== id);
    },
    getMicropubSettings: async (siteId) => micropubStatus(siteId),
    saveMicropubSettings: async (siteId, input) => {
      site(siteId);
      const cur = micropubSites.get(siteId);
      const x = input.identityId ? micropub.find((y) => y.id === input.identityId) : undefined;
      if (input.identityId && !x)
        throw new Error("api: save Micropub settings: account: not found");
      const endpoint = x?.endpoint ?? cur?.endpoint;
      if (!endpoint) throw new Error("choose the account to post as");
      const url = (input.url.trim() || cur?.url || "").replace(/\/$/, "");
      if (!url)
        throw new Error("enter the site's address (https://…), so posts can link to entries");
      micropubSites.set(siteId, {
        endpoint,
        url,
        key: cur?.key ?? (input.key || "micropub"),
        collections: clone(input.collections),
      });
      sites = sites.map((s) => (s.id === siteId ? { ...s, micropubEndpoint: endpoint } : s));
      return micropubStatus(siteId);
    },
    disableMicropub: async (siteId) => {
      if (!micropubSites.delete(siteId))
        throw new Error("Micropub posting is not turned on for this site");
      sites = sites.map((s) => (s.id === siteId ? { ...s, micropubEndpoint: undefined } : s));
    },
    previewMicropubPost: async (siteId, ref) => {
      const m = micropubSites.get(siteId);
      const c = m?.collections[ref.collection];
      if (!m) throw new Error("Micropub posting is not turned on for this site");
      if (!c || !postsOn(c.post)) throw new Error("this collection does not post to Micropub");
      const e = main[siteId]?.[ref.path];
      const slug = ref.path.replace(/^.*\//, "").replace(/\.[^.]*$/, "");
      const title = String(e?.fields.title ?? slug);
      const link = m.url + c.url.replace("{slug}", slug);
      const text = c.template.replace("{title}", title).replace("{url}", link).trim();
      return { text, link, title, name: c.title, tags: [], limit: 0 };
    },
    postEntryToMicropub: async (siteId, ref, input) => {
      const m = micropubSites.get(siteId);
      if (!m) throw new Error("Micropub posting is not turned on for this site");
      const k = `${siteId}\0${ref.path}`;
      if (micropubPosts.has(k)) throw new Error("this entry is already posted to Micropub");
      if (!input.text.trim()) throw new Error("write something to post");
      const url = `${m.url}/posted/${++micropubN}`;
      micropubPosts.set(k, url);
      return { url };
    },
    listFediverse: async () => clone(fediverse),
    startFediverseSignIn: async (instance) => {
      const host = instance
        .trim()
        .replace(/^https?:\/\//, "")
        .replace(/^@?[^@/]*@/, "")
        .replace(/\/.*$/, "")
        .toLowerCase();
      if (!host.includes("."))
        throw new Error("enter the address of your server, like mastodon.social");
      const id = `fsi${fediverseSignIns.size + 1}`;
      fediverseSignIns.set(id, { instance: `https://${host}`, code: !seed.fediverseNeedsCode });
      return {
        id,
        authUrl: `https://${host}/oauth/authorize?fake=1`,
        needsCode: !!seed.fediverseNeedsCode,
      };
    },
    submitFediverseCode: async (id, code) => {
      const si = fediverseSignIns.get(id);
      if (!si) throw new Error("not found");
      if (!code.trim()) throw new Error("paste the code the server showed");
      si.code = true;
    },
    waitFediverseSignIn: async (id) => {
      const si = fediverseSignIns.get(id);
      if (!si) throw new Error("not found");
      if (!si.code)
        throw new Error("api: fediverse sign-in: the sign-in was cancelled or timed out");
      fediverseSignIns.delete(id);
      const host = si.instance.replace("https://", "");
      const known = fediverse.find((y) => y.instance === si.instance);
      if (known) return clone(known);
      const x: FediverseIdentity = {
        id: `fed${++fediverseN}`,
        instance: si.instance,
        acct: `alice@${host}`,
        accountId: "1001",
        displayName: "Alice",
        avatar: "",
        createdAt: now(),
      };
      fediverse.push(x);
      return clone(x);
    },
    cancelFediverseSignIn: async (id) => {
      fediverseSignIns.delete(id);
    },
    removeFediverse: async (id) => {
      const x = fediverse.find((y) => y.id === id);
      if (!x) throw new Error("not found");
      const users = sites
        .filter((s) => s.fediverseAcct === x.acct)
        .map((s) => s.name)
        .sort();
      if (users.length)
        throw new Error(
          `api: remove fediverse account: fediverse account is used by a site: ${users.join(", ")}`,
        );
      fediverse = fediverse.filter((y) => y.id !== id);
    },
    getFediverseSettings: async (siteId) => fediverseStatus(siteId),
    saveFediverseSettings: async (siteId, input) => {
      site(siteId);
      const cur = fediverseSites.get(siteId);
      const x = input.identityId ? fediverse.find((y) => y.id === input.identityId) : undefined;
      if (input.identityId && !x)
        throw new Error("api: save fediverse settings: account: not found");
      const acct = x?.acct ?? cur?.acct;
      if (!acct) throw new Error("choose the account to post as");
      const url = (input.url.trim() || cur?.url || "").replace(/\/$/, "");
      if (!url)
        throw new Error("enter the site's address (https://…), so posts can link to entries");
      if (!/^https:\/\/[^/]+/.test(url))
        throw new Error(
          `schema: invalid config: .omasiv/fediverse.yml: url must be the site's https address, got "${url}"`,
        );
      if (cur && input.key && input.key !== cur.key)
        throw new Error(
          `the frontmatter key "${cur.key}" can't be changed once fediverse posting is on`,
        );
      fediverseSites.set(siteId, {
        acct,
        instance: x?.instance ?? cur?.instance ?? "",
        url,
        key: cur?.key ?? (input.key || "fediverse"),
        collections: clone(input.collections),
      });
      sites = sites.map((s) => (s.id === siteId ? { ...s, fediverseAcct: acct } : s));
      return fediverseStatus(siteId);
    },
    disableFediverse: async (siteId) => {
      if (!fediverseSites.delete(siteId))
        throw new Error("fediverse posting is not turned on for this site");
      sites = sites.map((s) => (s.id === siteId ? { ...s, fediverseAcct: undefined } : s));
    },
    previewFediversePost: async (siteId, ref) => {
      const f = fediverseSites.get(siteId);
      const c = f?.collections[ref.collection];
      if (!f) throw new Error("fediverse posting is not turned on for this site");
      if (!c || !postsOn(c.post)) throw new Error("this collection does not post to the fediverse");
      const e = main[siteId]?.[ref.path];
      const slug = ref.path.replace(/^.*\//, "").replace(/\.[^.]*$/, "");
      const title = String(e?.fields.title ?? slug);
      const link = f.url + c.url.replace("{slug}", slug);
      const text = c.template
        .replace("{title}", title)
        .replace("{url}", link)
        .replace("{summary}", "")
        .replace("{tags}", "")
        .trim();
      return { text, visibility: c.visibility, link, limit: 500, used: fediverseCount(text) };
    },
    postEntryToFediverse: async (siteId, ref, input) => {
      const f = fediverseSites.get(siteId);
      const c = f?.collections[ref.collection];
      if (!f) throw new Error("fediverse posting is not turned on for this site");
      if (!c || !postsOn(c.post)) throw new Error("this collection does not post to the fediverse");
      if (fediversePosts.has(fediverseKey(siteId, ref.path)))
        throw new Error("this entry is already posted to the fediverse");
      const unlinked = fediverseUnlinked.get(fediverseKey(siteId, ref.path));
      if (unlinked) {
        // only the link is missing: no new post, whatever the text
        fediverseUnlinked.delete(fediverseKey(siteId, ref.path));
        fediversePosts.set(fediverseKey(siteId, ref.path), unlinked);
        return clone(unlinked);
      }
      const text = input.text.trim();
      if (!text) throw new Error("write something to post");
      if (fediverseCount(text) > 500)
        throw new Error(`the post is too long: ${fediverseCount(text)} of 500 characters`);
      const x = fediverse.find((y) => y.acct === f.acct);
      if (!x || fediverseRevoked.has(x.id))
        throw new Error("this fediverse account needs signing in again");
      const id = `s${++fediverseN}`;
      const post = { url: `${x.instance}/@alice/${id}`, id, instance: x.instance };
      fediversePosts.set(fediverseKey(siteId, ref.path), post);
      return clone(post);
    },
    getEntryFediverse: async (siteId, ref) => {
      const f = fediverseSites.get(siteId);
      const c = f?.collections[ref.collection];
      if (!f || !c || !postsOn(c.post))
        return {
          state: "off",
          counts: { replies: 0, favourites: 0, boosts: 0 },
          replies: [],
        } as EntryFediverse;
      const unlinked = fediverseUnlinked.get(fediverseKey(siteId, ref.path));
      const post = fediversePosts.get(fediverseKey(siteId, ref.path)) ?? unlinked;
      const x = fediverse.find((y) => y.acct === f.acct);
      const out: EntryFediverse = {
        state: "ready",
        counts: { replies: 0, favourites: 0, boosts: 0 },
        replies: [],
      };
      if (post) {
        out.state = "posted";
        out.post = clone(post);
      }
      if (unlinked && !fediversePosts.has(fediverseKey(siteId, ref.path))) out.linkPending = true;
      if (!x || fediverseRevoked.has(x.id)) {
        out.state = "signedout";
        return out;
      }
      if (!post) return out;
      if (fediverseGone.has(post.id)) {
        out.gone = true;
        return out;
      }
      const t = fediverseThreads.get(post.id);
      if (t) {
        out.counts = clone(t.counts);
        out.replies = clone(t.replies);
      }
      return out;
    },
    getFile: async (siteId, name) => {
      site(siteId);
      const f = schemas[siteId]?.files?.find((x) => x.name === name);
      if (!f) throw new Error(`file ${name}: not found`);
      const d = draftsOf(siteId)[f.path];
      const e = d?.entry ?? (main[siteId]?.[f.path] && view(main[siteId][f.path]));
      const out: SiteFile = {
        name,
        path: f.path,
        fields: clone(e?.fields ?? {}),
        keys: [...(e?.keys ?? [])],
        body: e?.body ?? "",
        format: f.format,
        source: d ? "draft" : "main",
        base: d ? d.entry.base : mainRev,
        mainRev,
        exists: !!e,
        readOnly: false,
        ...(d ? { draft: `${FILES}/${d.entry.slug}` } : {}),
      };
      return out;
    },
    saveFile: async (siteId, edit) => {
      site(siteId);
      const f = schemas[siteId]?.files?.find((x) => x.name === edit.name);
      if (!f) throw new Error(`file ${edit.name}: not found`);
      const ds = draftsOf(siteId);
      const d = ds[f.path];
      const pub = main[siteId]?.[f.path];
      if (d ? edit.base !== d.entry.base : fileAt(edit.base, siteId, f.path) !== pub?.base) {
        throw conflict(
          d ? "stale" : "path",
          f.path,
          "changed elsewhere since it was opened; reload it",
        );
      }
      const slug = edit.name.toLowerCase().replace(/[^a-z0-9_]+/g, "-");
      const src: Entry =
        d?.entry ??
        (pub
          ? clone(pub)
          : {
              ref: { collection: FILES, path: f.path },
              slug,
              fields: {},
              keys: [],
              body: "",
              format: "yaml-frontmatter",
              source: "draft",
              base: "",
              readOnly: false,
            });
      const next = clone(src);
      for (const [k, v] of Object.entries(edit.fields)) {
        if (!(k in next.fields)) next.keys.push(k);
        next.fields[k] = clone(v);
      }
      for (const k of edit.delete ?? []) {
        delete next.fields[k];
        next.keys = next.keys.filter((x) => x !== k);
      }
      if (edit.body !== undefined) next.body = edit.body;
      const name = `${FILES}/${slug}`;
      if (pub && same(next.fields, src.fields) && next.body === src.body) {
        return {
          draft: {
            name,
            rev: d ? d.entry.base : edit.base,
            entry: { collection: "", path: f.path },
          },
          changed: false,
        };
      }
      next.source = "draft";
      next.slug = slug;
      next.base = nextRev();
      ds[f.path] = {
        entry: next,
        updatedAt: now(),
        isNew: !pub,
        mainBase: pub?.base ?? "",
        file: edit.name,
      };
      return {
        draft: { name, rev: next.base, entry: { collection: "", path: f.path } },
        changed: true,
      };
    },
    listTerms: async (siteId, collection, field) => listTerms(siteId, collection, field),
    renameTerm: async (siteId, edit) => changeTerms(siteId, edit, false),
    mergeTerms: async (siteId, edit) => changeTerms(siteId, edit, true),
    suggestValues: async (siteId, collection) => {
      site(siteId);
      const col = schemas[siteId]?.collections.find((c) => c.name === collection);
      if (!col) throw new Error(`collection ${collection}: not found`);
      const out: FieldValues[] = [];
      for (const f of col.fields) {
        const list = f.type === "list" && (f.of ?? "string") === "string";
        if (!list && f.type !== "string") continue;
        const n = new Map<string, number>();
        for (const e of Object.values(main[siteId] ?? {})) {
          if (e.ref.collection !== collection) continue;
          const v = e.fields[f.name];
          for (const x of Array.isArray(v) ? v : [v])
            if (typeof x === "string" && x.trim()) n.set(x.trim(), (n.get(x.trim()) ?? 0) + 1);
        }
        const values = [...n]
          .filter(([, c]) => list || c > 1)
          .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
          .map(([v]) => v);
        if (values.length) out.push({ field: f.name, values });
      }
      return out;
    },
    getDeployHost: async (siteId) => {
      if (siteId) site(siteId);
      const l = deployLinks[siteId];
      return {
        hosts: [
          {
            id: "cloudflare-pages",
            name: "Cloudflare",
            hasToken: deployConns.length > 0,
            connections: clone(deployConns),
            tokenHelp: "The token needs Pages: Read.",
            accountLabel: "Account ID",
            accountHelp: "Only if the token can't list accounts. The ID is in your dashboard URL.",
          },
        ],
        ...(l ? { link: clone(l) } : {}),
      };
    },
    saveDeployHostToken: async (host, token, account, label) => {
      if (token !== "good-token" && token !== "good-token-2")
        throw new Error("Cloudflare refused the token; check it and its Pages permission");
      const acc = account?.trim() || (token === "good-token" ? "acc1" : "acc2");
      const name = account?.trim() || (token === "good-token" ? "Me" : "Work");
      const had = deployConns.find((c) => c.accounts.length === 1 && c.accounts[0].id === acc);
      const c: DeployConnection = had
        ? { ...had, label: label?.trim() || had.label }
        : {
            id: `conn-${acc}`,
            host,
            label: label?.trim() || name,
            accounts: [{ id: acc, name }],
            createdAt: "2026-11-23T00:00:00Z",
          };
      deployConns = had ? deployConns.map((x) => (x.id === c.id ? c : x)) : [...deployConns, c];
      return clone(c);
    },
    removeDeployConnection: async (id) => {
      const c = deployConns.find((x) => x.id === id);
      if (!c) throw new Error("not found");
      const l = Object.entries(deployLinks).find(
        ([, link]) =>
          c.accounts.some((a) => a.id === link.accountId) ||
          (deployConns.length === 1 && link.host === c.host),
      );
      if (l)
        throw new Error(
          `api: remove deploy token: a site reads its builds through this token: ${site(l[0]).name}`,
        );
      deployConns = deployConns.filter((x) => x.id !== id);
    },
    listDeployHostProjects: async (_host) => {
      if (!deployConns.length) throw new Error("no Cloudflare token is saved");
      return [
        {
          accountId: "acc1",
          accountName: "Me",
          project: "blog",
          domain: "blog.pages.dev",
          source: "github",
          kind: "pages",
        },
        {
          accountId: "acc1",
          accountName: "Me",
          project: "site-worker",
          tag: "t1",
          domain: "",
          source: "",
          kind: "worker",
        },
      ];
    },
    linkDeployHost: async (siteId, link) => {
      site(siteId);
      deployLinks[siteId] = clone(link);
    },
    unlinkDeployHost: async (siteId) => {
      site(siteId);
      delete deployLinks[siteId];
    },
    refreshDeployStatus: async (siteId) =>
      siteId ? !!deployLinks[siteId] : Object.keys(deployLinks).length > 0,
    onDeploysChanged: (siteId, callback) => changeListeners(deployListeners, siteId, callback),
    setWindowVisible: async () => {},
    setFeedCadence: async () => {},
    onFeedsChanged: (callback) => {
      feedListeners.add(callback);
      return () => {
        feedListeners.delete(callback);
      };
    },
    getDeployHistory: async (siteId) => {
      site(siteId);
      const l = deployLinks[siteId];
      if (!l) return { linked: false, runs: [] };
      return {
        linked: true,
        link: clone(l),
        hostName: "Cloudflare",
        label: l.kind === "worker" ? "Cloudflare Worker" : "Cloudflare Pages",
        url: "https://dash.cloudflare.com/acc1/pages/view/blog",
        runs: [
          {
            id: "d2",
            state: "failure",
            detail: "Failed at the build step",
            branch: "main",
            commit: "abc1234def",
            message: "Publish: Hello",
            trigger: "push",
            created: "2026-11-21T10:00:00Z",
          },
          {
            id: "d1",
            state: "success",
            detail: "Live",
            branch: "main",
            commit: "9999999aaa",
            message: "Earlier",
            trigger: "direct upload",
            created: "2026-11-20T10:00:00Z",
          },
        ],
      };
    },
    deployLog: async () => ({
      lines: ["npm run build", "Error: build failed"],
      total: 2,
      truncated: false,
      url: "https://dash.cloudflare.com/acc1/pages/view/blog/d1",
    }),
    getBuildMarker: async (siteId) => {
      site(siteId);
      const m = (buildMarkers[siteId] ??= {
        generator: "hugo",
        supported: true,
        file: "static/omasiv-build.json",
        path: "/omasiv-build.json",
        on: false,
        siteUrl: "",
        configUrl: "https://example.org/",
      });
      return { ...clone(m), siteUrl: liveUrls[siteId] || m.configUrl };
    },
    saveBuildMarker: async (siteId, on) => {
      site(siteId);
      const m = (buildMarkers[siteId] ??= {
        generator: "hugo",
        supported: true,
        file: "static/omasiv-build.json",
        path: "/omasiv-build.json",
        on: false,
        siteUrl: "",
        configUrl: "https://example.org/",
      });
      m.on = on;
      return { ...clone(m), siteUrl: liveUrls[siteId] || m.configUrl };
    },
    getSeo: async (siteId) => {
      site(siteId);
      return clone((seo[siteId] ??= defaultSeo()));
    },
    saveSeo: async (siteId, seen, change) => {
      site(siteId);
      const st = (seo[siteId] ??= defaultSeo());
      if (st.key !== seen)
        throw conflict(
          "stale",
          "SEO",
          "the site's SEO setup changed since it was opened; reload it",
        );
      if (change.sitemap !== undefined) {
        if (!st.sitemap.can) throw new Error("the app can't change this site's sitemap");
        st.sitemap.state = change.sitemap ? "on" : "off";
      }
      if (change.robots && st.robots.state === "none") st.robots.state = "own";
      if (change.social && st.social.state === "none") {
        if (!st.social.can) throw new Error("the app can't set up sharing tags here");
        st.social = { ...st.social, state: "own", can: false };
      }
      if (change.siteUrl) st.siteUrl = change.siteUrl;
      st.key = [st.sitemap.state, st.robots.state, st.social.state, st.siteUrl].join("|");
      bumpMain();
      return clone(st);
    },
    getFeed: async (siteId) => {
      site(siteId);
      return clone(
        feeds[siteId] ?? {
          generator: "",
          kind: "unknown",
          how: "The app doesn't know how this site builds a feed.",
          feedPath: "",
          files: [],
          settings: {
            enabled: false,
            title: "",
            description: "",
            limit: 0,
            fullContent: false,
            collections: [],
            siteUrl: "",
          },
          can: {
            enabled: false,
            title: false,
            description: false,
            limit: false,
            fullContent: false,
            collections: false,
            siteUrl: false,
          },
          read: {
            enabled: false,
            title: false,
            description: false,
            limit: false,
            fullContent: false,
            collections: false,
            siteUrl: false,
          },
        },
      );
    },
    saveFeed: async (siteId, seen, want) => {
      site(siteId);
      const cur = feeds[siteId];
      if (!cur) throw new Error("feed: the app can't set up a feed for this site");
      if (JSON.stringify(cur.settings) !== JSON.stringify(seen))
        throw conflict(
          "stale",
          cur.files[0] ?? "feed",
          "the site's feed changed since it was opened; reload it",
        );
      for (const k of Object.keys(cur.can) as (keyof FeedSettings)[]) {
        if (!cur.can[k] && JSON.stringify(cur.settings[k]) !== JSON.stringify(want[k]))
          throw new Error(
            `feed: invalid settings: this site's feed doesn't let the app change ${k}`,
          );
      }
      if (want.limit < 0 || want.limit > 10000)
        throw new Error(
          "feed: invalid settings: the number of items must be between 0 (all) and 10000",
        );
      if ((cur.kind === "none" || cur.kind === "app") && want.enabled) {
        if (!want.title.trim()) throw new Error("feed: invalid settings: the feed needs a title");
        if (!/^https?:\/\/[^/]+/.test(want.siteUrl))
          throw new Error(
            "feed: invalid settings: the site address must be a full URL, like https://example.com",
          );
        if (!want.collections.length)
          throw new Error("feed: invalid settings: pick at least one collection for the feed");
      }
      const kind =
        cur.kind === "none" && want.enabled
          ? "app"
          : cur.kind === "app" && !want.enabled
            ? "none"
            : cur.kind;
      feeds[siteId] = { ...cur, kind, settings: clone(want) };
      return clone(feeds[siteId]);
    },
    checkStorage: async (id, bucket) => {
      if (!bucket.trim()) throw new Error("name the bucket to test");
      if (bucket === "refused")
        return { ok: false, url: "", detail: "could not list the bucket: access denied" };
      return { ok: true, url: id, detail: "listed and wrote a test file" };
    },
    checkFeedLive: async (siteId) => {
      const f = feeds[siteId];
      if (!f?.settings.enabled) throw new Error("this site has no feed to check");
      return {
        ok: true,
        url: f.settings.siteUrl.replace(/\/$/, "") + f.feedPath,
        detail: "the site serves the feed",
      };
    },
    checkAtprotoLive: async (siteId) => {
      const a = atprotoSites.get(siteId);
      if (!a) throw new Error("atproto is not turned on for this site");
      return {
        ok: false,
        url: `${a.url}/.well-known/site.standard.publication`,
        detail: "the site answered 404; deploy it after turning atproto on",
      };
    },
    startAtprotoSignIn: async (handle) => {
      const h = handle.trim().replace(/^@/, "").toLowerCase();
      if (!/^[a-z0-9.-]+\.[a-z]+$/.test(h))
        throw new Error("api: atproto sign-in: failed to resolve handle");
      const id = `as${atprotoSignIns.size + 1}`;
      atprotoSignIns.set(id, h);
      return { id, authUrl: `https://bsky.social/oauth/authorize?request_uri=${id}` };
    },
    waitAtprotoSignIn: async (id) => {
      const h = atprotoSignIns.get(id);
      if (!h) throw new Error("not found");
      atprotoSignIns.delete(id);
      const did = `did:plc:${h.replace(/[^a-z0-9]/g, "")}`;
      let x = atproto.find((a) => a.did === did);
      if (!x) {
        x = {
          id: `at${atproto.length + 1}`,
          handle: h,
          did,
          pds: "https://bsky.social",
          createdAt: now(),
        };
        atproto = [...atproto, x];
      }
      return clone(x);
    },
    cancelAtprotoSignIn: async (id) => {
      atprotoSignIns.delete(id);
    },
    removeAtproto: async (id) => {
      const x = atproto.find((a) => a.id === id);
      if (!x) throw new Error("not found");
      const users = sites
        .filter((s) => s.atprotoDid === x.did)
        .map((s) => s.name)
        .sort();
      if (users.length)
        throw new Error(
          `api: remove atproto identity: atproto identity is used by a site: ${users.join(", ")}`,
        );
      atproto = atproto.filter((a) => a.id !== id);
    },
    listStorage: async () => clone(storage),
    addStorage: async (req) => {
      if (!req.label.trim()) throw new Error("give the storage a label");
      if (!/^https?:\/\//.test(req.endpoint))
        throw new Error("the endpoint must be an http(s) URL");
      if (!req.accessKey || !req.secret)
        throw new Error("both the access key and the secret are needed");
      const x: StorageIdentity = {
        id: `st${++storageN}`,
        label: req.label.trim(),
        kind: "s3",
        endpoint: req.endpoint.replace(/\/$/, ""),
        ...(req.region ? { region: req.region } : {}),
        accessKeyHint: req.accessKey.slice(-4),
        createdAt: now(),
      };
      storage = [...storage, x];
      return clone(x);
    },
    updateStorage: async (id, u) => {
      const x = storage.find((s) => s.id === id);
      if (!x) throw new Error("not found");
      if ((u.accessKey === undefined) !== (u.secret === undefined))
        throw new Error("change the access key and the secret together");
      if (u.accessKey !== undefined && (!u.accessKey.trim() || !u.secret?.trim()))
        throw new Error("both the access key and the secret are needed");
      if (u.label !== undefined) x.label = u.label.trim();
      if (u.endpoint !== undefined) {
        if (!u.endpoint.trim()) throw new Error("the endpoint is needed");
        x.endpoint = u.endpoint;
      }
      if (u.region !== undefined) x.region = u.region;
      if (u.accessKey) x.accessKeyHint = u.accessKey.slice(-4);
      return clone(x);
    },
    removeStorage: async (id) => {
      const users = sites
        .filter((s) => Object.values(s.storageBindings ?? {}).includes(id))
        .map((s) => s.name)
        .sort();
      if (users.length)
        throw new Error(
          `api: remove storage: storage identity is used by a site: ${users.join(", ")}`,
        );
      storage = storage.filter((s) => s.id !== id);
    },
    updateAccount: async (id, u) => {
      const a = accounts.find((x) => x.id === id);
      if (!a) throw new Error("not found");
      for (const k of ["label", "authorName", "authorEmail"] as const) {
        // eslint-disable-next-line no-control-regex
        if (/[<>\u0000-\u001f\u007f]/.test(u[k]?.trim() ?? ""))
          throw new Error(`the ${k} cannot contain < > or control characters`);
      }
      if (u.label !== undefined) {
        if (!u.label.trim()) throw new Error("the label cannot be empty");
        a.label = u.label.trim();
      }
      for (const k of ["authorName", "authorEmail"] as const) {
        if (u[k] === undefined) continue;
        const v = u[k]!.trim();
        if (k === "authorEmail" && v && !v.includes("@"))
          throw new Error(`"${v}" is not an email address`);
        if (v) a[k] = v;
        else delete a[k];
      }
      return { ...a };
    },
    setAccountToken: async () => {},
    startSignIn: async (req) => {
      const id = `signin${signIns.size + 1}`;
      const gitlab = req?.host === "gitlab.com";
      const s: SignIn = {
        id,
        userCode: "WDJB-MJHT",
        verificationUri: gitlab
          ? "https://gitlab.com/oauth/device"
          : "https://github.com/login/device",
        expiresAt: "2026-11-16T10:15:00Z",
      };
      signIns.set(id, {
        resolve: () => {},
        reject: () => {},
        host: gitlab ? "gitlab.com" : "github.com",
      });
      return s;
    },
    waitSignIn: (id) =>
      new Promise<Account>((resolve, reject) => {
        const s = signIns.get(id);
        if (!s) return reject(new Error(`sign-in ${id}: not found`));
        if (s.done instanceof Error) return reject(s.done);
        if (s.done) return resolve(clone(s.done));
        s.resolve = resolve;
        s.reject = reject;
      }),
    cancelSignIn: async (id) => {
      const s = signIns.get(id);
      if (s && !s.done) {
        s.done = new Error("sign-in cancelled");
        s.reject(s.done);
      }
    },
    getSchema: async (siteId) => {
      site(siteId);
      const s = schemas[siteId];
      if (!s) throw new Error(`site ${siteId}: no schema`);
      return clone(s);
    },
    saveCollections: async (siteId, seen, edits) => {
      site(siteId);
      const cur = schemas[siteId];
      if (!cur) throw new Error(`site ${siteId}: no schema`);
      if (JSON.stringify(cur.collections) !== JSON.stringify(seen))
        throw conflict(
          "stale",
          "omasiv.yml",
          "the site's collections changed since they were opened; reload them",
        );
      const names = new Set<string>();
      for (const { collection: c } of edits) {
        if (!c.name.trim()) throw new Error("every collection needs a name");
        if (names.has(c.name))
          throw new Error(`schema: invalid config: collection "${c.name}" is defined twice`);
        names.add(c.name);
        if (!c.path.trim() || c.path.includes(".."))
          throw new Error(
            `collection "${c.name}": the folder must be a path in the site, like content/posts`,
          );
        const check = (fs: Field[]) => {
          for (const f of fs) {
            if (!f.name.trim()) throw new Error(`collection "${c.name}": every field needs a name`);
            if (f.type === "select" && !f.options?.length)
              throw new Error(`collection "${c.name}": select field "${f.name}" needs options`);
            check(f.fields ?? []);
          }
        };
        check(c.fields);
      }
      schemas[siteId] = {
        ...cur,
        source: "omasiv.yml",
        sourcePath: "omasiv.yml",
        collections: clone(
          edits.map((e) => ({
            ...e.collection,
            label: e.collection.label || e.collection.name,
            filename: e.collection.filename || "{slug}.md",
            urlGuess: e.collection.url ? undefined : e.collection.urlGuess,
          })),
        ),
      };
      return clone(schemas[siteId]);
    },
    saveMediaConfig: async (siteId, seen, media) => {
      site(siteId);
      const cur = schemas[siteId];
      if (!cur) throw new Error(`site ${siteId}: no schema`);
      if (JSON.stringify(cur.media ?? []) !== JSON.stringify(seen))
        throw conflict(
          "stale",
          "omasiv.yml",
          "the site's media settings changed since they were opened; reload them",
        );
      const names = new Set<string>();
      for (const m of media) {
        if (!m.name.trim()) throw new Error("a media target needs a name");
        if (names.has(m.name)) throw new Error(`media: two media targets are named "${m.name}"`);
        names.add(m.name);
        if (m.storage === "repo" && !m.input.trim())
          throw new Error("media: input must be a folder inside the site");
        if (m.storage === "s3" && (!m.s3?.bucket || !m.s3.publicUrl))
          throw new Error(`media "${m.name}": s3 needs bucket and publicUrl`);
      }
      schemas[siteId] = {
        ...cur,
        source: "omasiv.yml",
        sourcePath: "omasiv.yml",
        media: clone(media.map((m) => ({ ...m, inferred: undefined }))),
      };
      return clone(schemas[siteId]);
    },
    proposeSchema: async (siteId) =>
      clone(schemas[siteId] ?? { source: "inferred", collections: [] }),
    listEntries: async (siteId, collection) => {
      site(siteId);
      const rows: EntrySummary[] = [];
      const ds = draftsOf(siteId);
      for (const [p, e] of Object.entries(main[siteId] ?? {})) {
        if (e.ref.collection !== collection) continue;
        const pending =
          ds[p]?.action === "delete" ? "delete" : moveFrom(siteId, p) ? "move" : undefined;
        const draft = ds[p] ?? taxonomyEntry(siteId, p);
        rows.push(summary(pending ? e : (draft?.entry ?? e), draft, pending));
      }
      for (const [p, d] of Object.entries(ds))
        if (d.isNew && d.entry.ref.collection === collection && !main[siteId]?.[p])
          rows.push(summary(d.entry, d));
      rows.sort((a, b) =>
        a.date === b.date ? a.title.localeCompare(b.title) : a.date < b.date ? 1 : -1,
      );
      return { entries: rows, truncated: false, rev: mainRev };
    },
    getEntry: async (siteId, ref) => {
      site(siteId);
      const d = draftsOf(siteId)[ref.path];
      const mv = moveFrom(siteId, ref.path);
      const pub = main[siteId]?.[ref.path];
      if (pub && (d?.action === "delete" || mv)) {
        const base = d?.action === "delete" ? d.entry.base : mv!.entry.base;
        return {
          ...clone(pub),
          source: "draft",
          base,
          readOnly: true,
          pending: mv ? "move" : "delete",
          ...(mv ? { movedTo: clone(mv.entry.ref) } : {}),
        };
      }
      const e = taxonomyEntry(siteId, ref.path)?.entry ?? current(siteId, ref.path);
      if (!e || e.ref.collection !== ref.collection)
        throw new Error(`entry ${ref.path}: not found`);
      return clone(e);
    },
    deleteEntry: async (siteId, ref, base) => {
      site(siteId);
      const e = main[siteId]?.[ref.path];
      if (!e) throw new Error(`entry ${ref.path}: not found`);
      claimFree(siteId, ref.path);
      if (fileAt(base, siteId, ref.path) !== e.base)
        throw conflict("path", ref.path, `${ref.path} changed on the publish branch`);
      const next = { ...clone(e), source: "draft" as const, base: nextRev() };
      draftsOf(siteId)[ref.path] = {
        entry: next,
        updatedAt: now(),
        isNew: false,
        mainBase: e.base,
        action: "delete",
      };
      return { name: `${e.ref.collection}/${e.slug}`, rev: next.base, entry: clone(e.ref) };
    },
    renameEntry: async (siteId, ref, base, to) => {
      site(siteId);
      const e = main[siteId]?.[ref.path];
      if (e && fileAt(base, siteId, ref.path) !== e.base)
        throw conflict("path", ref.path, `${ref.path} changed on the publish branch`);
      return copyTo(siteId, ref, to, true);
    },
    duplicateEntry: async (siteId, ref, slug) => {
      site(siteId);
      return copyTo(siteId, ref, { slug }, false);
    },
    entryHistory: async (siteId, ref) => {
      site(siteId);
      const vs = versions[`${siteId}:${ref.path}`] ?? [];
      return {
        more: false,
        commits: [...vs].reverse().map((v) => ({
          rev: v.rev,
          message: v.message,
          author: "Octo Cat",
          login: "octocat",
          when: v.when,
        })),
      };
    },
    getEntryAt: async (siteId, ref, rev) => {
      site(siteId);
      const v = (versions[`${siteId}:${ref.path}`] ?? []).find((x) => x.rev === rev);
      if (!v) throw new Error(`entry ${ref.path} at ${rev}: not found`);
      return { ...clone(v.entry), source: "history", base: rev, readOnly: true };
    },
    restoreEntry: async (siteId, ref, rev, base) => {
      const v = (versions[`${siteId}:${ref.path}`] ?? []).find((x) => x.rev === rev);
      if (!v) throw new Error(`entry ${ref.path} at ${rev}: not found`);
      const cur = current(siteId, ref.path);
      const del = Object.keys(cur?.fields ?? {}).filter((k) => !(k in v.entry.fields));
      return impl.saveDraft(siteId, {
        ref,
        base,
        fields: clone(v.entry.fields),
        delete: del,
        body: v.entry.body,
      });
    },
    checkHealth: async (siteId) => {
      site(siteId);
      const result = clone(
        health ?? {
          issues: [],
          entries: 0,
          checkedAt: now(),
          rev: mainRev,
          truncated: false,
          skipped: 0,
        },
      );
      const cache = (overviewCache[siteId] ??= { health: null, deploy: null });
      cache.health = {
        rev: result.rev,
        checkedAt: result.checkedAt,
        issues: result.issues.length,
        truncated: result.truncated,
        skipped: result.skipped,
      };
      return result;
    },
    checkLinks: async (siteId) => {
      site(siteId);
      return clone(
        linkReport ?? {
          links: [],
          total: 0,
          unchecked: [],
          uncheckedExternal: 0,
          checkedAt: now(),
          rev: "",
          truncated: false,
        },
      );
    },
    startExternalCheck: async (siteId) => {
      site(siteId);
      if (externalRuns[siteId]?.running) return;
      externalRuns[siteId] = {
        running: true,
        done: 0,
        total: linkReport?.uncheckedExternal ?? 0,
        cancelled: false,
      };
      announceExternal(siteId);
    },
    onExternalCheckChanged: (siteId, callback) =>
      changeListeners(externalListeners, siteId, callback),
    externalCheckStatus: async (siteId) => {
      site(siteId);
      return clone(externalRuns[siteId] ?? { running: false, done: 0, total: 0, cancelled: false });
    },
    cancelExternalCheck: async (siteId) => {
      site(siteId);
      const r = externalRuns[siteId];
      if (r?.running) externalRuns[siteId] = { ...r, running: false, cancelled: true };
      announceExternal(siteId);
    },
    ignoreLink: async (siteId, url, ignore) => {
      site(siteId);
      for (const l of linkReport?.links ?? []) if (l.url === url) l.ignored = ignore || undefined;
    },
    recheckLink: async (siteId, url) => {
      site(siteId);
      const hit = linkReport?.links.find((l) => l.url === url);
      if (hit) return clone(hit);
      return {
        ref: { collection: "", path: "" },
        title: "",
        line: 0,
        bodyLine: 0,
        col: 0,
        text: "",
        url,
        kind: "external",
        status: "ok",
        detail: "",
      } satisfies Link;
    },
    entryImages: async (siteId, ref) => {
      const entry = await bridge.getEntry(siteId, ref);
      const result: import("@omasiv/bridge").ImageLocation[] = [];
      let fenced = false;
      for (const [index, line] of entry.body.split("\n").entries()) {
        if (/^\s{0,3}(```|~~~)/.test(line)) {
          fenced = !fenced;
          continue;
        }
        if (fenced || /^ {4}|^\t/.test(line)) continue;
        const visible = line.replace(/<!--.*?-->|`[^`]*`/g, (match) => " ".repeat(match.length));
        const record = (offset: number, url: string) =>
          result.push({
            ref: clone(ref),
            bodyLine: index + 1,
            col: new TextEncoder().encode(line.slice(0, offset)).length,
            url,
          });
        const markdown =
          /!\[[^\]]*\]\(\s*(?:<([^>\n]+)>|((?:[^()\s\\]|\([^()\s\\]*\))+))(?:\s+"[^"\n]*")?\s*\)/g;
        for (const match of visible.matchAll(markdown)) {
          const url = match[1] ?? match[2];
          record(match.index! + match[0].indexOf(url), url);
        }
        const html = /<[^>"']*(?:"[^"]*"[^>"']*|'[^']*'[^>"']*)*>/g;
        for (const match of visible.matchAll(html)) {
          const tag = match[0];
          if (!/^<img(?:\s|\/?>)/i.test(tag)) continue;
          const attributes = /([^\s=/>"']+)\s*(?:=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/gy;
          attributes.lastIndex = 4;
          while (attributes.lastIndex < tag.length - 1) {
            while (/\s|\//.test(tag[attributes.lastIndex] ?? "")) attributes.lastIndex++;
            const attr = attributes.exec(tag);
            if (!attr) break;
            if (attr[1].toLowerCase() !== "src" || (attr[2] === undefined && attr[3] === undefined))
              continue;
            const url = attr[2] ?? attr[3];
            record(match.index! + attr.index + attr[0].lastIndexOf(url), url);
            break;
          }
        }
        result.sort((a, b) => a.bodyLine - b.bodyLine || a.col - b.col);
      }
      return result;
    },
    fixImage: async (siteId, fix) => {
      const images = await bridge.entryImages(siteId, fix.ref);
      if (
        !images.some(
          (image) =>
            image.bodyLine === fix.bodyLine && image.col === fix.col && image.url === fix.old,
        )
      )
        throw conflict(
          "stale",
          fix.ref.path,
          "The image changed since the check. Run the check again.",
        );
      if (!fix.new || /[\s)"'<>\\]/u.test(fix.new))
        throw new Error("image address is empty or contains invalid characters");
      const entry = await bridge.getEntry(siteId, fix.ref);
      const lines = entry.body.split("\n");
      const bytes = new TextEncoder().encode(lines[fix.bodyLine - 1]);
      const line =
        new TextDecoder().decode(bytes.slice(0, fix.col)) +
        fix.new +
        new TextDecoder().decode(bytes.slice(fix.col + new TextEncoder().encode(fix.old).length));
      lines[fix.bodyLine - 1] = line;
      return bridge.saveDraft(siteId, {
        ref: fix.ref,
        base: entry.base,
        fields: {},
        body: lines.join("\n"),
      });
    },
    fixLink: async (siteId, fix) => {
      site(siteId);
      const i =
        linkReport?.links.findIndex(
          (l) =>
            l.ref.path === fix.ref.path &&
            l.bodyLine === fix.bodyLine &&
            l.col === fix.col &&
            l.url === fix.old,
        ) ?? -1;
      if (!linkReport || i < 0)
        throw conflict(
          "stale",
          fix.ref.path,
          "the link is no longer where it was; run the check again",
        );
      linkReport.links.splice(i, 1);
      return {
        draft: {
          name: `${fix.ref.collection}/${fix.ref.path}`,
          rev: `fix${calls.length}`,
          entry: clone(fix.ref),
        },
        changed: true,
      };
    },
    waybackCopy: async (url) => `https://web.archive.org/web/2020/${url}`,
    listQueue: async (siteId) => {
      site(siteId);
      if (queues[siteId]) return clone(queues[siteId]);
      const items: QueueItem[] = (requests[siteId] ?? []).map((r) => ({
        id: `publish:${r.draft.name}`,
        kind: "publish",
        draft: r.draft.name,
        entry: clone(r.draft.entry),
        title: r.title,
        state: "waiting",
        since: r.at,
      }));
      const h = heldOf(siteId);
      if (h.length)
        items.push({
          id: "held",
          kind: "held",
          draft: "",
          entry: { collection: "", path: "" },
          title: `${h.length} ${h.length === 1 ? "change" : "changes"} waiting to push`,
          state: "waiting",
          since: h[h.length - 1]!.at,
        });
      return { items, offline, needsSignIn: false };
    },
    listHeld: async (siteId) => {
      site(siteId);
      return clone(heldOf(siteId));
    },
    pushHeld: async (siteId) => {
      site(siteId);
      if (offline) throw new Error("[offline] You're offline. Pushing changes needs a connection.");
      const h = heldOf(siteId);
      const blocked = h.find((c) => c.blocked?.length);
      if (blocked)
        throw new Error(
          `[conflict:held:${blocked.blocked![0]}] ${blocked.blocked![0]} changed remotely`,
        );
      const pushed = h.length;
      held[siteId] = [];
      if (pushed) bumpMain();
      return { rev: pushed ? mainRev : "", pushed };
    },
    discardHeld: async (siteId, rev) => {
      site(siteId);
      held[siteId] = rev === "all" ? [] : heldOf(siteId).filter((h) => h.rev !== rev);
    },
    resolveHeld: async (siteId, rev, keep) => {
      site(siteId);
      held[siteId] =
        keep === "theirs"
          ? heldOf(siteId).filter((h) => h.rev !== rev)
          : heldOf(siteId).map((h) => {
              if (h.rev !== rev) return h;
              const { blocked: _b, ...rest } = h;
              return rest;
            });
    },
    queueCount: async (siteId) => (await bridge.listQueue(siteId)).items.length,
    discardQueued: async (siteId, id) => {
      site(siteId);
      const q = queues[siteId];
      if (q) q.items = q.items.filter((i) => i.id !== id);
      requests[siteId] = (requests[siteId] ?? []).filter((r) => `publish:${r.draft.name}` !== id);
    },
    retryQueued: async (siteId) => bridge.sync(siteId),
    resolveDraft: async (siteId, name) => {
      site(siteId);
      const q = queues[siteId];
      if (q) q.items = q.items.filter((i) => i.draft !== name);
    },
    setLiveUrl: async (siteId, address) => {
      site(siteId);
      if (address && !/^https?:\/\/[^/]+/.test(address.trim()))
        throw new Error("the live site's address must start with https:// or http://");
      liveUrls[siteId] = address.trim();
    },
    setSaveHistory: async (siteId, mode) => {
      site(siteId);
      saveHistory[siteId] = mode;
    },
    testPattern: async (pattern, sample) => {
      try {
        return { valid: true, matches: new RegExp(`^(?:${pattern})$`).test(sample) };
      } catch (e) {
        return { valid: false, matches: false, error: String(e) };
      }
    },
    validateEntry: async (siteId, edit) => {
      site(siteId);
      return clone(validations[edit.ref.path] ?? []);
    },
    checkDraft: async (siteId, draft) => {
      site(siteId);
      const bulk = taxonomyDrafts[taxonomyKey(siteId, draft.name)];
      if (bulk) {
        if (bulk.ref.rev !== draft.rev)
          throw conflict("stale", draft.entry.path, "taxonomy draft changed");
        return { issues: [], entries: bulk.edits.length };
      }
      if (
        !Object.values(draftsOf(siteId)).some(
          (x) => `${x.entry.ref.collection}/${x.entry.slug}` === draft.name,
        )
      ) {
        throw conflict(
          "stale",
          draft.entry.path,
          `draft ${draft.name} was published or discarded elsewhere; reload it`,
        );
      }
      return clone(draftChecks[draft.entry.path] ?? { issues: [], entries: 1 });
    },
    previewStatus: async (siteId) => {
      site(siteId);
      return clone(previews[siteId] ?? stoppedPreview());
    },
    startPreview: async (siteId) => {
      site(siteId);
      const cur = previews[siteId]?.state;
      if (cur === "starting" || cur === "ready") return;
      previews[siteId] = clone(
        previewOutcomes[siteId] ?? {
          state: "ready",
          generator: "hugo",
          url: "http://127.0.0.1:4321",
          needs: [],
          limits: [],
        },
      );
    },
    restartPreview: async (siteId) => {
      site(siteId);
      previews[siteId] = clone(
        previewOutcomes[siteId] ?? {
          state: "ready",
          generator: "hugo",
          url: "http://127.0.0.1:4321",
          needs: [],
          limits: [],
        },
      );
    },
    stopPreview: async (siteId) => {
      site(siteId);
      if (previews[siteId]) previews[siteId] = stoppedPreview();
    },
    updatePreview: async (siteId) => {
      site(siteId);
      const st = previews[siteId]?.state;
      if (st !== "ready" && st !== "starting") throw new Error("the preview has not started");
    },
    previewPage: async (siteId, ref) => {
      site(siteId);
      const p = previews[siteId];
      if (p?.state !== "ready" || !p.url) throw new Error("the preview is not running");
      const slug =
        main[siteId]?.[ref.path]?.slug ??
        ref.path
          .split("/")
          .pop()
          ?.replace(/\.[^.]+$/, "") ??
        "";
      return { url: `${p.url}/${slug}/` };
    },
    getCompleteSite: async (siteId) => {
      site(siteId);
      const p = previews[siteId];
      if (!p || p.state === "stopped") throw new Error("the preview has not started");
      p.limits = p.limits.filter((l) => !l.fetchable);
      return clone(p);
    },
    relationOptions: async (siteId, collection) => {
      site(siteId);
      const known = (await bridge.getSchema(siteId)).collections.some((c) => c.name === collection);
      if (!known) throw new Error(`collection ${collection}: not found`);
      return Object.entries(main[siteId] ?? {})
        .filter(([, e]) => e.ref.collection === collection)
        .map(([p, e]) => ({ value: p, label: String(e.fields.title ?? e.slug) }))
        .sort((a, b) => a.label.toLowerCase().localeCompare(b.label.toLowerCase()));
    },
    dataRefOptions: async (siteId, file) => {
      site(siteId);
      return clone(dataRefs[file] ?? []);
    },
    entryLinks: async (siteId, ref) => {
      site(siteId);
      return clone(entryLinks[ref.path] ?? { outgoing: [], incoming: [] });
    },
    entryHeadings: async (siteId, ref) => {
      site(siteId);
      return clone(headings[ref.path] ?? []);
    },
    getDraftChanges: async (siteId, draft) => {
      site(siteId);
      const bulk = taxonomyDrafts[taxonomyKey(siteId, draft.name)];
      if (bulk) {
        if (bulk.ref.rev !== draft.rev)
          throw conflict("stale", draft.entry.path, "taxonomy draft changed");
        const files = bulk.edits.map((entry) => ({
          path: entry.ref.path,
          kind: "changed" as const,
          size: JSON.stringify(entry.fields).length + entry.body.length,
          lfs: false,
        }));
        const behind = bulk.edits.some(
          (entry) => main[siteId]?.[entry.ref.path]?.base !== entry.base,
        );
        return { behind, files, message: publishMessage(draft.entry.path, files.length) };
      }
      const hit = Object.entries(draftsOf(siteId)).find(
        ([, x]) => `${x.entry.ref.collection}/${x.entry.slug}` === draft.name,
      );
      if (!hit)
        throw conflict(
          "stale",
          draft.entry.path,
          `draft ${draft.name} was published or discarded elsewhere; reload it`,
        );
      const [path, d] = hit;
      const pub = main[siteId]?.[path];
      const files: DraftChanges["files"] = [
        {
          path,
          kind: d.action === "delete" ? "deleted" : d.isNew ? "added" : "changed",
          size:
            d.action === "delete" ? 0 : JSON.stringify(d.entry.fields).length + d.entry.body.length,
          lfs: false,
        },
      ];
      for (const [p, im] of Object.entries(imagesOf(siteId)))
        if (im.draftOf === path)
          files.push({
            path: p,
            kind: "added",
            size: Math.floor(im.data.length * 0.75),
            lfs: false,
          });
      return {
        behind: !!pub && pub.base !== d.mainBase,
        files: files.sort((a, b) => (a.path < b.path ? -1 : 1)),
        message: publishMessage(path, files.length),
      };
    },
    deployStatus: async (siteId, rev) => {
      site(siteId);
      const result = {
        rev: rev || mainRev,
        ...clone(seed.deploys?.[siteId] ?? { state: "none" as const, checks: [] }),
      };
      if (result.rev === mainRev) {
        const cache = (overviewCache[siteId] ??= { health: null, deploy: null });
        cache.deploy = { status: clone(result), checkedAt: now() };
      }
      return result;
    },
    getLibrary: async () =>
      clone(library ?? { set: false, repoUrl: "", branch: "", accountId: "", lastSync: "" }),
    setLibrary: async (repoUrl, branch, accountId) => {
      library = {
        set: true,
        repoUrl,
        branch,
        accountId: accountId ?? "",
        lastSync: new Date().toISOString(),
      };
      saved = [];
      return clone(library);
    },
    createLibrary: async () => {
      library = { set: true, repoUrl: "", branch: "main", accountId: "", lastSync: "" };
      saved = [];
      return clone(library);
    },
    attachLibrary: async (repoUrl, branch, accountId) => {
      needLibrary();
      if (library!.repoUrl) throw new Error("api: the library already has a repository");
      library = {
        set: true,
        repoUrl,
        branch: branch || "main",
        accountId: accountId ?? "",
        lastSync: new Date().toISOString(),
      };
      return clone(library);
    },
    unlinkLibrary: async () => {
      needLibrary();
      if (!library!.repoUrl) throw new Error("api: the library has no repository to unlink");
      library = { ...library!, repoUrl: "", accountId: "", lastSync: "" };
      return clone(library);
    },
    getReaderRepo: async () =>
      clone(readerRepo ?? { set: false, repoUrl: "", branch: "", accountId: "", lastSync: "" }),
    createReaderRepo: async () => {
      readerRepo = { set: true, repoUrl: "", branch: "main", accountId: "", lastSync: "" };
      return clone(readerRepo);
    },
    setReaderRepo: async (repoUrl, branch, accountId) => {
      readerRepo = {
        set: true,
        repoUrl,
        branch,
        accountId: accountId ?? "",
        lastSync: new Date().toISOString(),
      };
      return clone(readerRepo);
    },
    attachReaderRepo: async (repoUrl, branch, accountId) => {
      needReaderRepo();
      if (readerRepo!.repoUrl)
        throw new Error("api: the reader repository already has a repository; unlink it first");
      readerRepo = {
        set: true,
        repoUrl,
        branch: branch || "main",
        accountId: accountId ?? "",
        lastSync: new Date().toISOString(),
      };
      return clone(readerRepo);
    },
    unlinkReaderRepo: async () => {
      needReaderRepo();
      if (!readerRepo!.repoUrl)
        throw new Error("api: the reader repository has no repository to unlink");
      readerRepo = { ...readerRepo!, repoUrl: "", accountId: "", lastSync: "" };
      return clone(readerRepo);
    },
    removeReaderRepo: async () => {
      readerRepo = null;
    },
    syncReaderRepo: async () => {
      needReaderRepo();
      return clone(readerRepo!);
    },
    listFeedSources: async () => fakeSubs.map(withUnread),
    readArticle: async (url) => {
      const a = seed.articles?.[url];
      if (!a) throw new Error(`couldn't read ${url}`);
      return { url, title: a.title, byline: "", site: new URL(url).hostname, markdown: a.markdown };
    },
    getHNThread: async (id) => {
      const t = seed.hnThreads?.[id];
      if (!t) throw new Error(`hacker news thread ${id}: not found`);
      return t;
    },
    discoverFeeds: async (input) => {
      const feed = seed.feeds?.[input];
      if (!feed) throw new Error("no feed found at that address");
      return [{ kind: feed.kind ?? "feed", url: input, title: feed.title }];
    },
    subscribe: async (input) => {
      if (fakeSubs.some((x) => x.url === input.url))
        return withUnread(fakeSubs.find((x) => x.url === input.url)!);
      if (!readerRepo)
        readerRepo = { set: true, repoUrl: "", branch: "main", accountId: "", lastSync: "" };
      return withUnread(followFake(input.url, input.folder ?? "", input.title ?? ""));
    },
    unsubscribe: async (sourceId) => {
      const i = fakeSubs.findIndex((x) => x.id === sourceId);
      if (i < 0) throw new Error("not found");
      fakeSubs.splice(i, 1);
      fakeItems.delete(sourceId);
    },
    updateSubscription: async (sourceId, title, folder) => {
      const s = fakeSubs.find((x) => x.id === sourceId);
      if (!s) throw new Error("not found");
      if (title) s.title = title;
      s.folder = folder;
    },
    exportSubscriptions: async () =>
      `<opml>${fakeSubs.map((s) => `<outline text="${s.title}" xmlUrl="${s.url}"/>`).join("")}</opml>`,
    importSubscriptions: async (opml) => {
      let n = 0;
      for (const m of opml.matchAll(/xmlUrl="([^"]+)"/g)) {
        if (!fakeSubs.some((x) => x.url === m[1]) && seed.feeds?.[m[1]]) {
          followFake(m[1]);
          n++;
        }
      }
      return n;
    },
    listExploreSources: async () =>
      (seed.explore?.sources ?? []).map((x) => ({
        id: x.id,
        title: x.title,
        description: x.description ?? "",
        group: x.group ?? "Topics",
        license: "",
      })),
    getExploreSource: async (id) => {
      const x = seed.explore?.sources?.find((s) => s.id === id);
      if (!x) throw new Error("api: explore: no list");
      return {
        source: {
          id: x.id,
          title: x.title,
          description: x.description ?? "",
          group: x.group ?? "Topics",
          license: "",
        },
        feeds: x.feeds.map((f) => ({
          id: `ex-${f.url}`,
          kind: "feed" as const,
          url: f.url,
          title: f.title,
          siteUrl: f.siteUrl ?? "",
          category: f.category ?? "",
          followed: fakeSubs.some((s) => s.url === f.url),
        })),
        fetchedAt: new Date().toISOString(),
        stale: !!x.stale,
      };
    },
    exploreDirectory: async (cursor) => {
      const p = seed.explore?.directory?.[cursor ?? ""] ?? { publications: [] };
      return {
        next: p.next ?? "",
        publications: p.publications.map((x) => ({
          id: `pub-${x.address}`,
          name: x.name,
          description: x.description ?? "",
          siteUrl: x.siteUrl,
          address: x.address,
          followed: fakeSubs.some((s) => s.url === x.address),
        })),
      };
    },
    followFeeds: async (items, folder) => {
      let n = 0;
      for (const i of items) {
        if (fakeSubs.some((s) => s.url === i.url)) continue;
        fakeSubs.push({
          id: `src-${fakeSubs.length + 1}`,
          kind: i.kind,
          url: i.url,
          title: i.title ?? i.url,
          siteUrl: "",
          folder: folder || i.folder || "",
          unread: 0,
          lastFetch: "",
          error: "",
          errorStatus: 0,
          lastPost: "",
          options: { paused: false, everyMinutes: 0, readable: false },
        });
        n++;
      }
      return n;
    },
    refreshFeeds: async (ids) =>
      fakeSubs
        .filter((s) => !ids?.length || ids.includes(s.id))
        .map((s) => ({ sourceId: s.id, added: 0, error: "" })),
    listFeedItems: async (q) => {
      const out: FeedItem[] = [];
      for (const s of fakeSubs) {
        if ((q?.sourceId && s.id !== q.sourceId) || (q?.folder && s.folder !== q.folder)) continue;
        for (const i of fakeItems.get(s.id) ?? [])
          if (!(q?.unreadOnly && i.read) && !muted(i)) out.push(toFeedItem(s, i));
      }
      return out.sort((a, b) => b.published.localeCompare(a.published)).slice(0, q?.limit || 200);
    },
    getFeedItem: async (sourceId, itemId) => {
      const { s, i } = fakeItem(sourceId, itemId);
      return { ...toFeedItem(s, i), content: i.content ?? "" };
    },
    markFeedItem: async (sourceId, itemId, read) => {
      fakeItem(sourceId, itemId).i.read = read;
    },
    getReactions: async (sourceId, itemId) => reactionsFor(sourceId, itemId),
    likeFeedItem: async (sourceId, itemId, identityId, like) => {
      const st = reactionsFor(sourceId, itemId);
      if (!st.available) throw new Error(st.reason);
      if (!st.identities.some((x) => x.canReact !== false && (!identityId || x.id === identityId)))
        throw new Error("this account needs to allow likes and replies: sign in again");
      if (like) likedPosts.add(itemId);
      else likedPosts.delete(itemId);
      return reactionsFor(sourceId, itemId);
    },
    replyToFeedItem: async (sourceId, itemId, _identityId, text) => {
      const st = reactionsFor(sourceId, itemId);
      if (!st.available) throw new Error(st.reason);
      if (!text.trim()) throw new Error("write something to reply");
      if ([...text.trim()].length > 300)
        throw new Error("the reply is too long: up to 300 characters");
      return {
        uri: `at://did:plc:me/app.bsky.feed.post/${replies.push(text)}`,
        url: `https://bsky.app/profile/did:plc:me/post/${replies.length}`,
      };
    },
    markFeedItems: async (items, read) => {
      for (const x of items) fakeItem(x.sourceId, x.itemId).i.read = read;
    },
    markFeedsReadBefore: async (sourceId, folder, before) => {
      for (const s of fakeSubs) {
        if ((sourceId && s.id !== sourceId) || (folder && s.folder !== folder)) continue;
        for (const i of fakeItems.get(s.id) ?? []) if (i.published < before) i.read = true;
      }
    },
    setFeedOptions: async (sourceId, o) => {
      const s = fakeSubs.find((x) => x.id === sourceId);
      if (!s) throw new Error("not found");
      s.options = { ...o };
    },
    listCleanupPlans: async () =>
      cleanupPlans.map((p) => ({ id: p.id, createdAt: p.createdAt, entries: p.entries.length })),
    getCleanupPlan: async (id) => {
      const p = cleanupPlans.find((x) => x.id === id);
      if (!p) throw new Error("not found");
      return clone(p);
    },
    applyCleanupPlan: async (id, sourceIds) => {
      const p = cleanupPlans.find((x) => x.id === id);
      if (!p) throw new Error("not found");
      const result: CleanupResult = { removed: 0, replaced: 0, skipped: [] };
      const done = new Set<string>();
      let handled = 0;
      for (const e of p.entries) {
        const skip = (reason: string) =>
          result.skipped.push({ sourceId: e.sourceId, title: e.title, reason });
        if (e.problem) {
          handled++;
          if (sourceIds.includes(e.sourceId)) skip(e.problem);
          continue;
        }
        if (!sourceIds.includes(e.sourceId)) continue;
        if (done.has(e.sourceId)) {
          handled++;
          skip("this source already has an entry in the plan");
          continue;
        }
        const i = fakeSubs.findIndex((x) => x.id === e.sourceId);
        if (i < 0) {
          handled++;
          skip("source is no longer subscribed");
          continue;
        }
        if (e.action === "replace_address") {
          // Like the real one: the new address is a new subscription, the old source is gone.
          const old = fakeSubs[i];
          const id = `src-r${++replacedN}`;
          fakeSubs.splice(i, 1, { ...old, id, url: e.newAddress });
          fakeItems.set(id, []);
          fakeItems.delete(e.sourceId);
          result.replaced++;
        } else {
          fakeSubs.splice(i, 1);
          fakeItems.delete(e.sourceId);
          result.removed++;
        }
        done.add(e.sourceId);
        handled++;
      }
      if (handled === p.entries.length) cleanupPlans = cleanupPlans.filter((x) => x.id !== id);
      return result;
    },
    discardCleanupPlan: async (id) => {
      if (!cleanupPlans.some((x) => x.id === id)) throw new Error("not found");
      cleanupPlans = cleanupPlans.filter((x) => x.id !== id);
    },
    getReaderFilters: async () => clone(filters),
    saveReaderFilters: async (f) => {
      filters = clone(f);
    },
    markFeedsRead: async (sourceId, folder) => {
      for (const s of fakeSubs) {
        if ((sourceId && s.id !== sourceId) || (folder && s.folder !== folder)) continue;
        for (const i of fakeItems.get(s.id) ?? []) i.read = true;
      }
    },
    removeLibrary: async () => {
      library = null;
      saved = [];
    },
    syncLibrary: async () => {
      needLibrary();
      return clone(library!);
    },
    getLibrarySyncState: async () =>
      ({ pending: 0, conflicts: [], revision: "fake-library-revision" }) as LibrarySyncState,
    resolveLibraryFiles: async (_revision: string, _choices: LibraryFileChoice[]) =>
      ({ pending: 0, conflicts: [], revision: "fake-library-revision" }) as LibrarySyncState,
    listNotes: async () => {
      needLibrary();
      return {
        notes: clone(libraryNotes.map(({ body: _body, ...summary }) => summary)),
        diagnostics: [],
      } as NoteList;
    },
    getNote: async (id) => {
      needLibrary();
      const note = libraryNotes.find((n) => n.id === id);
      if (!note) throw new Error("note not found");
      return clone(note);
    },
    createNote: async (input: NoteCreate) => {
      needLibrary();
      const now = new Date().toISOString();
      const tags = normalizeFakeTags(input.tags ?? []);
      const note: LibraryNote = {
        id: (++noteSeq).toString(16).padStart(32, "0"),
        title: input.title?.trim() || "Untitled note",
        body: input.body ?? "",
        tags,
        created: now,
        updated: now,
        revision: `note-r${++noteRevision}`,
      };
      libraryNotes = [...libraryNotes, note];
      return clone(note);
    },
    updateNote: async (id: string, expectedRevision: string, edit: NoteEdit) => {
      needLibrary();
      const at = libraryNotes.findIndex((n) => n.id === id);
      if (at < 0) throw new Error("note not found");
      const current = libraryNotes[at]!;
      if (current.revision !== expectedRevision)
        throw new Error("note changed elsewhere since it was opened");
      const next = {
        ...current,
        ...(edit.title !== undefined ? { title: edit.title } : {}),
        ...(edit.body !== undefined ? { body: edit.body } : {}),
        ...(edit.tags !== undefined ? { tags: normalizeFakeTags(edit.tags) } : {}),
      };
      const changed =
        next.title !== current.title ||
        next.body !== current.body ||
        JSON.stringify(next.tags) !== JSON.stringify(current.tags);
      if (changed) {
        next.updated = new Date().toISOString();
        next.revision = `note-r${++noteRevision}`;
        libraryNotes[at] = next;
      }
      return clone(changed ? next : current);
    },
    deleteNote: async (id: string, expectedRevision: string) => {
      needLibrary();
      const at = libraryNotes.findIndex((n) => n.id === id);
      if (at < 0) throw new Error("note not found");
      if (libraryNotes[at]!.revision !== expectedRevision)
        throw new Error("note changed elsewhere since it was opened");
      libraryNotes = libraryNotes.filter((n) => n.id !== id);
    },
    listMaps: async (): Promise<MapList> => {
      needLibrary();
      const summaries = [...fakeMaps]
        .sort((a, b) => cmp(b.updated, a.updated) || cmp(a.id, b.id))
        .map((m) => ({
          id: m.id,
          title: m.title,
          nodes: fakeMapGraph(m).nodes.length,
          updated: m.updated,
        }));
      return clone({ maps: summaries, diagnostics: [] });
    },
    getMap: async (id: string) => {
      needLibrary();
      return mapViewOf(mapOf(id));
    },
    createMap: async (input: MapCreate) => {
      needLibrary();
      // As the core does, creating a map runs a refresh, so it starts with what discovery finds.
      const at = now();
      const m: FakeMap = {
        id: (++mapSeq).toString(16).padStart(32, "0"),
        title: input.title.trim() ? input.title : "Untitled map",
        purpose: input.purpose,
        scope: normalizeMapScope(input.scope),
        revision: `map-r${++mapRevisionSeq}`,
        updated: at,
        nodes: [],
        edges: [],
        exclusions: [],
        dismissed: [],
        annotations: {},
        layout: { version: 1, positions: {}, view: { x: 0, y: 0, zoom: 0 } },
        found: { nodes: [], edges: [] },
        discovered: { nodes: [], edges: [] },
      };
      fakeMaps = [...fakeMaps, m];
      return mapViewOf(m);
    },
    deleteMap: async (id: string, expectedRevision: string) => {
      needLibrary();
      checkMapRevision(mapOf(id), expectedRevision);
      fakeMaps = fakeMaps.filter((x) => x.id !== id);
    },
    refreshMap: async (id: string) => {
      needLibrary();
      const m = mapOf(id);
      m.discovered = clone(m.found);
      return mapViewOf(m);
    },
    renderMap: async (id: string): Promise<MapExport> => {
      needLibrary();
      return { ...fakeMapRenders(mapOf(id)), files: [], changed: false, ...fakeWarnings() };
    },
    exportMap: async (id: string): Promise<MapExport> => {
      needLibrary();
      const m = mapOf(id);
      const { svg, mermaid } = fakeMapRenders(m);
      const rendered = svg + mermaid;
      const changed = rendered !== m.rendered;
      m.rendered = rendered;
      const dir = `maps/${m.id}/renders`;
      return {
        files: [`${dir}/map.svg`, `${dir}/map.mmd`],
        svg,
        mermaid,
        changed,
        ...fakeWarnings(),
      };
    },
    editMap: async (id: string, expectedRevision: string, ops: MapOp[]) => {
      needLibrary();
      const m = mapOf(id);
      checkMapRevision(m, expectedRevision);
      const before = authorState(m);
      const next = clone(m);
      applyMapOps(next, clone(ops), () => `plan:${(++planSeq).toString(16).padStart(32, "0")}`);
      // As the core does, an edit that changes nothing keeps the revision.
      if (authorState(next) !== before) {
        Object.assign(m, next);
        bumpMap(m);
      }
      return mapViewOf(m);
    },
    saveMapLayout: async (id: string, expectedRevision: string, layout: MapLayout) => {
      needLibrary();
      checkFiniteLayout(layout);
      const m = mapOf(id);
      checkMapRevision(m, expectedRevision);
      // As the core does, positions merge over the stored ones (a key the layout does not
      // mention keeps its place), the view is replaced, and an identical result is no commit.
      const next = clone(
        storedLayout({
          version: 1,
          positions: { ...m.layout.positions, ...layout.positions },
          view: layout.view,
        }),
      );
      if (JSON.stringify(next) !== JSON.stringify(storedLayout(m.layout))) {
        m.layout = next;
        bumpMap(m);
      }
      return mapViewOf(m);
    },
    updateMapScope: async (id: string, expectedRevision: string, scope: MapScope) => {
      needLibrary();
      const m = mapOf(id);
      checkMapRevision(m, expectedRevision);
      // An identical scope is no commit, but the refresh step still runs.
      const next = normalizeMapScope(scope);
      if (JSON.stringify(next) !== JSON.stringify(m.scope)) {
        m.scope = next;
        bumpMap(m);
      }
      m.discovered = clone(m.found);
      return mapViewOf(m);
    },
    getScratchpad: async () => {
      needLibrary();
      return clone(
        fakeScratchpad ?? {
          id: "scratchpad",
          title: "Scratchpad",
          revision: "",
          tags: [],
          created: "",
          updated: "",
          body: "",
        },
      );
    },
    saveScratchpad: async (expectedRevision: string, body: string) => {
      needLibrary();
      const current = fakeScratchpad;
      if ((current?.revision ?? "") !== expectedRevision)
        throw new Error("note changed elsewhere since it was opened");
      if (current && current.body === body) return clone(current);
      const now = new Date().toISOString();
      fakeScratchpad = {
        id: "scratchpad",
        title: "Scratchpad",
        revision: `note-r${++noteRevision}`,
        tags: [],
        created: current?.created ?? now,
        updated: now,
        body,
      };
      return clone(fakeScratchpad);
    },
    extractScratchpad: async (input: ScratchpadExtract) => {
      needLibrary();
      const payload = JSON.stringify({
        expectedRevision: input.expectedRevision,
        body: input.body,
        selectedText: input.selectedText,
        title: input.title,
        start: input.start,
        end: input.end,
      });
      const previous = extractionOperations.get(input.operationID);
      if (previous) {
        if (previous.payload !== payload)
          throw new Error("extraction operation id is already used");
        const note = libraryNotes.find((n) => n.id === previous.noteId);
        if (!note) throw new Error("extraction operation id is already used");
        return {
          note: clone(note),
          scratchpad: clone(
            fakeScratchpad ?? {
              id: "scratchpad",
              title: "Scratchpad",
              revision: "",
              tags: [],
              created: "",
              updated: "",
              body: "",
            },
          ),
        } as ScratchpadExtraction;
      }
      if ((fakeScratchpad?.revision ?? "") !== input.expectedRevision)
        throw new Error("note changed elsewhere since it was opened");
      if (
        input.start < 0 ||
        input.end < input.start ||
        input.body.slice(input.start, input.end) !== input.selectedText
      )
        throw new Error("selection changed; select the passage again");
      if (hasUnclosedFence(input.body)) throw new Error("close the code fence before extracting");
      const selected = input.body.slice(input.start, input.end);
      const now = new Date().toISOString();
      const id = (++noteSeq).toString(16).padStart(32, "0");
      const title = input.title.trim() || "Untitled note";
      const note: LibraryNote = {
        id,
        title,
        body: selected,
        tags: [],
        revision: `note-r${++noteRevision}`,
        created: now,
        updated: now,
      };
      const separator = input.body.endsWith("\n\n")
        ? ""
        : input.body.endsWith("\n")
          ? "\n"
          : "\n\n";
      const scratchBody = `${input.body}${separator}## Extracted notes\n\n- [${title.replace(/[\[\]\\]/g, "\\$&")}](notes/${id}.md) <!-- extraction:${input.operationID} -->\n`;
      fakeScratchpad = {
        id: "scratchpad",
        title: "Scratchpad",
        body: scratchBody,
        tags: [],
        created: fakeScratchpad?.created ?? now,
        updated: now,
        revision: `note-r${++noteRevision}`,
      };
      libraryNotes = [...libraryNotes, note];
      extractionOperations.set(input.operationID, { payload, noteId: id });
      return { note: clone(note), scratchpad: clone(fakeScratchpad) } as ScratchpadExtraction;
    },
    tryExtractScratchpad: async (
      input: ScratchpadExtract,
    ): Promise<ScratchpadExtractionAttempt> => {
      if (extractionOperations.has(input.operationID)) {
        return {
          extraction: await impl.extractScratchpad(input),
          scratchpad: clone(fakeScratchpad!),
          rejected: false,
          error: "",
        };
      }
      const reject = (error: string): ScratchpadExtractionAttempt => ({
        extraction: {} as ScratchpadExtraction,
        scratchpad: clone(
          fakeScratchpad ?? {
            id: "scratchpad",
            title: "Scratchpad",
            revision: "",
            tags: [],
            created: "",
            updated: "",
            body: "",
          },
        ),
        rejected: true,
        error,
      });
      if ((fakeScratchpad?.revision ?? "") !== input.expectedRevision)
        return reject("note changed elsewhere since it was opened");
      if (
        input.start < 0 ||
        input.end < input.start ||
        input.body.slice(input.start, input.end) !== input.selectedText
      )
        return reject("selection changed; select the passage again");
      if (hasUnclosedFence(input.body)) return reject("close the code fence before extracting");
      return {
        extraction: await impl.extractScratchpad(input),
        scratchpad: clone(fakeScratchpad!),
        rejected: false,
        error: "",
      };
    },
    saveItem: async (input) => {
      needLibrary();
      const added = new Date().toISOString();
      const hl = (input.highlights ?? [])
        .map((t) => t.trim())
        .filter(Boolean)
        .map((text) => ({ text, added }) as Highlight);
      for (const q of input.quotes ?? [])
        if (q.text.trim())
          hl.push({ text: q.text.trim(), added, ...(q.note ? { note: q.note } : {}) });
      const hn = /^https?:\/\/news\.ycombinator\.com\/item\?id=(\d+)$/.exec(input.url);
      const url = hn ? `https://example.com/hn-${hn[1]}` : input.url;
      const existing = saved.find((x) => x.url === url);
      if (existing) {
        if (input.note?.trim()) existing.note = input.note.trim();
        existing.highlightList = [...existing.highlightList, ...hl];
        existing.highlights = existing.highlightList.length;
        return clone(existing);
      }
      const title = hn ? `HN story ${hn[1]}` : `Saved ${url}`;
      const it: SavedItem = {
        id: `item${++savedSeq}`,
        url,
        title,
        site: new URL(url).hostname.replace(/^www\./, ""),
        discussion: hn ? input.url : "",
        note: input.note?.trim() ?? "",
        saved: added,
        copy: "fetched",
        highlights: hl.length,
        copyError: "",
        copyText: `The text of ${title}.\n\nA second paragraph.\n`,
        highlightList: hl,
      };
      saved = [it, ...saved];
      return clone(it);
    },
    listSaved: async () => {
      needLibrary();
      return saved.map(({ copyError: _e, copyText: _t, highlightList: _h, ...rest }) =>
        clone(rest),
      );
    },
    getSaved: async (id) => {
      needLibrary();
      return clone(savedItem(id));
    },
    updateSaved: async (id, e) => {
      needLibrary();
      const it = savedItem(id);
      if (e.note !== undefined) it.note = e.note.trim();
      if (e.highlights) {
        it.highlightList = clone(e.highlights);
        it.highlights = it.highlightList.length;
      }
      if (e.copyText !== undefined) {
        it.copyText = e.copyText;
        it.copy = e.copyText === "" ? "none" : "pasted";
        it.copyError = "";
      }
      return clone(it);
    },
    refetchCopy: async (id) => {
      needLibrary();
      const it = savedItem(id);
      it.copyText = `The text of ${it.title}.\n`;
      it.copy = "fetched";
      it.copyError = "";
      return clone(it);
    },
    deleteSaved: async (id) => {
      needLibrary();
      savedItem(id);
      saved = saved.filter((x) => x.id !== id);
    },
    setSiteName: async (siteId, name) => {
      const s = site(siteId);
      if (!name.trim()) throw new Error("the site needs a name");
      sites = sites.map((x) => (x.id === s.id ? { ...x, name: name.trim() } : x));
    },
    findSiteIcons: async () => [
      {
        url: "https://example.com/favicon.svg",
        type: "image/svg+xml",
        size: 749,
        tooLarge: false,
        data: "data:image/png;base64,AAAA",
      },
    ],
    setSiteIcon: async (siteId, icon) => {
      const s = site(siteId);
      const next = { ...s, icon };
      sites = sites.map((x) => (x.id === s.id ? next : x));
      return next;
    },
    refreshSiteIcon: async (siteId) => {
      const s = site(siteId);
      const next = { ...s, icon: "data:image/png;base64,AAAA" };
      sites = sites.map((x) => (x.id === s.id ? next : x));
      return clone({ ...next, ...(liveUrls[siteId] ? { liveUrl: liveUrls[siteId] } : {}) });
    },
    pickFolder: async () => seed.pickedFolder ?? null,
    installedFonts: async () => [...(seed.installedFonts ?? [])],
    saveExportFile: async (file) => {
      if (!seed.savePath) return { name: "", cancelled: true };
      if (seed.saveError) throw new Error(seed.saveError);
      // As the shell does: the kind's extension is forced onto the chosen name.
      const ext = file.kind === "svg" ? ".svg" : ".mmd";
      const base = seed.savePath.split(/[\\/]/).pop() ?? "";
      const name = base.toLowerCase().endsWith(ext) ? base : base + ext;
      savedFiles.push({ ...file, name });
      return { name, cancelled: false };
    },
    probeLocalFolder: async (folder) => {
      if (!folder.startsWith("/")) throw new Error(`api: ${folder} is not in a git repository`);
      return {
        repoDir: folder,
        root: "",
        branch: "main",
        branches: ["main", "work"],
        detached: false,
        bare: false,
        shallow: false,
        inProgress: false,
        unsupported: [],
        signing: localSigning,
        name: "Me",
        email: "me@example.com",
        ...seed.localProbe,
      };
    },
    addLocalSite: async (folder, branch, signCommits) => {
      if (!folder.startsWith("/")) throw new Error(`api: ${folder} is not in a git repository`);
      const s: SiteSummary = {
        id: `local-${sites.length + 1}`,
        name: folder.split("/").filter(Boolean).pop() ?? folder,
        host: "local",
        repoUrl: "",
        branch: branch || "main",
        lastSync: "2026-11-24T00:00:00Z",
        kind: "local",
        folder,
        repoDir: folder,
        ...(signCommits ? { signCommits: true } : {}),
      };
      sites = [...sites, s];
      return clone(s);
    },
    setSiteSignCommits: async (siteId, on) => {
      const s = site(siteId);
      sites = sites.map((x) => (x.id === s.id ? { ...x, signCommits: on || undefined } : x));
    },
    setLocalSiteBranch: async (siteId, branch) => {
      const s = site(siteId);
      sites = sites.map((x) => (x.id === s.id ? { ...x, branch } : x));
    },
    relocateLocalSite: async (siteId, folder) => {
      const s = site(siteId);
      const next = { ...s, folder, repoDir: folder, unavailable: undefined };
      sites = sites.map((x) => (x.id === s.id ? next : x));
      return clone(next);
    },
    removeSite: async (siteId) => {
      site(siteId);
      sites = sites.filter((s) => s.id !== siteId);
      delete drafts[siteId];
    },
    resetLocalData: async () => {
      sites = [];
      accounts = [];
      for (const id of Object.keys(drafts)) delete drafts[id];
    },
    saveDraft: async (siteId, edit: EntryEdit) => {
      site(siteId);
      const ds = draftsOf(siteId);
      let path = edit.ref.path;
      let src: Entry;
      let isNew = false;
      if (edit.new) {
        const col = schemas[siteId]?.collections.find((c) => c.name === edit.ref.collection);
        if (!col) throw new Error(`collection ${edit.ref.collection}: not found`);
        const slug =
          (edit.slug || "entry")
            .toLowerCase()
            .replace(/[^a-z0-9_]+/g, "-")
            .replace(/^-|-$/g, "") || "entry";
        path = `${col.path}/${col.filename.replace("{slug}", slug)}`;
        if (current(siteId, path))
          throw new Error(`an entry with this name already exists: ${path}`);
        src = {
          ref: { collection: col.name, path },
          slug,
          fields: {},
          keys: [],
          body: "",
          format: col.format,
          source: "draft",
          base: "",
          readOnly: false,
        };
        isNew = true;
      } else {
        const e = current(siteId, path);
        if (!e) throw new Error(`entry ${path}: not found`);
        if (e.readOnly) throw new Error("this entry can be read but not edited here");
        if (
          ds[path]
            ? edit.base !== e.base
            : fileAt(edit.base, siteId, path) !== main[siteId][path].base
        ) {
          throw conflict(
            ds[path] ? "stale" : "path",
            path,
            "changed elsewhere since it was opened; reload it",
          );
        }
        src = e;
        isNew = !!ds[path]?.isNew;
      }
      const next = clone(src);
      for (const [k, v] of Object.entries(edit.fields)) {
        if (!(k in next.fields)) next.keys.push(k);
        next.fields[k] = clone(v);
      }
      for (const k of edit.delete ?? []) {
        delete next.fields[k];
        next.keys = next.keys.filter((x) => x !== k);
      }
      if (edit.body !== undefined) next.body = edit.body;
      const name = `${next.ref.collection}/${next.slug}`;
      if (!isNew && same(next.fields, src.fields) && next.body === src.body) {
        return { draft: { name, rev: src.base, entry: clone(src.ref) }, changed: false };
      }
      next.source = "draft";
      next.base = nextRev();
      ds[path] = {
        entry: next,
        updatedAt: now(),
        isNew,
        mainBase: ds[path]?.mainBase ?? main[siteId]?.[path]?.base ?? "",
      };
      return { draft: { name, rev: next.base, entry: clone(next.ref) }, changed: true };
    },
    listDrafts: async (siteId) => {
      site(siteId);
      const out: DraftSummary[] = Object.values(draftsOf(siteId)).map((d) => ({
        draft: {
          name: `${d.entry.ref.collection}/${d.entry.slug}`,
          rev: d.entry.base,
          entry: clone(d.entry.ref),
        },
        title: String(d.entry.fields.title ?? d.entry.slug),
        collection: d.entry.ref.collection,
        updatedAt: d.updatedAt,
        new: d.isNew && d.action !== "move",
        action: d.action ?? (d.isNew ? ("create" as const) : ("edit" as const)),
        ...(unsynced.has(`${siteId}:${d.entry.ref.collection}/${d.entry.slug}`)
          ? { pending: true }
          : {}),
        ...(d.file
          ? {
              file: d.file,
              title: schemas[siteId]?.files?.find((x) => x.name === d.file)?.label ?? d.file,
              collection: "",
              draft: {
                name: `${FILES}/${d.entry.slug}`,
                rev: d.entry.base,
                entry: { collection: "", path: d.entry.ref.path },
              },
            }
          : {}),
      }));
      for (const draft of taxonomyFor(siteId)) {
        out.push({
          draft: clone(draft.ref),
          title: "Update taxonomy terms",
          collection: draft.ref.entry.collection,
          updatedAt: draft.updatedAt,
          new: false,
          action: "edit",
        });
      }
      return out.sort((a, b) => (a.updatedAt < b.updatedAt ? 1 : -1));
    },
    publish: async (siteId, ref, opts) => {
      site(siteId);
      if (offline) {
        const list = (requests[siteId] ??= []).filter((r) => r.draft.name !== ref.name);
        list.push({ draft: clone(ref), opts: clone(opts ?? {}), title: ref.entry.path, at: now() });
        requests[siteId] = list;
        return { mainRev: "", entry: clone(ref.entry), queued: true };
      }
      const bulk = taxonomyDrafts[taxonomyKey(siteId, ref.name)];
      if (bulk) {
        if (bulk.ref.rev !== ref.rev)
          throw conflict("stale", ref.entry.path, "taxonomy draft changed");
        for (const edit of bulk.edits) {
          if (main[siteId]?.[edit.ref.path]?.base !== edit.base)
            throw conflict("path", edit.ref.path, "entry changed on the publish branch");
        }
        for (const edit of bulk.edits) main[siteId][edit.ref.path] = { ...edit, base: nextRev() };
        delete taxonomyDrafts[taxonomyKey(siteId, ref.name)];
        bumpMain();
        return { mainRev, entry: clone(ref.entry) };
      }
      const [path, d] = seenDraft(siteId, ref);
      const pub = main[siteId]?.[path];
      if (pub && pub.base !== d.mainBase)
        throw conflict("path", path, `${path} changed on the publish branch`);
      if (d.action === "delete") {
        delete main[siteId][path];
        delete draftsOf(siteId)[path];
        bumpMain();
        return { mainRev, entry: clone(d.entry.ref) };
      }
      if (d.action === "move" && d.from) delete main[siteId]?.[d.from];
      const published = { ...clone(d.entry), source: "main" as const, base: nextRev() };
      const outcome = linkAtproto(siteId, published, opts?.atproto);
      (main[siteId] ??= {})[path] = published;
      const extra = Object.values(imagesOf(siteId)).filter((im) => im.draftOf === path).length;
      record(siteId, path, published, opts?.message?.trim() || publishMessage(path, 1 + extra));
      delete draftsOf(siteId)[path];
      for (const im of Object.values(imagesOf(siteId))) if (im.draftOf === path) delete im.draftOf;
      bumpMain();
      const crosspost = await autoCross(
        siteId,
        d.entry.ref,
        opts?.crosspostText,
        opts?.crosspostAsk,
      );
      const pushedHeld = heldOf(siteId).length;
      held[siteId] = [];
      return {
        mainRev,
        entry: clone(d.entry.ref),
        ...(outcome ? { atproto: outcome } : {}),
        ...(crosspost.length ? { crosspost } : {}),
        ...(pushedHeld ? { pushedHeld } : {}),
      };
    },
    getEntryAtproto: async (siteId, ref) => {
      const a = atprotoSites.get(siteId);
      const c = a?.collections[ref.collection];
      if (!a || !c) return { enabled: false, optedIn: false };
      const e = draftsOf(siteId)[ref.path]?.entry ?? main[siteId]?.[ref.path];
      const link = (e?.fields[a.key] ?? {}) as { uri?: string; publish?: boolean };
      const optedIn = link.publish ?? c.publish === "all";
      const x = atproto.find((y) => y.did === a.did);
      return {
        enabled: true,
        key: a.key,
        mode: c.publish,
        optedIn,
        ...(link.uri
          ? {
              uri: link.uri,
              state: atprotoRecords.has(link.uri)
                ? ("published" as const)
                : x
                  ? ("pending" as const)
                  : ("signed-out" as const),
            }
          : {}),
        ...(x ? { handle: x.handle } : {}),
      };
    },
    getBlueskySettings: async (siteId) => blueskyStatus(siteId),
    saveBlueskySettings: async (siteId, input) => {
      site(siteId);
      const cur = blueskySites.get(siteId);
      const x = input.identityId ? atproto.find((y) => y.id === input.identityId) : undefined;
      if (input.identityId && !x) throw new Error("api: save Bluesky settings: account: not found");
      const did = x?.did ?? cur?.did;
      if (!did) throw new Error("choose the account to post as");
      const url = (input.url.trim() || cur?.url || "").replace(/\/$/, "");
      if (!url)
        throw new Error("enter the site's address (https://…), so posts can link to entries");
      if (!/^https:\/\/[^/]+/.test(url))
        throw new Error(
          `schema: invalid config: .omasiv/bluesky.yml: url must be the site's https address, got "${url}"`,
        );
      if (cur && input.key && input.key !== cur.key)
        throw new Error(
          `the frontmatter key "${cur.key}" can't be changed once Bluesky posting is on`,
        );
      blueskySites.set(siteId, {
        did,
        url,
        key: cur?.key ?? (input.key || "bluesky"),
        collections: clone(input.collections),
      });
      sites = sites.map((s) => (s.id === siteId ? { ...s, blueskyDid: did } : s));
      return blueskyStatus(siteId);
    },
    disableBluesky: async (siteId) => {
      if (!blueskySites.delete(siteId))
        throw new Error("Bluesky posting is not turned on for this site");
      sites = sites.map((s) => (s.id === siteId ? { ...s, blueskyDid: undefined } : s));
    },
    planCrosspost: async (siteId, refs, dests): Promise<BulkPlan> => {
      const plan: BulkPlan = {
        send: [],
        posted: 0,
        skipped: 0,
        drafts: 0,
        signedOut: 0,
        needEdit: 0,
        seconds: 0,
      };
      const queued = outboxJobs.get(siteId) ?? [];
      const per: Record<string, number> = {};
      for (const ref of refs) {
        const e = main[siteId]?.[ref.path];
        if (!e) continue;
        const hasDraft = !!draftsOf(siteId)[ref.path];
        const st = await bridge.getEntryCrosspost(siteId, ref);
        for (const d of st.destinations) {
          if (d.mode === "off" || (dests?.length && !dests.includes(d.id))) continue;
          const job = queued.find(
            (j) =>
              j.path === ref.path && j.dest === d.id && !["posted", "leftout"].includes(j.state),
          );
          if (d.post) plan.posted++;
          else if (d.skipped) plan.skipped++;
          else if (hasDraft) plan.drafts++;
          else if (d.state === "signedout") plan.signedOut++;
          else if (job && job.state !== "failed") continue;
          else {
            const title = String(e.fields.title ?? ref.path);
            const text = `${title} https://example.com/${ref.path}`;
            plan.send.push({
              ref,
              title,
              dest: d.id,
              name: d.name,
              text,
              count: text.length,
              limit: d.id === "bluesky" ? 300 : d.id === "fediverse" ? 500 : 0,
              warnings: [],
              ...(job ? { retry: true } : {}),
            });
            per[d.id] = (per[d.id] ?? 0) + 1;
          }
        }
      }
      plan.seconds = Math.max(0, ...Object.values(per)) * 30;
      return plan;
    },
    prepareSiteCopy: async (request) => {
      const source = await bridge.getEntry(request.source.siteId, request.source.entry);
      const sourceSchema = schemas[request.source.siteId];
      const destinationSchema = schemas[request.destination.siteId];
      const sourceCollection = sourceSchema?.collections.find(
        (c) => c.name === source.ref.collection,
      );
      const destinationCollection = destinationSchema?.collections.find(
        (c) => c.name === request.destination.collection,
      );
      if (!sourceCollection || !destinationCollection)
        throw new Error("site copy collection not found");
      const suggestedMappings = sourceCollection.fields.flatMap((field) =>
        destinationCollection.fields.some(
          (target) => target.name === field.name && target.type === field.type,
        )
          ? [{ sourcePath: [field.name], destinationPath: [field.name] }]
          : [],
      );
      const sourceRev = source.base;
      const destinationRev = mainRev;
      const schemaDigest = JSON.stringify(destinationSchema);
      const token = JSON.stringify([
        request.source,
        request.destination,
        sourceRev,
        destinationRev,
        schemaDigest,
        source.fields,
        source.body,
      ]);
      return {
        source: clone(request.source),
        destination: clone(request.destination),
        sourceRev,
        destinationRev,
        schemaDigest,
        token,
        sourceFields: sourceCollection.fields.map((field) => ({
          path: [field.name],
          field: clone(field),
          value: clone(source.fields[field.name]),
        })),
        destinationFields: clone(destinationCollection.fields),
        suggestedMappings,
        initialFields: {},
        mediaGroups: [],
        assets: [],
        diagnostics: [],
      };
    },
    reviewSiteCopy: async ({ plan, choices }) => {
      const current = await bridge.prepareSiteCopy({
        source: plan.source,
        destination: plan.destination,
      });
      if (current.token !== plan.token)
        throw conflict("stale", plan.source.entry.path, "site copy plan changed");
      const source = await bridge.getEntry(plan.source.siteId, plan.source.entry);
      const fields: Record<string, unknown> = {};
      for (const mapping of choices.mappings) {
        const value = mapping.sourcePath.reduce<unknown>(
          (v, key) => (v as Record<string, unknown> | undefined)?.[key],
          source.fields,
        );
        if (value !== undefined) fields[mapping.destinationPath.at(-1)!] = clone(value);
      }
      Object.assign(fields, clone(choices.fields));
      const destinationSchema = schemas[plan.destination.siteId];
      const collection = destinationSchema?.collections.find(
        (c) => c.name === plan.destination.collection,
      );
      const diagnostics = (collection?.fields ?? [])
        .filter((f) => f.required && fields[f.name] == null)
        .map((f) => ({
          id: `required-${f.name}`,
          severity: "blocker" as const,
          code: "required",
          message: `${f.label ?? f.name} is required`,
          fieldPath: [f.name],
        }));
      const path = `${collection?.path ?? "content"}/${choices.slug || "new-entry"}.md`;
      const token = JSON.stringify([plan.token, choices, fields, source.body]);
      return {
        token,
        fields,
        body: source.body,
        path,
        mediaChoices: clone(choices.media),
        diagnostics,
        canCreate: diagnostics.length === 0,
      };
    },
    createSiteCopy: async (request) => {
      const prior = siteCopyOperations.get(request.operationId);
      const payload = JSON.stringify([request.plan.token, request.choices, request.reviewToken]);
      if (prior) {
        if (prior.payload !== payload)
          throw new Error("operation ID is already bound to a different reviewed copy");
        return clone(prior.result);
      }
      const review = await bridge.reviewSiteCopy({ plan: request.plan, choices: request.choices });
      if (!review.canCreate || review.token !== request.reviewToken)
        throw new Error("site copy review is stale or blocked");
      const saved = await bridge.saveDraft(request.plan.destination.siteId, {
        ref: { collection: request.plan.destination.collection, path: "" },
        base: "",
        new: true,
        slug: request.choices.slug,
        fields: review.fields,
        body: review.body,
      });
      const result: import("@omasiv/bridge").SiteCopyResult = {
        operationId: request.operationId,
        state: "draft",
        draft: saved.draft,
        copied: 0,
        reused: 0,
        diagnostics: review.diagnostics,
      };
      siteCopyOperations.set(request.operationId, { payload, result: clone(result) });
      return result;
    },
    getSiteCopyOperation: async (operationId) => {
      const operation = siteCopyOperations.get(operationId);
      if (!operation) throw new Error("site copy operation not found");
      return clone(operation.result);
    },
    planCatchUp: async (siteId, dest): Promise<BulkPlan> => {
      const refs = Object.values(main[siteId] ?? {})
        .filter((e) => !draftsOf(siteId)[e.ref.path]?.isNew)
        .map((e) => e.ref);
      return bridge.planCrosspost(siteId, refs, [dest]);
    },
    listCrosspostStatus: async (siteId, collection) => {
      const out: Record<string, CrossDest[]> = {};
      const jobs = outboxJobs.get(siteId) ?? [];
      for (const e of Object.values(main[siteId] ?? {})) {
        if (e.ref.collection !== collection) continue;
        const st = await bridge.getEntryCrosspost(siteId, e.ref);
        const list = st.destinations
          .filter((d) => d.mode !== "off")
          .map((d) => {
            const j = jobs.find(
              (x) =>
                x.path === e.ref.path &&
                x.dest === d.id &&
                !["posted", "leftout"].includes(x.state),
            );
            const dsk = (draftsOf(siteId)[e.ref.path]?.entry.fields.crosspost ?? null) as Record<
              string,
              unknown
            > | null;
            const dd = dsk ? { ...d, skipped: dsk[d.id] === false } : d;
            return j ? { ...dd, queued: j.state, queuedReason: j.reason } : dd;
          });
        if (list.length) out[e.ref.path] = list;
      }
      return out;
    },
    enqueueCrosspost: async (siteId, items): Promise<OutboxState> => {
      const jobs = outboxJobs.get(siteId) ?? [];
      for (const it of items) {
        const dup = jobs.some(
          (j) =>
            j.path === it.ref.path &&
            j.dest === it.dest &&
            ["waiting", "sending", "ratelimited", "stopped"].includes(j.state),
        );
        if (dup) continue;
        const old = jobs.findIndex((j) => j.path === it.ref.path && j.dest === it.dest);
        if (old >= 0) jobs.splice(old, 1);
        jobs.push({
          id: `job-${++outboxN}`,
          collection: it.ref.collection,
          path: it.ref.path,
          dest: it.dest,
          title: it.title,
          state: "waiting",
          at: new Date(0).toISOString(),
        });
      }
      outboxJobs.set(siteId, jobs);
      if (!outboxHeld.has(siteId)) await bridge.runOutbox(siteId);
      return outboxOf(siteId);
    },
    getOutbox: async (siteId) => outboxOf(siteId),
    stopOutbox: async (siteId) => {
      for (const j of outboxJobs.get(siteId) ?? []) if (j.state === "waiting") j.state = "stopped";
      return outboxOf(siteId);
    },
    resumeOutbox: async (siteId) => {
      for (const j of outboxJobs.get(siteId) ?? []) if (j.state === "stopped") j.state = "waiting";
      if (!outboxHeld.has(siteId)) await bridge.runOutbox(siteId);
      return outboxOf(siteId);
    },
    retryOutbox: async (siteId, ids) => {
      for (const j of outboxJobs.get(siteId) ?? []) {
        const pick = ids?.length ? ids.includes(j.id) : j.state === "failed";
        if (pick && (j.state === "failed" || j.state === "signedout")) {
          j.state = "waiting";
          delete j.reason;
        }
      }
      if (!outboxHeld.has(siteId)) await bridge.runOutbox(siteId);
      return outboxOf(siteId);
    },
    clearOutbox: async (siteId) => {
      outboxJobs.set(
        siteId,
        (outboxJobs.get(siteId) ?? []).filter((j) => j.state !== "posted" && j.state !== "leftout"),
      );
      return outboxOf(siteId);
    },
    discardOutboxJob: async (siteId, id) => {
      outboxJobs.set(
        siteId,
        (outboxJobs.get(siteId) ?? []).filter((j) => j.id !== id || j.state === "sending"),
      );
      return outboxOf(siteId);
    },
    previewCrosspost: async (siteId, draft): Promise<CrossPreview[]> => {
      const entry = draftsOf(siteId)[draft.entry.path]?.entry;
      const title = String(entry?.fields.title ?? draft.entry.path);
      const skips = (entry?.fields.crosspost ?? {}) as Record<string, unknown>;
      const st = await bridge.getEntryCrosspost(siteId, draft.entry);
      return st.destinations
        .filter((d) => d.mode !== "off" && !d.post)
        .map((d) => {
          const whole = d.id === "devto";
          const text = whole ? title : `${title} https://example.com/${draft.entry.path}`;
          const limit = d.id === "bluesky" ? 300 : d.id === "fediverse" ? 500 : 0;
          return {
            dest: d.id,
            name: d.name,
            mode: d.mode === "auto" ? ("auto" as const) : ("explicit" as const),
            text,
            count: text.length,
            limit,
            warnings: [],
            ...(d.state === "signedout" ? { blocked: "signedout" as const } : {}),
            skipped: skips[d.id] === false,
            ...(whole ? { whole: true } : {}),
          };
        });
    },
    countCrosspostText: async (dest, text): Promise<CrossCount> => {
      const limit = dest === "bluesky" ? 300 : dest === "fediverse" ? 500 : 0;
      return {
        count: text.length,
        limit,
        over: limit && text.length > limit ? text.length - limit : 0,
      };
    },
    unlinkCrosspost: async (siteId, ref, dest) => {
      const k = `${siteId}\0${ref.path}`;
      const fields = main[siteId]?.[ref.path]?.fields;
      if (dest === "bluesky") {
        const b = blueskySites.get(siteId);
        if (b && fields) delete fields[b.key];
      } else if (dest === "fediverse") {
        fediversePosts.delete(fediverseKey(siteId, ref.path));
        fediverseUnlinked.delete(fediverseKey(siteId, ref.path));
      } else if (dest === "micropub") micropubPosts.delete(k);
      else if (dest === "devto") devtoPosts.delete(k);
    },
    getEntryCrosspost: async (siteId, ref): Promise<EntryCrosspost> => {
      const skips = (main[siteId]?.[ref.path]?.fields.crosspost ?? {}) as Record<string, unknown>;
      const destinations: CrossDest[] = [];
      const add = (
        id: string,
        name: string,
        mode: string,
        state: CrossDest["state"],
        url?: string,
      ) => {
        const skipped = skips[id] === false;
        destinations.push({
          id,
          name,
          mode: mode === "auto" || mode === "explicit" ? mode : "off",
          state,
          skipped,
          willAuto: mode === "auto" && !skipped && state === "ready",
          ...(url ? { post: { url } } : {}),
        });
      };
      const b = blueskySites.get(siteId);
      if (b) {
        const st = await bridge.getEntryBluesky(siteId, ref);
        add(
          "bluesky",
          "Bluesky",
          b.collections[ref.collection]?.post ?? "off",
          st.state,
          st.post?.url,
        );
      }
      const f = fediverseSites.get(siteId);
      if (f) {
        const st = await bridge.getEntryFediverse(siteId, ref);
        add(
          "fediverse",
          "Fediverse",
          f.collections[ref.collection]?.post ?? "off",
          st.state,
          st.post?.url,
        );
      }
      const dt = devtoSites.get(siteId);
      if (dt) {
        const p = devtoPosts.get(`${siteId}\0${ref.path}`);
        add(
          "devto",
          "dev.to",
          dt.collections[ref.collection]?.post ?? "off",
          p ? "posted" : devtoFor(siteId) && !devtoFor(siteId)!.signedOut ? "ready" : "signedout",
          p?.url,
        );
      }
      const mp = micropubSites.get(siteId);
      if (mp) {
        const url = micropubPosts.get(`${siteId}\0${ref.path}`);
        add(
          "micropub",
          "Micropub",
          mp.collections[ref.collection]?.post ?? "off",
          url ? "posted" : micropub.some((y) => y.endpoint === mp.endpoint) ? "ready" : "signedout",
          url,
        );
      }
      return { key: "crosspost", destinations };
    },
    getEntryBluesky: async (siteId, ref): Promise<EntryBluesky> => {
      const b = blueskySites.get(siteId);
      const c = b?.collections[ref.collection];
      if (!b) return { state: "off" };
      if (!postsOn(c?.post)) return { state: "off", key: b.key };
      const posted = (main[siteId]?.[ref.path]?.fields[b.key] ?? {}) as {
        uri?: string;
        cid?: string;
      };
      if (posted.uri) {
        const [, , did, , rkey] = posted.uri.split("/");
        return {
          state: "posted",
          key: b.key,
          post: {
            uri: posted.uri,
            cid: posted.cid ?? "",
            url: `https://bsky.app/profile/${did}/post/${rkey}`,
          },
        };
      }
      return { state: atproto.some((y) => y.did === b.did) ? "ready" : "signedout", key: b.key };
    },
    previewPostTemplate: async (siteId, input) => {
      const e = Object.values(main[siteId] ?? {}).find(
        (x) => x.ref.collection === input.collection,
      );
      const limit = input.kind === "fediverse" ? 500 : input.kind === "micropub" ? 0 : 300;
      const value = (name: string, body: string): string => {
        if (!e) return name === "url" ? `${input.siteUrl}/your-entry/` : `[${name}]`;
        if (name === "title") return String(e.fields.title ?? e.slug);
        if (name === "body") return body;
        if (name === "url")
          return `${input.siteUrl.replace(/\/$/, "")}${input.urlPattern.replace("{slug}", e.slug)}`;
        if (name === "date") return String(e.fields.date ?? "").slice(0, 10);
        if (!(name in e.fields))
          throw new Error(`template token {${name}} is not a value or a field of the collection`);
        const v = e.fields[name];
        return Array.isArray(v) ? v.join(", ") : v === undefined ? "" : String(v);
      };
      const make = (body: string) =>
        input.template.replace(/\{(\w+)\}/g, (_, n: string) => value(n, body)).trim();
      let body = e?.body.trim() ?? "The text of your entry goes here.";
      let text = make(body);
      // The real core cuts the body first, at a word, and keeps the link whole.
      while (limit > 0 && [...text].length > limit && body !== "") {
        const cut = body.slice(0, Math.max(0, body.length - ([...text].length - limit) - 1));
        body = cut.replace(/\s+\S*$/, "").trimEnd();
        text = make(body ? `${body}…` : "");
      }
      return {
        text,
        count: [...text].length,
        limit,
        hasEntry: !!e,
        entry: e ? String(e.fields.title ?? e.slug) : "",
      };
    },
    previewBlueskyPost: async (siteId, ref) => {
      const b = blueskySites.get(siteId);
      const e = main[siteId]?.[ref.path];
      if (!b) throw new Error("Bluesky posting is not turned on for this site");
      if (!postsOn(b.collections[ref.collection]?.post))
        throw new Error("this collection does not post to Bluesky");
      if (!e) throw new Error(`entry ${ref.path}: not found`);
      const link = `${b.url}${b.collections[ref.collection].url.replace("{slug}", e.slug)}`;
      const title = String(e.fields.title ?? e.slug);
      const template = b.collections[ref.collection].template || "{title} {url}";
      return {
        text: template.replace("{title}", title).replace("{url}", link),
        link,
        title,
        description: "",
        limit: 300,
      };
    },
    postToBluesky: async (siteId, ref, { text }) => {
      const b = blueskySites.get(siteId);
      const e = main[siteId]?.[ref.path];
      if (!b) throw new Error("Bluesky posting is not turned on for this site");
      if (!postsOn(b.collections[ref.collection]?.post))
        throw new Error("this collection does not post to Bluesky");
      if (!e) throw new Error(`entry ${ref.path}: not found`);
      if ((e.fields[b.key] as { uri?: string } | undefined)?.uri)
        throw new Error("this entry is already posted to Bluesky");
      if ([...text].length > 300) throw new Error("the post is too long: up to 300 characters");
      const rkey = `3post${atprotoRecords.size}`;
      const uri = `at://${b.did}/app.bsky.feed.post/${rkey}`;
      e.fields[b.key] = { uri, cid: "bafypost" };
      e.base = nextRev();
      bumpMain();
      return { uri, cid: "bafypost", url: `https://bsky.app/profile/${b.did}/post/${rkey}` };
    },
    retryAtproto: async (siteId, ref) => {
      const a = atprotoSites.get(siteId);
      if (!a) throw new Error("atproto is not turned on for this site");
      const e = main[siteId]?.[ref.path];
      if (!e) throw new Error(`entry ${ref.path}: not found`);
      const outcome = linkAtproto(siteId, e, undefined, true);
      if (!outcome) throw new Error("this entry does not publish to atproto");
      return outcome;
    },
    discardDraft: async (siteId, ref) => {
      site(siteId);
      const key = taxonomyKey(siteId, ref.name);
      const bulk = taxonomyDrafts[key];
      if (bulk) {
        if (bulk.ref.rev !== ref.rev)
          throw conflict("stale", ref.entry.path, "taxonomy draft changed");
        delete taxonomyDrafts[key];
        return;
      }
      const [path] = seenDraft(siteId, ref);
      delete draftsOf(siteId)[path];
      const ims = imagesOf(siteId);
      for (const [p, im] of Object.entries(ims)) if (im.draftOf === path) delete ims[p];
    },
    restartDraft: async (siteId, ref, seenMain) => {
      site(siteId);
      const [path, d] = seenDraft(siteId, ref);
      if (fileAt(seenMain, siteId, path) !== main[siteId]?.[path]?.base)
        throw conflict("path", path, `${path} changed on the publish branch`);
      d.entry.base = nextRev();
      d.mainBase = main[siteId]?.[d.entry.ref.path]?.base ?? "";
      d.updatedAt = now();
      return { name: ref.name, rev: d.entry.base, entry: clone(d.entry.ref) };
    },
    saveDirect: async (siteId, edit) => {
      site(siteId);
      if (edit.new) throw new Error("a new entry starts as a draft; save a draft instead");
      const path = edit.ref.path;
      if (draftsOf(siteId)[path])
        throw conflict("has-draft", path, `${path} has a draft; publish or discard it first`);
      const e = main[siteId]?.[path];
      if (!e) throw new Error(`entry ${path}: not found`);
      if (e.readOnly) throw new Error("this entry can be read but not edited here");
      if (fileAt(edit.base, siteId, path) !== e.base)
        throw conflict("path", path, `${path} changed on the publish branch`);
      const next = clone(e);
      for (const [k, v] of Object.entries(edit.fields)) {
        if (!(k in next.fields)) next.keys.push(k);
        next.fields[k] = clone(v);
      }
      for (const k of edit.delete ?? []) {
        delete next.fields[k];
        next.keys = next.keys.filter((x) => x !== k);
      }
      if (edit.body !== undefined) next.body = edit.body;
      if (same(next.fields, e.fields) && next.body === e.body)
        return { mainRev: edit.base, changed: false };
      next.base = nextRev();
      main[siteId][path] = next;
      record(siteId, path, next, `Update ${path}`);
      bumpMain();
      heldOf(siteId).push({
        rev: mainRev,
        message: `Update ${path}`,
        paths: [path],
        labels: [String(next.fields["title"] ?? path)],
        at: now(),
        quiet: false,
      });
      return { mainRev, changed: true };
    },
    addMedia: async (siteId, up) => {
      site(siteId);
      const all = schemas[siteId]?.media ?? [];
      if (!all.length) throw new Error("this site has no media folder; add one to its config");
      const m = up.media ? all.find((t) => t.name === up.media) : all[0];
      if (!m) throw new Error(`media "${up.media}": no such media target`);
      if (!up.attachment && !imageMime(up.data))
        throw new Error("media: not a supported image (JPEG, PNG, GIF, WebP, AVIF or SVG)");
      const ext = up.attachment
        ? up.name.match(/\.(pdf|txt|csv|zip)$/i)?.[0].toLowerCase()
        : ".jpg";
      if (!ext) throw new Error("Choose a PDF, TXT, CSV, or ZIP attachment");
      const name =
        (up.name
          .replace(/\.[^.]*$/, "")
          .toLowerCase()
          .replace(/[^a-z0-9_]+/g, "-")
          .replace(/^-|-$/g, "") || "image") + ext;
      if (m.storage === "s3") {
        const s = site(siteId);
        let id = boundOf(s, m.name);
        let boundTo: string | undefined;
        if (!id) {
          const fit = m.s3?.endpoint
            ? storage.filter((x) => x.endpoint === m.s3!.endpoint)
            : storage.length === 1
              ? storage
              : [];
          if (fit.length !== 1)
            throw new Error(
              `media "${m.name}": no storage identity is chosen for this media on this device [media-unbound:${m.name}]`,
            );
          id = boundTo = fit[0].id;
          s.storageBindings = { ...s.storageBindings, [m.name]: id };
        }
        const base = m.s3?.publicUrl ?? "https://img.example.com";
        return {
          url: `${base}/${name}`,
          path: "",
          width: up.attachment ? 0 : 10,
          height: up.attachment ? 0 : 10,
          ...(boundTo
            ? {
                boundTo,
                warnings: [
                  `media "${m.name}" now uses storage "${storage.find((x) => x.id === boundTo)!.label}" on this device`,
                ],
              }
            : {}),
        };
      }
      const ds = draftsOf(siteId);
      const path = up.entry.path;
      const d = ds[path];
      const e = d ? d.entry : main[siteId]?.[path];
      if (!e) throw new Error(`entry ${path}: not found`);
      if (
        d ? up.base !== d.entry.base : fileAt(up.base, siteId, path) !== main[siteId][path].base
      ) {
        throw conflict(
          d ? "stale" : "path",
          path,
          "changed elsewhere since it was opened; reload it",
        );
      }
      const ims = imagesOf(siteId);
      let file = name;
      for (let n = 2; ims[`${m.input}/${file}`]; n++)
        file = `${name.slice(0, -ext.length)}-${n}${ext}`;
      ims[`${m.input}/${file}`] = { data: up.data, draftOf: path };
      const next: Entry = d ? d.entry : { ...view(e), source: "draft" };
      next.base = nextRev();
      ds[path] = {
        entry: next,
        updatedAt: now(),
        isNew: d?.isNew ?? false,
        mainBase: d?.mainBase ?? main[siteId][path].base,
      };
      return {
        url: `${m.output}/${file}`,
        path: `${m.input}/${file}`,
        width: up.attachment ? 0 : 10,
        height: up.attachment ? 0 : 10,
        draft: {
          name: `${next.ref.collection}/${next.slug}`,
          rev: next.base,
          entry: clone(next.ref),
        },
      };
    },
    uploadMedia: async (siteId, up) => {
      site(siteId);
      const all = schemas[siteId]?.media ?? [];
      if (!all.length) throw new Error("this site has no media folder; add one to its config");
      const m = up.media ? all.find((t) => t.name === up.media) : all[0];
      if (!m) throw new Error(`media "${up.media}": no such media target`);
      if (!up.attachment && !imageMime(up.data))
        throw new Error("media: not a supported image (JPEG, PNG, GIF, WebP, AVIF or SVG)");
      if (m.storage === "s3") {
        const s = site(siteId);
        if (!boundOf(s, m.name))
          throw new Error(
            `media "${m.name}": no storage identity is chosen for this media on this device [media-unbound:${m.name}]`,
          );
        return {
          url: `${m.s3?.publicUrl ?? "https://img.example.com"}/${up.name}`,
          path: "",
          width: up.attachment ? 0 : 10,
          height: up.attachment ? 0 : 10,
        };
      }
      if (up.folder?.includes(".."))
        throw new Error(
          `the folder "${up.folder}" must be a path inside the media folder, like 2026/travel`,
        );
      const stem =
        up.name
          .replace(/\.[^.]*$/, "")
          .toLowerCase()
          .replace(/[^a-z0-9_]+/g, "-")
          .replace(/^-|-$/g, "") || "image";
      const dir = [m.input, up.folder?.replace(/^\/|\/$/g, "")].filter(Boolean).join("/");
      const items = (mediaItems[siteId] ??= []);
      const ext = up.attachment
        ? up.name.match(/\.(pdf|txt|csv|zip)$/i)?.[0].toLowerCase()
        : ".jpg";
      if (!ext) throw new Error("Choose a PDF, TXT, CSV, or ZIP attachment");
      let file = `${stem}${ext}`;
      for (let n = 2; items.some((i) => i.path === `${dir}/${file}`); n++)
        file = `${stem}-${n}${ext}`;
      const path = `${dir}/${file}`;
      items.push({
        id: `git:${path}`,
        path,
        source: "repo",
        targets: [m.name],
        kind: up.attachment ? "file" : "image",
        size: up.data.length,
        exists: true,
        versions: [{ rev: nextRev() }],
        usage: [],
        metadata: { alt: null, focal: null },
        metadataBase: nextRev(),
      });
      return {
        url: `${m.output}/${path.slice(m.input.length + 1)}`,
        path,
        width: up.attachment ? 0 : 10,
        height: up.attachment ? 0 : 10,
      };
    },
    previewImageEdit: async (siteId, e) => {
      site(siteId);
      const item = mediaItems[siteId]?.find((i) =>
        e.target
          ? i.source === "s3" && i.key === e.key && i.targets.includes(e.target)
          : i.path === e.path && i.source === "repo",
      );
      if (!item) throw new Error(`${e.path}: not found`);
      if (!["jpeg", "png", "webp", "avif"].includes(e.edit.format))
        throw new Error(
          "media: cannot apply this edit: the format must be jpeg, png, webp or avif",
        );
      const original = item.size ?? 1000;
      const q = e.edit.quality ?? 80;
      const factor =
        e.edit.format === "png"
          ? 1.4
          : e.edit.format === "webp"
            ? 0.55
            : e.edit.format === "avif"
              ? 0.4
              : 0.8;
      const size = Math.max(
        100,
        Math.round(original * factor * (q / 100) * (e.edit.width ? 0.5 : 1)),
      );
      return {
        mime: `image/${e.edit.format}`,
        ext: e.edit.format === "jpeg" ? ".jpg" : `.${e.edit.format}`,
        data: "/9j/4AAQSkZJRg==",
        width: e.edit.width ?? 100,
        height: 60,
        size,
        originalSize: original,
      };
    },
    previewImageData: async (data, edit) => {
      if (!["jpeg", "png", "webp", "avif"].includes(edit.format))
        throw new Error(
          "media: cannot apply this edit: the format must be jpeg, png, webp or avif",
        );
      if (edit.background && edit.gradient)
        throw new Error(
          "media: cannot apply this edit: choose a background colour or a gradient, not both",
        );
      const original = Math.floor((data.length * 3) / 4);
      const q = edit.quality ?? 80;
      const factor =
        edit.format === "png"
          ? 1.4
          : edit.format === "webp"
            ? 0.55
            : edit.format === "avif"
              ? 0.4
              : 0.8;
      const size = Math.max(
        100,
        Math.round(original * factor * (q / 100) * (edit.width ? 0.5 : 1)),
      );
      return {
        mime: `image/${edit.format}`,
        ext: edit.format === "jpeg" ? ".jpg" : `.${edit.format}`,
        data: "/9j/4AAQSkZJRg==",
        width: edit.canvasW ?? edit.width ?? 100,
        height: edit.canvasH ?? 60,
        size,
        originalSize: original,
      };
    },
    saveImageEdit: async (siteId, e) => {
      site(siteId);
      const items = (mediaItems[siteId] ??= []);
      const item = items.find((i) =>
        e.target
          ? i.source === "s3" && i.key === e.key && i.targets.includes(e.target)
          : i.path === e.path && i.source === "repo",
      );
      if (!item) throw new Error(`${e.path}: not found`);
      const ext = e.edit.format === "jpeg" ? ".jpg" : `.${e.edit.format}`;
      if (e.target && item.key) {
        const key = item.key.replace(/\.[^.]*$/, "") + "-edited" + ext;
        const url = item.url?.replace(/\.[^.]*$/, "") + "-edited" + ext;
        items.push({ ...item, id: `s3:${e.target}:${key}`, key, url, usage: [] });
        return { url, path: "", width: e.edit.width ?? 100, height: 60 };
      }
      const dir = e.path.split("/").slice(0, -1).join("/");
      const stem = e.path
        .split("/")
        .at(-1)!
        .replace(/\.[^.]*$/, "");
      const same = e.path.toLowerCase().endsWith(ext);
      let file = `${stem}${same ? "-edited" : ""}${ext}`;
      for (let n = 2; items.some((i) => i.path === `${dir}/${file}`); n++)
        file = `${stem}${same ? "-edited" : ""}-${n}${ext}`;
      const path = `${dir}/${file}`;
      items.push({
        ...item,
        id: `git:${path}`,
        path,
        versions: [{ rev: nextRev() }],
        usage: [],
        size: Math.round((item.size ?? 1000) * 0.6),
      });
      return { url: `/${path}`, path, width: e.edit.width ?? 100, height: 60 };
    },
    convertImage: async (siteId, e) => {
      const media = await bridge.saveImageEdit(siteId, e);
      const item = mediaItems[siteId]?.find((i) => i.path === e.path);
      const drafts = (item?.usage ?? [])
        .filter((u) => !u.version.draft)
        .map((u) => ({ name: `${u.entry.collection}/converted`, rev: nextRev(), entry: u.entry }));
      return { media, drafts, skipped: [] };
    },
    deleteMedia: async (siteId, paths) => {
      site(siteId);
      const items = mediaItems[siteId] ?? [];
      for (const p of paths)
        if (!items.some((i) => i.path === p && i.source === "repo"))
          throw new Error(`${p}: not found`);
      mediaItems[siteId] = items.filter((i) => !paths.includes(i.path));
    },
    deleteStorageMedia: async (siteId, target, keys) => {
      site(siteId);
      const items = mediaItems[siteId] ?? [];
      for (const k of keys)
        if (!items.some((i) => i.source === "s3" && i.key === k && i.targets.includes(target)))
          throw new Error(`${k}: not found`);
      mediaItems[siteId] = items.filter(
        (i) => !(i.source === "s3" && i.key && keys.includes(i.key) && i.targets.includes(target)),
      );
    },
    replaceMedia: async (siteId, up) => {
      site(siteId);
      const item = mediaItems[siteId]?.find((i) => i.path === up.path);
      if (!item) throw new Error(`${up.path}: not found`);
      if (!imageMime(up.data))
        throw new Error("media: not a supported image (JPEG, PNG, GIF, WebP, AVIF or SVG)");
      item.size = up.data.length;
      return { url: `/${up.path}`, path: up.path, width: 10, height: 10 };
    },
    getMedia: async (siteId, _ref, src) => {
      site(siteId);
      const m = schemas[siteId]?.media?.[0];
      if (!m || !src.startsWith(`${m.output}/`)) throw new Error(`image ${src}: not found`);
      const im = imagesOf(siteId)[`${m.input}/${src.slice(m.output.length + 1)}`];
      if (!im) throw new Error(`image ${src}: not found`);
      return { mime: imageMime(im.data), data: im.data };
    },
    listMedia: async (siteId, query) => {
      site(siteId);
      let items = (mediaItems[siteId] ?? []).filter(
        (item) =>
          (!query.target || item.targets.includes(query.target)) &&
          (!query.kind || item.kind === query.kind),
      );
      items.sort((a, b) => (a.id < b.id ? -1 : a.id > b.id ? 1 : 0));
      if (query.cursor) {
        const index = items.findIndex((item) => item.id === query.cursor);
        if (index < 0) throw new Error("invalid media cursor, start again from the first page");
        items = items.slice(index + 1);
      }
      const limit = Math.min(query.limit && query.limit > 0 ? query.limit : 50, 100);
      return {
        items: clone(items.slice(0, limit)),
        usageIncomplete: false,
        targetStatuses: [],
        ...(items.length > limit ? { nextCursor: items[limit - 1].id } : {}),
      };
    },
    saveMediaMetadata: async (siteId, edit) => {
      site(siteId);
      const item = mediaItems[siteId]?.find((item) => item.id === edit.id);
      if (!item) throw new Error("media asset not found");
      if (item.metadataBase !== edit.base)
        throw conflict("stale", item.path, "media metadata changed since it was opened");
      const point = edit.metadata.focal;
      if (point && ![point.x, point.y].every((value) => value >= 0 && value <= 1)) {
        throw new Error("media focal point coordinates must be between 0 and 1");
      }
      item.metadata = clone(edit.metadata);
      item.metadataBase = nextRev();
      return {
        name: item.metadataOwner ?? `_media/${item.id}`,
        rev: item.metadataBase,
        entry: { collection: "", path: item.path },
      };
    },
    mediaStatus: async (siteId) => {
      const s = site(siteId);
      return (schemas[siteId]?.media ?? []).map((m, i) => {
        const b = m.storage === "s3" ? boundOf(s, m.name) : undefined;
        return {
          name: m.name,
          default: i === 0,
          storage: m.storage,
          input: m.input,
          output: m.output,
          inferred: !!m.inferred,
          ...(m.s3
            ? { bucket: m.s3.bucket, ...(m.s3.endpoint ? { endpoint: m.s3.endpoint } : {}) }
            : {}),
          ...(b ? { boundTo: b } : {}),
        };
      });
    },
    bindStorage: async (siteId, media, storageId) => {
      const s = site(siteId);
      const m = schemas[siteId]?.media?.find((t) => t.name === media);
      if (!m) throw new Error(`media "${media}": no such media target`);
      if (m.storage !== "s3")
        throw new Error(`media "${media}" is a folder in the repository; it needs no storage`);
      const b = { ...s.storageBindings };
      if (storageId) {
        const x = storage.find((t) => t.id === storageId);
        if (!x) throw new Error("storage identity: not found");
        if (m.s3?.endpoint && m.s3.endpoint !== x.endpoint)
          throw new Error(
            `media "${media}" is on ${m.s3.endpoint}, but storage "${x.label}" is for ${x.endpoint}`,
          );
        b[media] = storageId;
      } else delete b[media];
      s.storageBindings = b;
    },
    getPublished: async (siteId, ref) => {
      site(siteId);
      const e = main[siteId]?.[ref.path];
      if (!e || e.ref.collection !== ref.collection)
        throw new Error(`entry ${ref.path}: not found`);
      return view(e);
    },
  };

  /** After a publish: post to the destinations set to auto that the entry has not skipped. */
  async function autoCross(
    siteId: string,
    ref: EntryRef,
    texts: Record<string, string> = {},
    ask: string[] = [],
  ): Promise<CrossOutcome[]> {
    const st = await bridge.getEntryCrosspost(siteId, ref);
    const out: CrossOutcome[] = [];
    for (const d of st.destinations) {
      const asked = d.mode === "explicit" && ask.includes(d.id);
      if ((d.mode !== "auto" && !asked) || d.skipped || d.post) continue;
      if (d.state === "signedout") out.push({ dest: d.id, state: "signedout" });
      if (d.state !== "ready") continue;
      try {
        const url =
          d.id === "bluesky"
            ? (
                await bridge.postToBluesky(siteId, ref, {
                  text: texts.bluesky || (await bridge.previewBlueskyPost(siteId, ref)).text,
                  linkCard: true,
                })
              ).url
            : (
                await bridge.postEntryToFediverse(siteId, ref, {
                  text: texts.fediverse || (await bridge.previewFediversePost(siteId, ref)).text,
                  visibility: "",
                })
              ).url;
        out.push({ dest: d.id, state: "posted", url });
      } catch (e) {
        const detail = e instanceof Error ? e.message : String(e);
        out.push({
          dest: d.id,
          state: /signing in again/.test(detail) ? "signedout" : "failed",
          detail,
        });
      }
    }
    return out;
  }

  const bridge = {} as FakeBridge;
  for (const m of Object.keys(impl) as Method[]) {
    // A subscription is synchronous and takes a function: it can't be recorded or awaited like a call.
    if (
      m === "onCloneProgress" ||
      m === "onHeldChanged" ||
      m === "onOutboxChanged" ||
      m === "onExternalCheckChanged" ||
      m === "onDeploysChanged" ||
      m === "onFeedsChanged"
    ) {
      (bridge as unknown as Record<string, unknown>)[m] = impl[m];
      continue;
    }
    (bridge as unknown as Record<string, unknown>)[m] = async (...args: unknown[]) => {
      // An abort signal can't be cloned; the recorded call keeps only its data.
      calls.push({
        method: m,
        args: clone(args.map((a) => (a instanceof AbortSignal ? "[signal]" : a))),
      });
      const h = holds.get(m);
      if (h) {
        holds.delete(m);
        await h;
      }
      const f = failures.get(m);
      if (f && f.times > 0) {
        f.times--;
        throw f.err;
      }
      const result = await (impl[m] as (...a: unknown[]) => Promise<unknown>)(...args);
      const siteId = String(args[0] ?? "");
      let event: import("@omasiv/bridge").ActivityItem | undefined;
      if (m === "addSite") {
        const added = result as SiteSummary;
        event = { id: nextRev(), siteId: added.id, at: now(), kind: "site-added" };
      }
      if (m === "saveDraft" && (result as { changed: boolean }).changed) {
        const draft = (result as { draft: DraftRef }).draft;
        event = {
          id: nextRev(),
          siteId,
          at: now(),
          kind: "save",
          entry: draft.entry,
          draft: draft.name,
          files: 1,
        };
      }
      if (m === "saveDirect" && (result as { changed: boolean }).changed) {
        const edit = args[1] as EntryEdit;
        event = { id: nextRev(), siteId, at: now(), kind: "save", entry: edit.ref, files: 1 };
      }
      if (m === "saveFile" && (result as { changed: boolean }).changed) {
        const draft = (result as { draft: DraftRef }).draft;
        event = {
          id: nextRev(),
          siteId,
          at: now(),
          kind: "save",
          entry: draft.entry,
          draft: draft.name,
          files: 1,
        };
      }
      if (m === "sync") {
        const synced = result as SyncResult;
        if (synced.pushed.length || synced.published.length)
          event = {
            id: nextRev(),
            siteId,
            at: now(),
            kind: "sync",
            files: synced.pushed.length + synced.published.length,
          };
      }
      if (m === "publish" && !(result as { queued?: boolean }).queued) {
        const draft = args[1] as DraftRef;
        event = {
          id: nextRev(),
          siteId,
          at: now(),
          kind: "publish",
          entry: draft.entry,
          draft: draft.name,
        };
      }
      if (m === "discardDraft") {
        const draft = args[1] as DraftRef;
        event = {
          id: nextRev(),
          siteId,
          at: now(),
          kind: "discard",
          entry: draft.entry,
          draft: draft.name,
        };
      }
      if (m === "renameTerm" || m === "mergeTerms") {
        const draft = result as DraftRef;
        event = {
          id: nextRev(),
          siteId,
          at: now(),
          kind: "save",
          entry: draft.entry,
          draft: draft.name,
          files: taxonomyDrafts[taxonomyKey(siteId, draft.name)]?.edits.length,
        };
      }
      if (event) {
        activity.push(event);
        if (activity.length > 1000) activity.shift();
      }
      if (m === "removeSite") {
        for (let i = activity.length - 1; i >= 0; i--)
          if (activity[i].siteId === siteId) activity.splice(i, 1);
      }
      return result;
    };
  }
  bridge.calls = calls;
  bridge.setHealth = (r) => {
    health = clone(r);
  };
  bridge.setLinks = (r) => {
    linkReport = clone(r);
  };
  bridge.setFediverseReplies = (siteId, ref, replies, counts) => {
    const post = fediversePosts.get(fediverseKey(siteId, ref.path));
    if (!post) throw new Error("the entry has no post");
    fediverseThreads.set(post.id, {
      replies: clone(replies),
      counts: { replies: replies.length, favourites: 0, boosts: 0, ...counts },
    });
  };
  bridge.setFediverseUnlinked = (siteId, ref) => {
    const f = fediverseSites.get(siteId);
    const x = fediverse.find((y) => y.acct === f?.acct);
    const id = `s${++fediverseN}`;
    fediverseUnlinked.set(fediverseKey(siteId, ref.path), {
      url: `${x?.instance ?? ""}/@alice/${id}`,
      id,
      instance: x?.instance ?? "",
    });
  };
  bridge.deleteFediversePost = (siteId, ref) => {
    const post = fediversePosts.get(fediverseKey(siteId, ref.path));
    if (post) fediverseGone.add(post.id);
  };
  bridge.holdOutbox = (siteId, hold = true) => {
    if (hold) outboxHeld.add(siteId);
    else outboxHeld.delete(siteId);
  };
  bridge.runOutbox = async (siteId) => {
    for (const j of outboxJobs.get(siteId) ?? []) {
      if (j.state !== "waiting") continue;
      const ref = { collection: j.collection, path: j.path };
      const st = await bridge.getEntryCrosspost(siteId, ref);
      const d = st.destinations.find((x) => x.id === j.dest);
      j.at = new Date(0).toISOString();
      if (!d || d.mode === "off") {
        j.state = "leftout";
        j.reason = "This entry is not cross-posted there any more.";
      } else if (d.post) {
        j.state = "leftout";
        j.reason = "Already posted, left out.";
        j.url = d.post.url;
      } else if (d.skipped) {
        j.state = "leftout";
        j.reason = "Skipped for this entry, left out.";
      } else if (d.state === "signedout") {
        j.state = "signedout";
        j.reason = `Sign in to ${d.name} to continue.`;
      } else {
        try {
          const text = `${j.title} https://example.com/${j.path}`;
          if (j.dest === "bluesky")
            await bridge.postToBluesky(siteId, ref, { text, linkCard: false });
          else if (j.dest === "fediverse")
            await bridge.postEntryToFediverse(siteId, ref, { text, visibility: "" });
          else if (j.dest === "devto") await bridge.postEntryToDevto(siteId, ref);
          else await bridge.postEntryToMicropub(siteId, ref, { text });
          j.state = "posted";
          j.url = (await bridge.getEntryCrosspost(siteId, ref)).destinations.find(
            (x) => x.id === j.dest,
          )?.post?.url;
        } catch (e) {
          j.state = "failed";
          j.reason = (e as Error).message;
        }
      }
    }
  };
  bridge.revokeFediverse = (id) => {
    fediverseRevoked.add(id);
  };
  bridge.setExternalProgress = (siteId, done, total) => {
    externalRuns[siteId] = { running: true, done, total, cancelled: false };
    announceExternal(siteId);
  };
  bridge.finishExternalCheck = (r) => {
    if (r) linkReport = clone(r);
    for (const id of Object.keys(externalRuns)) {
      externalRuns[id] = { ...externalRuns[id], running: false };
      announceExternal(id);
    }
  };
  bridge.setOffline = (on) => {
    offline = on;
  };
  bridge.setQueue = (siteId, q) => {
    queues[siteId] = clone(q);
  };
  bridge.setHeld = (siteId, h) => {
    held[siteId] = clone(h);
    bridge.emitHeldChanged(siteId);
  };
  bridge.setValidation = (path, issues) => {
    validations[path] = clone(issues);
  };
  bridge.setDraftCheck = (ref, c) => {
    draftChecks[ref.path] = clone(c);
  };
  bridge.setPreviewOutcome = (siteId, st) => {
    previewOutcomes[siteId] = clone(st);
  };
  bridge.setDataRefOptions = (file, o) => {
    dataRefs[file] = clone(o);
  };
  bridge.setEntryLinks = (ref, l) => {
    entryLinks[ref.path] = clone(l);
  };
  bridge.setHeadings = (ref, h) => {
    headings[ref.path] = [...h];
  };
  bridge.fail = (method, err, times = 1) => failures.set(method, { err, times });
  bridge.hold = (method) => {
    let release = () => {};
    holds.set(method, new Promise<void>((r) => (release = r)));
    return () => release();
  };
  bridge.resolveSignIn = (id) => {
    const s = signIns.get(id);
    if (!s || s.done) return;
    const gitlab = s.host === "gitlab.com";
    const a: Account = gitlab
      ? {
          id: `acc${accounts.length + 1}`,
          host: "gitlab.com",
          kind: "gitlab",
          username: "sid",
          label: "sid@gitlab.com",
          createdAt: now(),
          auth: "gitlab-oauth",
          remoteId: "77",
        }
      : {
          id: `acc${accounts.length + 1}`,
          host: "github.com",
          kind: "github",
          username: "octocat",
          label: "octocat",
          createdAt: now(),
          auth: "github-app",
          remoteId: "42",
        };
    accounts = [...accounts, a];
    s.done = a;
    s.resolve(clone(a));
  };
  bridge.expireSignIn = (id) => {
    const s = signIns.get(id);
    if (!s || s.done) return;
    s.done = new Error("the sign-in code expired; start again");
    s.reject(s.done);
  };
  bridge.images = (siteId) => clone(imagesOf(siteId));
  bridge.savedFiles = savedFiles;
  bridge.emitHeldChanged = (siteId) => heldListeners.get(siteId)?.forEach((cb) => cb());
  bridge.emitOutboxChanged = (siteId) => outboxListeners.get(siteId)?.forEach((cb) => cb());
  bridge.emitExternalCheckChanged = (siteId) => announceExternal(siteId);
  // a site's event reaches its own listeners and the ones that listen to every site ("")
  bridge.emitDeploysChanged = (siteId) => {
    deployListeners.get(siteId)?.forEach((cb) => cb());
    if (siteId !== "") deployListeners.get("")?.forEach((cb) => cb());
  };
  bridge.emitFeedsChanged = () => feedListeners.forEach((cb) => cb());
  bridge.maps = {
    seedDiscovered: (id, layer) => {
      mapOf(id).found = clone({ nodes: layer.nodes, edges: layer.edges });
    },
    storedLayout: (id) => clone(mapOf(id).layout),
  };
  bridge.editMainElsewhere = (siteId, path, fields) => {
    const e = main[siteId]?.[path];
    if (!e) throw new Error(`entry ${path}: not found`);
    main[siteId][path] = { ...e, fields: { ...e.fields, ...clone(fields) }, base: nextRev() };
    bumpMain();
  };
  bridge.editDraftElsewhere = (siteId, path, fields) => {
    const d = draftsOf(siteId)[path];
    if (!d) throw new Error(`draft for ${path}: not found`);
    d.entry = { ...d.entry, fields: { ...d.entry.fields, ...clone(fields) }, base: nextRev() };
    d.updatedAt = now();
  };
  // A save is local: the draft waits for the next sync.
  for (const m of ["saveDraft", "saveFile"] as const) {
    const orig = bridge[m] as (...a: unknown[]) => Promise<{ draft: { name: string } }>;
    (bridge as unknown as Record<string, unknown>)[m] = async (...a: unknown[]) => {
      const r = await orig(...a);
      unsynced.add(`${a[0]}:${r.draft.name}`);
      return r;
    };
  }
  // The core announces each move of a site's held changes and Outbox (its events, M7). Every
  // such call is wrapped: after it settles, the page's listeners for that site hear it.
  const announce = (names: readonly string[], emit: (siteId: string) => void) => {
    for (const m of names) {
      const orig = (bridge as unknown as Record<string, (...a: unknown[]) => Promise<unknown>>)[m];
      (bridge as unknown as Record<string, unknown>)[m] = async (...a: unknown[]) => {
        try {
          return await orig(...a);
        } finally {
          emit(String(a[0]));
        }
      };
    }
  };
  announce(["saveDirect", "sync", "publish", "pushHeld", "discardHeld", "resolveHeld"], (siteId) =>
    bridge.emitHeldChanged(siteId),
  );
  announce(
    [
      "enqueueCrosspost",
      "stopOutbox",
      "resumeOutbox",
      "retryOutbox",
      "clearOutbox",
      "discardOutboxJob",
      "runOutbox",
    ],
    (siteId) => bridge.emitOutboxChanged(siteId),
  );
  return bridge;
}
