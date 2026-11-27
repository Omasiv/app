import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { LayoutParams, LayoutPositions } from "./forceLayout";
import { createForceSim } from "./forceSim";
import { componentsOf, packedLayout } from "./packLayout";
import type { MapDisplay } from "./mapDisplay";
import { NODE_H } from "./MapShapes";

/** The layout seed: the same map always lays out its unplaced nodes the same way. */
const LAYOUT_SEED = 7;

export interface MapLayout {
  /** Where the layout puts each node: placed nodes where they are, the rest by the forces. */
  auto: LayoutPositions;
  /** Counts each Re-arrange, so the canvas can fit the new layout. */
  version: number;
  /** Lays out the nodes that are not placed again. Placed nodes never move. */
  rearrange(): void;
}

/**
 * The automatic layout of a map. A new graph or Re-arrange lays it out afresh (deterministic).
 * A change of the forces does not jump: the nodes start from where they are and glide to the
 * new balance, one simulation step per animation frame, cooling as it goes. A new change takes
 * over from the current positions; the loop stops on unmount. Nodes the author has placed,
 * saved or not yet saved, are fixed throughout.
 */
export function useMapLayout(
  nodes: MapGraphNode[] | undefined,
  edges: MapGraphEdge[] | undefined,
  placed: Record<string, { x: number; y: number }>,
  display: MapDisplay,
): MapLayout {
  const { linkDistance, repel, centre, nodeSize } = display;
  const params = useMemo<LayoutParams>(
    () => ({ linkDistance, repel, centre, minDistance: NODE_H * nodeSize * 1.6 }),
    [linkDistance, repel, centre, nodeSize],
  );
  const paramsRef = useRef(params);
  paramsRef.current = params;
  const [runs, setRuns] = useState(0);

  // The author's positions at the time of a run: a drag does not start one.
  const placedRef = useRef(placed);
  placedRef.current = placed;

  const base = useMemo(() => {
    if (!nodes || !edges) return {};
    const keys = new Set(nodes.map((n) => n.key));
    const own = placedRef.current;
    return packedLayout(
      nodes.map((n) => ({
        key: n.key,
        x: own[n.key]?.x ?? n.x ?? undefined,
        y: own[n.key]?.y ?? n.y ?? undefined,
      })),
      edges
        .filter((e) => !e.vanished && keys.has(e.from) && keys.has(e.to))
        .map((e) => ({ from: e.from, to: e.to })),
      LAYOUT_SEED,
      paramsRef.current,
    );
    // runs: Re-arrange asks for another pass over the same graph.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [nodes, edges, runs]);

  // Positions the simulation has moved the nodes to, for the layout they started from.
  const [live, setLive] = useState<{ from: LayoutPositions; at: LayoutPositions } | null>(null);
  const auto = live && live.from === base ? live.at : base;
  const current = useRef(auto);
  current.current = auto;

  const lastParams = useRef(params);
  useEffect(() => {
    if (lastParams.current === params) return;
    lastParams.current = params;
    if (!nodes || !edges) return;
    const keys = new Set(nodes.map((n) => n.key));
    const own = placedRef.current;
    const fixed = new Set(
      nodes.filter((n) => own[n.key] || (n.x != null && n.y != null)).map((n) => n.key),
    );
    const links = edges
      .filter((e) => !e.vanished && keys.has(e.from) && keys.has(e.to))
      .map((e) => ({ from: e.from, to: e.to }));
    // Each component moves on its own, so the packed shelves stay packed.
    const groups = new Map<string, number>();
    componentsOf([...keys], links).forEach((c, i) => c.forEach((k) => groups.set(k, i)));
    const sim = createForceSim(current.current, fixed, links, params, LAYOUT_SEED, groups);
    sim.setParams(params);
    let frame = 0;
    const step = () => {
      const more = sim.tick();
      setLive({ from: base, at: sim.positions() });
      if (more) frame = requestAnimationFrame(step);
    };
    frame = requestAnimationFrame(step);
    return () => cancelAnimationFrame(frame);
    // Starts on a change of the forces, from the positions as they are then.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [params]);

  const rearrange = useCallback(() => setRuns((n) => n + 1), []);
  return { auto, version: runs, rearrange };
}
