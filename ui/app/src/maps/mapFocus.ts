import type { MapGraphEdge } from "@pressroom/bridge";

/** What the author has selected: a node by key, or an edge by its id. */
export type MapSelection = { kind: "node"; key: string } | { kind: "edge"; id: string };

export const edgeId = (e: Pick<MapGraphEdge, "from" | "to" | "kind">) =>
  `${e.from}|${e.to}|${e.kind}`;

/** The kinds of edge, each with its own colour and dash. */
export const EDGE_KINDS = ["link", "note-link", "relation", "tag", "manual"] as const;

export interface Focus {
  /** The nodes drawn at full strength: the selected node and its neighbours, or an edge's ends. */
  nodes: Set<string>;
  /** The edges drawn at full strength: those at the selected node, or the selected edge. */
  edges: Set<string>;
}

/** What stands out for a selection: everything else is dimmed. Null when nothing is selected. */
export function focusOf(selection: MapSelection | null, edges: MapGraphEdge[]): Focus | null {
  if (!selection) return null;
  const nodes = new Set<string>();
  const ids = new Set<string>();
  if (selection.kind === "node") {
    nodes.add(selection.key);
    for (const e of edges) {
      if (e.from !== selection.key && e.to !== selection.key) continue;
      nodes.add(e.from);
      nodes.add(e.to);
      ids.add(edgeId(e));
    }
  } else {
    ids.add(selection.id);
    for (const e of edges) {
      if (edgeId(e) !== selection.id) continue;
      nodes.add(e.from);
      nodes.add(e.to);
    }
  }
  return { nodes, edges: ids };
}
