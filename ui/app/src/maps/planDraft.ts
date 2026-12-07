import type { Bridge, Collection, EntryRef, MapGraph } from "@omasiv/bridge";
import { entryKeyOf } from "./mapOps";
import { MAP_WORDS } from "./words";

/** The deepest the research pane looks: links to links to links, three steps out. */
export const RESEARCH_MAX_DEPTH = 3;
/** The most items the pane lists at once. */
export const RESEARCH_LIMIT = 50;
/** The depths the pane offers. */
export const RESEARCH_DEPTHS = [1, 2, 3] as const;
export type ResearchDepth = (typeof RESEARCH_DEPTHS)[number];

/**
 * A node the planned idea reaches on the map. It is shown beside the draft and never written to
 * its file. `steps` counts links from the idea; a tag costs no step, so items that share a tag
 * are as near as the tag's own neighbours. `via` names the node the path came through, if any.
 */
export interface PlanResearchItem {
  key: string;
  title: string;
  label: string;
  reason: string;
  missing: boolean;
  steps: number;
  via: string;
}

/** What the editor needs of a planned node: its titles and everything it reaches within the max depth. */
export interface PlanContext {
  title: string;
  mapTitle: string;
  research: PlanResearchItem[];
}

export const PLAN_WORDS = {
  draftTitle: "New draft",
  fromIdea: (idea: string, map: string) => `Draft from the planned idea “${idea}” on “${map}”.`,
  researchLabel: "Research",
  researchPillTitle: "Show or hide the items linked to this idea on the map",
  researchHeading: "Research",
  researchHide: "Hide",
  researchHelp: "From the map. Not saved in the draft.",
  researchDepthLabel: "How many steps out to look",
  researchEmpty: "Nothing on the map is within this many steps of the idea.",
  stepsLabel: (n: number) => (n === 1 ? "1 step" : `${n} steps`),
  via: (title: string) => `via ${title}`,
  limitNote: (shown: number, total: number) =>
    `Showing ${shown} of ${total}. Use fewer steps to see less.`,
  missing: "missing",
  missingPlan: "That planned idea is no longer on the map",
  missingPlanHelp: "The draft will be made without a link to the map.",
  linkFailed: "The draft is saved, but the map was not updated",
  openIdea: "Open idea on map",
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

interface Reach {
  steps: number;
  reason: string;
  via: string;
}

/**
 * The planned node named by key and everything it reaches within RESEARCH_MAX_DEPTH, or null when
 * the map has no such node. Links count in either direction, and only the edges the map shows
 * count: not excluded, not vanished. Tags are pass-through: entering one costs no step.
 */
export function planContextOf(graph: MapGraph, key: string, mapTitle: string): PlanContext | null {
  const node = graph.nodes.find((n) => n.key === key && n.type === "plan");
  if (!node) return null;
  const byKey = new Map(graph.nodes.map((n) => [n.key, n]));

  const adj = new Map<string, { other: string; reason: string }[]>();
  const link = (from: string, to: string, reason: string) => {
    const list = adj.get(from) ?? [];
    list.push({ other: to, reason });
    adj.set(from, list);
  };
  for (const e of graph.edges) {
    if (e.excluded || e.vanished) continue;
    const why = e.manual ? e.label : e.reason;
    link(e.from, e.to, why);
    link(e.to, e.from, why);
  }

  // A 0-1 search: a step to a tag costs nothing, a step to anything else costs one. Steps only ever
  // fall on a revisit, so the loop ends.
  const reach = new Map<string, Reach>([[key, { steps: 0, reason: "", via: "" }]]);
  const queue: string[] = [key];
  while (queue.length > 0) {
    const cur = queue.shift()!;
    const here = reach.get(cur)!;
    for (const { other, reason } of adj.get(cur) ?? []) {
      const n = byKey.get(other);
      if (!n || other === key) continue;
      const cost = n.type === "tag" ? 0 : 1;
      const steps = here.steps + cost;
      if (steps > RESEARCH_MAX_DEPTH) continue;
      const prev = reach.get(other);
      if (prev && prev.steps <= steps) continue;
      const viaTitle = cur === key ? "" : byKey.get(cur)?.title || cur;
      reach.set(other, { steps, reason, via: viaTitle });
      if (cost === 0) queue.unshift(other);
      else queue.push(other);
    }
  }

  const research: PlanResearchItem[] = [];
  for (const [k, r] of reach) {
    const n = byKey.get(k);
    if (!n || k === key || n.type === "tag") continue;
    research.push({
      key: n.key,
      title: n.title || n.key,
      label: MAP_WORDS.typeNames[n.type],
      reason: r.reason,
      missing: !!n.missing,
      steps: r.steps,
      via: r.via,
    });
  }
  research.sort((a, b) => a.steps - b.steps || a.title.localeCompare(b.title));
  return { title: node.title, mapTitle, research };
}

/** The items within `depth` steps, capped at RESEARCH_LIMIT, with the count before the cap. */
export function visibleResearch(
  items: PlanResearchItem[],
  depth: ResearchDepth,
): { shown: PlanResearchItem[]; total: number } {
  const within = items.filter((i) => i.steps <= depth);
  return { shown: within.slice(0, RESEARCH_LIMIT), total: within.length };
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
