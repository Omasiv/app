import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { nodeLabel } from "./nodeLabel";

/** How well a name matches: lower is better. */
const EXACT = 0;
const PREFIX = 1;
const WORD = 2;
const SUBSTRING = 3;
const TAG = 4;

function tier(text: string, q: string): number | null {
  const t = text.toLowerCase();
  if (t === q) return EXACT;
  if (t.startsWith(q)) return PREFIX;
  if (t.split(/[\s\-_/.:]+/).some((w) => w.startsWith(q))) return WORD;
  if (t.includes(q)) return SUBSTRING;
  return null;
}

/** The tag names on each node: the titles of the tag nodes it is joined to by a tag edge. */
function tagsOf(nodes: MapGraphNode[], edges: MapGraphEdge[]): Map<string, string[]> {
  const tagNodes = new Map(nodes.filter((n) => n.type === "tag").map((n) => [n.key, n.title]));
  const out = new Map<string, string[]>();
  const add = (key: string, tag: string) => out.set(key, [...(out.get(key) ?? []), tag]);
  for (const e of edges) {
    if (e.kind !== "tag") continue;
    const ta = tagNodes.get(e.to);
    const tb = tagNodes.get(e.from);
    if (ta !== undefined) add(e.from, ta);
    if (tb !== undefined) add(e.to, tb);
  }
  return out;
}

/**
 * The nodes that match a query, best first: an exact name, then a name that starts with it, then
 * one with a word that does, then one that contains it, then one whose tag matches; ties go to
 * the node with more connections. Matches the label shown, the title, the note and the tags.
 */
export function searchNodes(
  nodes: MapGraphNode[],
  edges: MapGraphEdge[],
  query: string,
): MapGraphNode[] {
  const q = query.trim().toLowerCase();
  if (!q) return [];
  const deg = new Map<string, number>();
  for (const e of edges) {
    deg.set(e.from, (deg.get(e.from) ?? 0) + 1);
    deg.set(e.to, (deg.get(e.to) ?? 0) + 1);
  }
  const tags = tagsOf(nodes, edges);
  const scored: { n: MapGraphNode; t: number }[] = [];
  for (const n of nodes) {
    let best: number | null = null;
    const names = [nodeLabel(n), n.title, n.note];
    for (const s of names) {
      const t = s ? tier(s, q) : null;
      if (t !== null && (best === null || t < best)) best = t;
    }
    if (best === null || best > WORD) {
      for (const tag of tags.get(n.key) ?? []) {
        if (tier(tag, q) !== null) {
          best = best === null ? TAG : Math.min(best, TAG);
          break;
        }
      }
    }
    if (best !== null) scored.push({ n, t: best });
  }
  return scored
    .sort((a, b) => a.t - b.t || (deg.get(b.n.key) ?? 0) - (deg.get(a.n.key) ?? 0))
    .map((s) => s.n);
}
