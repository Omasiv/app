import type { MapEdgeKind, MapGraphEdge, MapGraphNode, MapNodeType } from "@pressroom/bridge";
import { useCallback, useEffect, useState } from "react";

/** The node kinds the filter lists, in legend order. */
export const NODE_KINDS: MapNodeType[] = ["entry", "note", "saved", "url", "tag", "plan"];

/** What the author has switched off. A view setting: kept on this device, never in the map files. */
export interface MapFilter {
  hideOrphans: boolean;
  hiddenNodes: string[];
  hiddenEdges: string[];
}

export const NO_FILTER: MapFilter = { hideOrphans: false, hiddenNodes: [], hiddenEdges: [] };

export function isFiltering(f: MapFilter): boolean {
  return f.hideOrphans || f.hiddenNodes.length > 0 || f.hiddenEdges.length > 0;
}

/**
 * The nodes and edges that pass the filter. Edges of a hidden kind go, and so does any edge with a
 * hidden end. Orphans (nodes with no edge in the whole graph) go with Hide orphans; hiding an edge
 * kind does not turn its nodes into orphans.
 */
export function applyFilter(
  nodes: MapGraphNode[],
  edges: MapGraphEdge[],
  filter: MapFilter,
): { nodes: MapGraphNode[]; edges: MapGraphEdge[] } {
  if (!isFiltering(filter)) return { nodes, edges };
  const hiddenN = new Set(filter.hiddenNodes);
  const hiddenE = new Set(filter.hiddenEdges);
  const linked = new Set<string>();
  for (const e of edges) {
    linked.add(e.from);
    linked.add(e.to);
  }
  const keep = new Set(
    nodes
      .filter((n) => !hiddenN.has(n.type) && !(filter.hideOrphans && !linked.has(n.key)))
      .map((n) => n.key),
  );
  return {
    nodes: nodes.filter((n) => keep.has(n.key)),
    edges: edges.filter((e) => !hiddenE.has(e.kind) && keep.has(e.from) && keep.has(e.to)),
  };
}

/** Switches one kind on or off in a list of hidden kinds. */
export function toggleKind<T extends string>(hidden: string[], kind: T, shown: boolean): string[] {
  const without = hidden.filter((k) => k !== kind);
  return shown ? without : [...without, kind];
}

const keyOf = (mapId: string) => `pr-map-filter-v1:${mapId}`;

const strings = (v: unknown): string[] =>
  Array.isArray(v) ? v.filter((x): x is string => typeof x === "string") : [];

function load(mapId: string): MapFilter {
  try {
    const s = JSON.parse(localStorage.getItem(keyOf(mapId)) ?? "null") as Record<
      string,
      unknown
    > | null;
    if (!s || typeof s !== "object") return NO_FILTER;
    return {
      hideOrphans: s.hideOrphans === true,
      hiddenNodes: strings(s.hiddenNodes),
      hiddenEdges: strings(s.hiddenEdges),
    };
  } catch {
    return NO_FILTER;
  }
}

/** One map's filter, saved on this device as it changes. */
export function useMapFilter(mapId: string): [MapFilter, (p: Partial<MapFilter>) => void] {
  const [state, setState] = useState({ mapId, filter: load(mapId) });
  useEffect(() => {
    setState((s) => (s.mapId === mapId ? s : { mapId, filter: load(mapId) }));
  }, [mapId]);
  const filter = state.mapId === mapId ? state.filter : load(mapId);
  const set = useCallback(
    (p: Partial<MapFilter>) => {
      setState((s) => {
        const next = { ...(s.mapId === mapId ? s.filter : load(mapId)), ...p };
        try {
          if (isFiltering(next)) localStorage.setItem(keyOf(mapId), JSON.stringify(next));
          else localStorage.removeItem(keyOf(mapId));
        } catch {
          /* kept for this session only */
        }
        return { mapId, filter: next };
      });
    },
    [mapId],
  );
  return [filter, set];
}

export type { MapEdgeKind };
