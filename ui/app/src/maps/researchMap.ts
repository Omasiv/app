import type { MapGraph, MapGraphEdge, MapGraphNode } from "@omasiv/bridge";
import { forceLayout } from "./forceLayout";

export interface ConnectedPart {
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  /** Where each node is drawn, in map units: its saved position, or a force-directed one. */
  positions: Record<string, { x: number; y: number }>;
}

/**
 * The part of the map connected to key, however many steps away: every node reachable along the
 * edges the map shows (not excluded, not vanished), tags included. Other parts of the map are left
 * out. Null when the map has no node with that key.
 */
export function connectedPart(graph: MapGraph, key: string): ConnectedPart | null {
  if (!graph.nodes.some((n) => n.key === key)) return null;
  const live = graph.edges.filter((e) => !e.excluded && !e.vanished);
  const adj = new Map<string, string[]>();
  for (const e of live) {
    adj.set(e.from, [...(adj.get(e.from) ?? []), e.to]);
    adj.set(e.to, [...(adj.get(e.to) ?? []), e.from]);
  }
  const seen = new Set<string>([key]);
  const queue = [key];
  while (queue.length > 0) {
    const cur = queue.shift()!;
    for (const next of adj.get(cur) ?? []) {
      if (seen.has(next)) continue;
      seen.add(next);
      queue.push(next);
    }
  }
  const nodes = graph.nodes.filter((n) => seen.has(n.key));
  const edges = live.filter((e) => seen.has(e.from) && seen.has(e.to));
  // A saved position is kept exactly; the rest are placed around the connected ones.
  const placed = forceLayout(
    nodes.map((n) => ({
      key: n.key,
      x: n.x ?? undefined,
      y: n.y ?? undefined,
    })),
    edges.map((e) => ({ from: e.from, to: e.to })),
  );
  return { nodes, edges, positions: placed };
}
