import type { CanvasView } from "./viewport";

type Point = { x: number; y: number };
export type Bounds = { minX: number; minY: number; maxX: number; maxY: number };

/** How the map's bounds are laid into a minimap box: a scale and where the bounds start. */
export interface MiniFrame {
  scale: number;
  /** The box position of the bounds' top-left corner. */
  ox: number;
  oy: number;
}

/** Fits the bounds in a box (with padding), centred, at one scale for both axes. */
export function miniFrame(
  bounds: Bounds,
  box: { width: number; height: number },
  pad = 6,
): MiniFrame {
  const w = Math.max(1, bounds.maxX - bounds.minX);
  const h = Math.max(1, bounds.maxY - bounds.minY);
  const scale = Math.min((box.width - pad * 2) / w, (box.height - pad * 2) / h);
  return {
    scale,
    ox: (box.width - w * scale) / 2,
    oy: (box.height - h * scale) / 2,
  };
}

export function worldToMini(p: Point, bounds: Bounds, f: MiniFrame): Point {
  return { x: (p.x - bounds.minX) * f.scale + f.ox, y: (p.y - bounds.minY) * f.scale + f.oy };
}

/** The map point under a point of the minimap box. */
export function miniToWorld(p: Point, bounds: Bounds, f: MiniFrame): Point {
  return { x: (p.x - f.ox) / f.scale + bounds.minX, y: (p.y - f.oy) / f.scale + bounds.minY };
}

/** What the canvas shows, as a rectangle of the map. */
export function viewRect(
  view: CanvasView,
  size: { width: number; height: number },
): { x: number; y: number; w: number; h: number } {
  return {
    x: -view.x / view.zoom,
    y: -view.y / view.zoom,
    w: size.width / view.zoom,
    h: size.height / view.zoom,
  };
}
