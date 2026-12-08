import type { MapEdge, MapGraph, MapNode, MapPosition } from "@omasiv/bridge";

/** The identity of an entry: the site, then the path (core EntryKey). */
export const entryKeyOf = (siteId: string, path: string) => `entry:${siteId}:${path}`;

/** Only web addresses are opened from a map; anything else (javascript:, file:) is refused. */
export const isWebUrl = (url: string) => /^https?:\/\//i.test(url.trim());

/**
 * A web address as a link node: the key is the core's URLKey (lowercase scheme and host, no
 * fragment, no trailing slash, "|" encoded), and url is the same address. Null when the text is
 * not an http or https address.
 */
export function webAddress(raw: string): { key: string; url: string } | null {
  let u: URL;
  try {
    u = new URL(raw.trim());
  } catch {
    return null;
  }
  if (u.protocol !== "http:" && u.protocol !== "https:") return null;
  u.hash = "";
  if (u.pathname.length > 1 && u.pathname.endsWith("/")) u.pathname = u.pathname.slice(0, -1);
  let url = u.toString();
  if (u.pathname === "/" && !u.search && url.endsWith("/")) url = url.slice(0, -1);
  return { key: `url:${url.replace(/\|/g, "%7C")}`, url };
}

/** A planned idea: the map owns it, so it has no key yet (the core generates one). */
export const planNode = (title: string, note: string): MapNode => ({
  key: "",
  type: "plan",
  title: title.trim(),
  note: note.trim(),
  color: "",
  url: "",
});

/** Something the author can add to a map, found by search. */
export interface MapCandidate {
  key: string;
  type: MapNode["type"];
  title: string;
  /** Shown under the title: a collection, a site, tags. */
  detail: string;
  /** Already a node on the map. */
  onMap: boolean;
  node: MapNode;
}

/** The candidates whose title or detail contains the query, ignoring case. */
export function filterCandidates(list: MapCandidate[], query: string): MapCandidate[] {
  const q = query.trim().toLowerCase();
  if (!q) return list;
  return list.filter(
    (c) => c.title.toLowerCase().includes(q) || c.detail.toLowerCase().includes(q),
  );
}

/** An edge as an edge op takes it: its identity and the author's fields, nothing drawn. */
export const toEdge = (e: MapEdge): MapEdge => ({
  from: e.from,
  to: e.to,
  kind: e.kind,
  reason: e.reason,
  label: e.label,
});

/** A node colour: empty for the default, or a hex colour. */
export const validColour = (c: string) => c === "" || /^#[0-9a-f]{3,8}$/i.test(c);

/** The saved positions of a graph's nodes, by key. Nodes without one are left out. */
export function positionsOf(graph: Pick<MapGraph, "nodes">): Record<string, MapPosition> {
  const out: Record<string, MapPosition> = {};
  for (const n of graph.nodes) if (n.x !== null && n.y !== null) out[n.key] = { x: n.x, y: n.y };
  return out;
}
