import type { MapGraphEdge, MapGraphNode, MapNodeType } from "@pressroom/bridge";
import { miniFrame, worldToMini } from "./minimap";
import { packedLayout } from "./packLayout";
import { boundsOf } from "./viewport";

/** The thumbnail box, in pixels. */
export const THUMB_W = 260;
export const THUMB_H = 120;

/** A map with more nodes than this is drawn from its first nodes only: a preview, not the map. */
const THUMB_NODE_CAP = 300;

export interface Thumbnail {
  dots: { key: string; type: MapNodeType; x: number; y: number }[];
  lines: { x1: number; y1: number; x2: number; y2: number }[];
}

const round = (n: number) => Math.round(n * 10) / 10;

/**
 * A static picture of a map: the author's saved positions where the map has them, and a cheap
 * deterministic layout (the same one as the canvas, fixed seed) for the rest, fitted to the
 * thumbnail box. The same map always gives the same picture.
 */
export function thumbnail(nodes: MapGraphNode[], edges: MapGraphEdge[]): Thumbnail {
  const ns = nodes.slice(0, THUMB_NODE_CAP);
  const keys = new Set(ns.map((n) => n.key));
  const es = edges.filter((e) => !e.vanished && keys.has(e.from) && keys.has(e.to));
  if (ns.length === 0) return { dots: [], lines: [] };
  const pos = packedLayout(
    ns.map((n) => ({ key: n.key, x: n.x ?? undefined, y: n.y ?? undefined })),
    es,
    1,
  );
  const placed = ns.filter((n) => pos[n.key]);
  const bounds = boundsOf(
    placed.map((n) => pos[n.key]!),
    0,
    0,
  )!;
  const frame = miniFrame(bounds, { width: THUMB_W, height: THUMB_H }, 12);
  const at = (k: string) => {
    const m = worldToMini(pos[k]!, bounds, frame);
    return { x: round(m.x), y: round(m.y) };
  };
  return {
    dots: placed.map((n) => ({ key: n.key, type: n.type, ...at(n.key) })),
    lines: es
      .filter((e) => pos[e.from] && pos[e.to])
      .map((e) => {
        const a = at(e.from);
        const b = at(e.to);
        return { x1: a.x, y1: a.y, x2: b.x, y2: b.y };
      }),
  };
}
