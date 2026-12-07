import type { Bridge, Collection, EntryRef, MapGraph } from "@omasiv/bridge";
import type { Screen } from "../shell/nav";
import { entryKeyOf } from "./mapOps";

/**
 * A node on the map that the research pane's detail shows. Research is never written to the
 * draft's file.
 */
export interface PlanResearchItem {
  key: string;
  title: string;
  label: string;
  missing: boolean;
  /** The node's own note on the map. Shown clamped, with a toggle when long. */
  note: string;
}

/** A note longer than this (in characters) starts clamped, with a toggle to show all of it. */
export const RESEARCH_NOTE_SHORT = 140;

/**
 * What the editor needs of a node on a map: its title, and the map it is on, so the research pane
 * can draw the part of the map connected to it.
 */
export interface PlanContext {
  title: string;
  mapTitle: string;
  /** The map's id, for opening it. */
  mapId: string;
  graph: MapGraph;
  key: string;
}

export const PLAN_WORDS = {
  draftTitle: "New draft",
  fromIdea: (idea: string, map: string) => `Based on the idea “${idea}” on “${map}”.`,
  planLabel: "Planned idea",
  researchHeading: "Research",
  researchLabel: "Research",
  researchPillTitle: "Show or hide the items linked to this on the map",
  openMap: "Open map",
  mapPick: "Map",
  researchNoMapEntry:
    "This entry is not on a map. Create one with it on the map, and what it links to appears here.",
  researchNoMapDraft:
    "Create a map to see what this draft links to. The draft is added to it when you create the draft.",
  researchCreateMap: "Create a map",
  researchPending: (title: string) => `The draft will be added to “${title}” when you create it.`,
  researchAttachFailed: "The entry could not be added to the map.",
  missing: "missing",
  missingPlan: "That planned idea is no longer on the map",
  missingPlanHelp: "The draft will be made without a link to the map.",
  linkFailed: "The draft is saved, but the map was not updated",
  openIdea: "Open idea on map",
  showNote: "Show note",
  hideNote: "Hide note",
  openFailed: "That item could not be opened.",
} as const;

/** "entry:<siteId>:<path>": the site is between the first two colons, the path is the rest. */
export function parseEntryKey(key: string): { siteId: string; path: string } | null {
  if (!key.startsWith("entry:")) return null;
  const rest = key.slice("entry:".length);
  const i = rest.indexOf(":");
  if (i < 0) return null;
  return { siteId: rest.slice(0, i), path: rest.slice(i + 1) };
}

/** The collection whose folder holds path; the longest folder wins. */
export function collectionFor(path: string, collections: Collection[]): Collection | undefined {
  let best: Collection | undefined;
  let bestLen = -1;
  for (const c of collections) {
    const folder = c.path.replace(/\/+$/, "");
    if (!folder || (path !== folder && !path.startsWith(`${folder}/`))) continue;
    if (folder.length > bestLen) {
      best = c;
      bestLen = folder.length;
    }
  }
  return best;
}

/**
 * Whether the app has a page for a research item: a note, a saved item, an entry, or a web
 * link. Other kinds and missing items are listed but not opened.
 */
export function canOpenResearch(item: PlanResearchItem): boolean {
  if (item.missing) return false;
  const type = item.key.slice(0, item.key.indexOf(":"));
  if (type === "url") return /^https?:\/\//i.test(item.key.slice("url:".length));
  return type === "note" || type === "saved" || type === "entry";
}

/** The planned node named by key, as a context, or null when the map has no such planned node. */
export function planContextOf(
  graph: MapGraph,
  key: string,
  mapTitle: string,
  mapId: string,
): PlanContext | null {
  const node = graph.nodes.find((n) => n.key === key && n.type === "plan");
  return node ? researchAround(graph, key, mapTitle, mapId) : null;
}

/** The context of any node on the map, or null when the map has no such node. */
export function researchAround(
  graph: MapGraph,
  key: string,
  mapTitle: string,
  mapId: string,
): PlanContext | null {
  const node = graph.nodes.find((n) => n.key === key);
  if (!node) return null;
  return { title: node.title, mapTitle, mapId, graph, key };
}

/**
 * Makes the planned node the entry node of the draft just created. It reads the map's latest
 * revision first, so a refresh or an edit made meanwhile is not a conflict. The node keeps its
 * edges, annotation and position; an empty title keeps the planned node's own.
 */
export async function linkPlanToDraft(
  bridge: Bridge,
  plan: { mapId: string; key: string },
  siteId: string,
  entry: EntryRef,
  title: string,
): Promise<void> {
  const map = await bridge.getMap(plan.mapId);
  await bridge.editMap(plan.mapId, map.revision, [
    { op: "draftPlan", key: plan.key, newKey: entryKeyOf(siteId, entry.path), text: title },
  ]);
}

/** One map an entry is on, with the research around the entry on that map. */
export interface EntryResearch {
  mapId: string;
  context: PlanContext;
}

/**
 * Every map that holds this entry's node, in the order the maps are listed. A map that cannot be
 * read is skipped, so one damaged map does not hide the others. Empty when the entry is on no map.
 */
export async function findEntryResearch(
  bridge: Bridge,
  siteId: string,
  path: string,
): Promise<EntryResearch[]> {
  const key = entryKeyOf(siteId, path);
  const list = await bridge.listMaps();
  const found: EntryResearch[] = [];
  for (const m of list.maps) {
    let view;
    try {
      view = await bridge.getMap(m.id);
    } catch {
      continue;
    }
    const context = researchAround(view.graph, key, view.title, view.id);
    if (context) found.push({ mapId: m.id, context });
  }
  return found;
}

/** Adds an entry to a map as an entry node, titled as the entry is. */
export async function attachEntryToMap(
  bridge: Bridge,
  mapId: string,
  siteId: string,
  path: string,
  title: string,
): Promise<void> {
  const map = await bridge.getMap(mapId);
  await bridge.editMap(mapId, map.revision, [
    {
      op: "addNode",
      node: {
        key: entryKeyOf(siteId, path),
        type: "entry",
        title: title || path,
        note: "",
        color: "",
        url: "",
      },
    },
  ]);
}

/** Opens a research item in its own screen. Throws when the item has no page to open. */
export async function openResearchItem(
  bridge: Bridge,
  go: (screen: Screen) => void,
  item: PlanResearchItem,
): Promise<void> {
  const id = item.key.slice(item.key.indexOf(":") + 1);
  if (item.key.startsWith("note:")) go({ kind: "library-notes", noteId: id });
  else if (item.key.startsWith("saved:")) go({ kind: "library", item: id });
  else if (item.key.startsWith("url:")) await bridge.openUrl(id);
  else {
    const parts = parseEntryKey(item.key);
    const schema = parts ? await bridge.getSchema(parts.siteId) : null;
    const c = parts && schema ? collectionFor(parts.path, schema.collections) : undefined;
    if (!parts || !c) throw new Error(PLAN_WORDS.openFailed);
    go({ kind: "entry", siteId: parts.siteId, ref: { collection: c.name, path: parts.path } });
  }
}
