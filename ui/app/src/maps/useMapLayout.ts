import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { forceLayout, type LayoutPositions } from "./forceLayout";
import type { MapDisplay } from "./mapDisplay";
import { NODE_H } from "./MapShapes";

/** The layout seed: the same map always lays out its unplaced nodes the same way. */
const LAYOUT_SEED = 7;
/** A slider drag re-runs the layout once it pauses this long. */
export const FORCE_DELAY = 300;

type Forces = Pick<MapDisplay, "linkDistance" | "repel" | "centre" | "nodeSize">;

export interface MapLayout {
  /** Where the layout puts each node: placed nodes where they are, the rest by the forces. */
  auto: LayoutPositions;
  /** Counts each re-run the forces or Re-arrange caused, so the canvas can fit the new layout. */
  version: number;
  /** Lays out the nodes that are not placed again. Placed nodes never move. */
  rearrange(): void;
}

/**
 * The automatic layout of a map. It runs again when the graph changes, when the forces settle
 * (debounced, so a slider drag does not re-run it at every step) and on rearrange. Nodes the
 * author has placed, saved or not yet saved, are fixed in every run.
 */
export function useMapLayout(
  nodes: MapGraphNode[] | undefined,
  edges: MapGraphEdge[] | undefined,
  placed: Record<string, { x: number; y: number }>,
  display: MapDisplay,
): MapLayout {
  const forces: Forces = {
    linkDistance: display.linkDistance,
    repel: display.repel,
    centre: display.centre,
    nodeSize: display.nodeSize,
  };
  const [settled, setSettled] = useState(forces);
  const [runs, setRuns] = useState(0);
  const [version, setVersion] = useState(0);
  const first = useRef(true);
  useEffect(() => {
    const same =
      settled.linkDistance === forces.linkDistance &&
      settled.repel === forces.repel &&
      settled.centre === forces.centre &&
      settled.nodeSize === forces.nodeSize;
    if (same) return;
    const t = setTimeout(() => setSettled(forces), FORCE_DELAY);
    return () => clearTimeout(t);
    // The forces are read by value.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [forces.linkDistance, forces.repel, forces.centre, forces.nodeSize, settled]);

  // The author's positions at the time of a run: a drag does not start one.
  const placedRef = useRef(placed);
  placedRef.current = placed;

  const auto = useMemo(() => {
    if (!nodes || !edges) return {};
    const keys = new Set(nodes.map((n) => n.key));
    const own = placedRef.current;
    return forceLayout(
      nodes.map((n) => ({
        key: n.key,
        x: own[n.key]?.x ?? n.x ?? undefined,
        y: own[n.key]?.y ?? n.y ?? undefined,
      })),
      edges
        .filter((e) => !e.vanished && keys.has(e.from) && keys.has(e.to))
        .map((e) => ({ from: e.from, to: e.to })),
      LAYOUT_SEED,
      {
        linkDistance: settled.linkDistance,
        repel: settled.repel,
        centre: settled.centre,
        minDistance: NODE_H * settled.nodeSize * 1.6,
      },
    );
    // runs: Re-arrange asks for another pass over the same graph and forces.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [nodes, edges, settled, runs]);

  // A pass caused by the forces or Re-arrange (not the first one) tells the canvas to fit again.
  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    setVersion((v) => v + 1);
  }, [settled, runs]);

  const rearrange = useCallback(() => setRuns((n) => n + 1), []);
  return { auto, version, rearrange };
}
