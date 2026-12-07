import type { LibraryFilter, Screen } from "./nav";

const LIBRARY_FILTERS: readonly LibraryFilter[] = [
  "highlights",
  "discussion",
  "nocopy",
  "hn",
  "other",
];

/**
 * Every screen has one address. Home and onboarding live outside a site; everything else is under
 * /sites/:siteId. The address is the single source of truth for where the app is (ADR 0038).
 */
const enc = encodeURIComponent;
const q = (o: Record<string, string | undefined>) => {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries(o)) if (v !== undefined && v !== "") p.set(k, v);
  const s = p.toString();
  return s ? `?${s}` : "";
};

export function screenPath(s: Screen): string {
  switch (s.kind) {
    case "loading":
      return "/loading";
    case "home":
      return "/home";
    case "dev":
      return "/dev";
    case "onboarding":
      return `/welcome/${s.step}${q({ from: s.fromSettings })}`;
    case "collection":
      return `/sites/${enc(s.siteId)}/collections/${enc(s.collection)}${q({ field: s.term?.field, value: s.term?.value })}`;
    case "new-entry":
      return `/sites/${enc(s.siteId)}/collections/${enc(s.collection)}/new${q({ map: s.plan?.mapId, plan: s.plan?.key })}`;
    case "entry":
      return `/sites/${enc(s.siteId)}/entry${q({ c: s.ref.collection, p: s.ref.path, ...(s.line ? { l: String(s.line) } : {}) })}`;
    case "overview":
      return `/sites/${enc(s.siteId)}/overview`;
    case "media":
      return `/sites/${enc(s.siteId)}/media`;
    case "taxonomies":
      return `/sites/${enc(s.siteId)}/taxonomies`;
    case "drafts":
      return `/sites/${enc(s.siteId)}/drafts`;
    case "health":
      return `/sites/${enc(s.siteId)}/health`;
    case "deploys":
      return `/sites/${enc(s.siteId)}/deploys`;
    case "file":
      return `/sites/${enc(s.siteId)}/files/${enc(s.name)}`;
    case "library":
      return `/library${q({ item: s.item, filter: s.filter })}`;
    case "library-notes":
      return s.noteId ? `/library/notes/${enc(s.noteId)}` : "/library/notes";
    case "library-scratchpad":
      return "/library/scratchpad";
    case "library-maps":
      return `/library/maps${q({ new: s.create ? "1" : undefined })}`;
    case "library-map":
      return `/library/maps/${enc(s.mapId)}`;
    case "explore":
      return `/reader/explore${q({ source: s.source })}`;
    case "reader":
      return `/reader${q({ source: s.source, folder: s.folder, item: s.item, all: s.all ? "1" : undefined })}`;
    // No site selected (Home, Library, Reader): the account settings have an address of their own.
    case "settings":
      return `${s.siteId ? `/sites/${enc(s.siteId)}` : ""}/settings/${s.tab}${q({ edit: s.edit })}`;
  }
}

const TABS = [
  "git",
  "storage",
  "atproto",
  "fediverse",
  "micropub",
  "devto",
  "deploy-hosts",
  "library",
  "appearance",
  "keyboard",
  "capture",
  "sync",
  "notifications",
  "about",
  "general",
  "collections",
  "media",
  "deploy",
  "openweb",
  "feed",
  "seo",
] as const;

/** The screen at an address; anything unknown is the loading screen. */
/** The screen an outside address (a notification's, a menu's, a deep link's) leads to, or null when it leads nowhere. */
export function screenForTarget(target: string): Screen | null {
  if (!target.startsWith("/")) return null;
  const screen = parseScreen(target);
  return screen.kind === "loading" ? null : screen;
}

export function parseScreen(pathname: string, search = ""): Screen {
  const params = new URLSearchParams(search);
  const parts = pathname.split("/").filter(Boolean).map(decodeURIComponent);
  const loading: Screen = { kind: "loading" };
  if (parts[0] === "home") return { kind: "home" };
  if (parts[0] === "dev") return { kind: "dev" };
  if (parts[0] === "library") {
    if (parts[1] === "notes")
      return parts[2] ? { kind: "library-notes", noteId: parts[2] } : { kind: "library-notes" };
    if (parts[1] === "scratchpad") return { kind: "library-scratchpad" };
    if (parts[1] === "maps") {
      if (parts.length === 2)
        return params.get("new") === "1"
          ? { kind: "library-maps", create: true }
          : { kind: "library-maps" };
      if (parts.length === 3) return { kind: "library-map", mapId: parts[2]! };
      return loading;
    }
    if (parts.length > 1) return loading;
    const f = params.get("filter") as LibraryFilter | null;
    return {
      kind: "library",
      ...(params.get("item") ? { item: params.get("item")! } : {}),
      ...(f && LIBRARY_FILTERS.includes(f) ? { filter: f } : {}),
    };
  }
  if (parts[0] === "reader" && parts[1] === "explore")
    return { kind: "explore", ...(params.get("source") ? { source: params.get("source")! } : {}) };
  if (parts[0] === "reader") {
    return {
      kind: "reader",
      ...(params.get("source") ? { source: params.get("source")! } : {}),
      ...(params.get("folder") ? { folder: params.get("folder")! } : {}),
      ...(params.get("item") ? { item: params.get("item")! } : {}),
      ...(params.get("all") === "1" ? { all: true } : {}),
    };
  }
  if (parts[0] === "settings") {
    return (TABS as readonly string[]).includes(parts[1] ?? "")
      ? {
          kind: "settings",
          siteId: "",
          tab: parts[1] as (typeof TABS)[number],
          ...(params.get("edit") ? { edit: params.get("edit")! } : {}),
        }
      : loading;
  }
  if (parts[0] === "welcome" && (parts[1] === "sign-in" || parts[1] === "add-site")) {
    return {
      kind: "onboarding",
      step: parts[1],
      ...(params.get("from") ? { fromSettings: params.get("from")! } : {}),
    };
  }
  if (parts[0] !== "sites" || !parts[1]) return loading;
  const siteId = parts[1];
  const [, , area, a, b] = parts;
  switch (area) {
    case "collections":
      if (!a) return loading;
      if (b === "new") {
        const mapId = params.get("map");
        const key = params.get("plan");
        return {
          kind: "new-entry",
          siteId,
          collection: a,
          ...(mapId && key ? { plan: { mapId, key } } : {}),
        };
      }
      return {
        kind: "collection",
        siteId,
        collection: a,
        ...(params.get("field") && params.get("value")
          ? { term: { field: params.get("field")!, value: params.get("value")! } }
          : {}),
      };
    case "entry": {
      const c = params.get("c"),
        p = params.get("p");
      return c && p
        ? {
            kind: "entry",
            siteId,
            ref: { collection: c, path: p },
            ...(Number(params.get("l")) > 0 ? { line: Number(params.get("l")) } : {}),
          }
        : loading;
    }
    case "overview":
      return { kind: "overview", siteId };
    case "media":
      return { kind: "media", siteId };
    case "taxonomies":
      return { kind: "taxonomies", siteId };
    case "drafts":
      return { kind: "drafts", siteId };
    case "health":
      return { kind: "health", siteId };
    case "deploys":
      return { kind: "deploys", siteId };
    case "files":
      return a ? { kind: "file", siteId, name: a } : loading;
    case "settings":
      return (TABS as readonly string[]).includes(a)
        ? {
            kind: "settings",
            siteId,
            tab: a as (typeof TABS)[number],
            ...(params.get("edit") ? { edit: params.get("edit")! } : {}),
          }
        : loading;
    default:
      return loading;
  }
}
