/** A canvas view: the screen position of the world origin, and the scale. */
export interface CanvasView {
  x: number;
  y: number;
  zoom: number;
}

export interface ViewPoint {
  x: number;
  y: number;
}

/** Low enough that a map of several hundred nodes fits the canvas. */
export const MIN_ZOOM = 0.05;
/** High enough to read small text of a large map. */
export const MAX_ZOOM = 8;
/** A fit of the core cluster never goes below this: nodes stay big enough to read. */
export const CORE_FIT_ZOOM = 0.25;

/** The SVG transform of a view. */
export const transformOf = (v: CanvasView) => `translate(${v.x} ${v.y}) scale(${v.zoom})`;

/** Pixels of a wheel event: lines are about 16 px. */
export const wheelPixels = (e: { deltaMode: number; deltaY: number }) =>
  e.deltaMode === 1 ? e.deltaY * 16 : e.deltaY;

/**
 * What a wheel event means: a pinch on a trackpad arrives as a wheel with ctrlKey; a mouse wheel
 * steps in whole, large deltas along y only; anything else is a two-finger scroll, which pans.
 */
export function wheelKind(e: {
  ctrlKey: boolean;
  deltaMode: number;
  deltaX: number;
  deltaY: number;
}): "pinch" | "wheel" | "scroll" {
  if (e.ctrlKey) return "pinch";
  if (e.deltaMode === 1) return "wheel";
  if (e.deltaX === 0 && Number.isInteger(e.deltaY) && Math.abs(e.deltaY) >= 50) return "wheel";
  return "scroll";
}

/** The zoom factor of a wheel or pinch: exponential, so equal turns zoom equal amounts. */
export const zoomFactor = (kind: "pinch" | "wheel", px: number) =>
  Math.exp(-px * (kind === "pinch" ? 0.01 : 0.002));

const clampZoom = (z: number) => Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, z));

/**
 * Zooms by factor around a screen point: the world point under the pointer stays under it.
 * The zoom is clamped to MIN_ZOOM..MAX_ZOOM.
 */
export function zoomAt(view: CanvasView, point: ViewPoint, factor: number): CanvasView {
  const zoom = clampZoom(view.zoom * factor);
  const ratio = zoom / view.zoom;
  return {
    x: point.x - (point.x - view.x) * ratio,
    y: point.y - (point.y - view.y) * ratio,
    zoom,
  };
}

/** Pans by a screen distance. */
export function panBy(view: CanvasView, dx: number, dy: number): CanvasView {
  return { x: view.x + dx, y: view.y + dy, zoom: view.zoom };
}

/** The box around some points, grown by a half width and half height; null when there are none. */
export function boundsOf(
  points: ViewPoint[],
  hw: number,
  hh: number,
): { minX: number; minY: number; maxX: number; maxY: number } | null {
  if (points.length === 0) return null;
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  for (const p of points) {
    minX = Math.min(minX, p.x);
    maxX = Math.max(maxX, p.x);
    minY = Math.min(minY, p.y);
    maxY = Math.max(maxY, p.y);
  }
  return { minX: minX - hw, minY: minY - hh, maxX: maxX + hw, maxY: maxY + hh };
}

/** The view that puts a point of the map in the middle of the canvas at a zoom. */
export function centerOn(
  p: { x: number; y: number },
  size: { width: number; height: number },
  zoom: number,
): CanvasView {
  return { x: size.width / 2 - p.x * zoom, y: size.height / 2 - p.y * zoom, zoom };
}

/**
 * The view that fits the given world bounds in a viewport of size, with a margin. The zoom never
 * goes above 1, so a small map is not blown up.
 */
export function fitView(
  bounds: { minX: number; minY: number; maxX: number; maxY: number } | null,
  size: { width: number; height: number },
  margin = 60,
  /** The lowest zoom a fit may use; a bigger area is then cropped, not shrunk to dots. */
  minZoom = MIN_ZOOM,
): CanvasView {
  if (!bounds) return { x: size.width / 2, y: size.height / 2, zoom: 1 };
  const w = Math.max(1, bounds.maxX - bounds.minX);
  const h = Math.max(1, bounds.maxY - bounds.minY);
  const fit = Math.min((size.width - margin * 2) / w, (size.height - margin * 2) / h, 1);
  const zoom = Math.max(clampZoom(fit), Math.min(1, minZoom));
  const cx = (bounds.minX + bounds.maxX) / 2;
  const cy = (bounds.minY + bounds.maxY) / 2;
  return { x: size.width / 2 - cx * zoom, y: size.height / 2 - cy * zoom, zoom };
}
