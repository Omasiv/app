import type { MapEdgeKind, MapGraphEdge, MapGraphNode, MapNodeType } from "@pressroom/bridge";

/** How many hubs the overview lists. */
export const HUB_COUNT = 5;

export interface MapOverviewStats {
  nodes: number;
  edges: number;
  /** Nodes with no edge to another node on the map (an edge to a node not drawn does not count). */
  orphans: number;
  byNode: Partial<Record<MapNodeType, number>>;
  byEdge: Partial<Record<MapEdgeKind, number>>;
  /** The most connected nodes, most first; ties by title then key. Nodes with no edge are not hubs. */
  hubs: { node: MapGraphNode; degree: number }[];
  missing: MapGraphNode[];
}

/** The numbers behind the overview, from the nodes and edges that are drawn. */
export function mapOverview(nodes: MapGraphNode[], edges: MapGraphEdge[]): MapOverviewStats {
  const degree = new Map<string, number>();
  const byEdge: MapOverviewStats["byEdge"] = {};
  const known = new Set(nodes.map((n) => n.key));
  for (const e of edges) {
    byEdge[e.kind] = (byEdge[e.kind] ?? 0) + 1;
    for (const k of [e.from, e.to]) if (known.has(k)) degree.set(k, (degree.get(k) ?? 0) + 1);
  }
  const byNode: MapOverviewStats["byNode"] = {};
  for (const n of nodes) byNode[n.type] = (byNode[n.type] ?? 0) + 1;
  const hubs = nodes
    .filter((n) => (degree.get(n.key) ?? 0) > 0)
    .map((node) => ({ node, degree: degree.get(node.key) ?? 0 }))
    .sort(
      (a, b) =>
        b.degree - a.degree ||
        a.node.title.localeCompare(b.node.title) ||
        (a.node.key < b.node.key ? -1 : 1),
    )
    .slice(0, HUB_COUNT);
  return {
    nodes: nodes.length,
    edges: edges.length,
    orphans: nodes.filter((n) => !degree.has(n.key)).length,
    byNode,
    byEdge,
    hubs,
    missing: nodes.filter((n) => n.missing),
  };
}

/** The edges that touch a node, split by direction, each with the node at the other end. */
export function connectionsOf(
  key: string,
  nodes: MapGraphNode[],
  edges: MapGraphEdge[],
): { edge: MapGraphEdge; other: MapGraphNode; outgoing: boolean }[] {
  const byKey = new Map(nodes.map((n) => [n.key, n]));
  const out: { edge: MapGraphEdge; other: MapGraphNode; outgoing: boolean }[] = [];
  for (const edge of edges) {
    if (edge.from !== key && edge.to !== key) continue;
    const outgoing = edge.from === key;
    const other = byKey.get(outgoing ? edge.to : edge.from);
    if (other) out.push({ edge, other, outgoing });
  }
  return out;
}
