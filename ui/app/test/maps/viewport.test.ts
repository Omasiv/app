import { describe, expect, it } from "vitest";
import {
  MAX_ZOOM,
  MIN_ZOOM,
  boundsOf,
  fitView,
  panBy,
  transformOf,
  wheelKind,
  zoomAt,
  zoomFactor,
} from "../../src/maps/viewport";

describe("viewport", () => {
  it("zoomAt keeps the pointer point fixed", () => {
    const view = { x: 30, y: -20, zoom: 1.5 };
    const p = { x: 200, y: 120 };
    const worldBefore = { x: (p.x - view.x) / view.zoom, y: (p.y - view.y) / view.zoom };
    const after = zoomAt(view, p, 2);
    expect(after.zoom).toBeCloseTo(3);
    const worldAfter = { x: (p.x - after.x) / after.zoom, y: (p.y - after.y) / after.zoom };
    expect(worldAfter.x).toBeCloseTo(worldBefore.x);
    expect(worldAfter.y).toBeCloseTo(worldBefore.y);
  });

  it("clamps zoom to 0.05 to 8", () => {
    const view = { x: 0, y: 0, zoom: 1 };
    expect(MIN_ZOOM).toBe(0.05);
    expect(MAX_ZOOM).toBe(8);
    expect(zoomAt(view, { x: 0, y: 0 }, 100).zoom).toBe(8);
    expect(zoomAt(view, { x: 0, y: 0 }, 0.001).zoom).toBe(0.05);
  });

  it("fits a graph much larger than the canvas, centred", () => {
    const b = boundsOf(
      [
        { x: -2000, y: -1000 },
        { x: 2000, y: 1000 },
      ],
      100,
      30,
    );
    expect(b).toEqual({ minX: -2100, minY: -1030, maxX: 2100, maxY: 1030 });
    const v = fitView(b, { width: 800, height: 600 });
    expect(v.zoom).toBeLessThan(0.2);
    expect(v.zoom).toBeGreaterThanOrEqual(MIN_ZOOM);
    // The middle of the graph is the middle of the canvas.
    expect(v.x).toBeCloseTo(400);
    expect(v.y).toBeCloseTo(300);
    // Every corner is on the canvas.
    expect(b!.minX * v.zoom + v.x).toBeGreaterThanOrEqual(0);
    expect(b!.maxX * v.zoom + v.x).toBeLessThanOrEqual(800);
  });

  it("tells a pinch, a mouse wheel and a two-finger scroll apart", () => {
    const e = { ctrlKey: false, deltaMode: 0, deltaX: 0, deltaY: 0 };
    expect(wheelKind({ ...e, ctrlKey: true, deltaY: 3.5 })).toBe("pinch");
    expect(wheelKind({ ...e, deltaY: 100 })).toBe("wheel");
    expect(wheelKind({ ...e, deltaMode: 1, deltaY: 3 })).toBe("wheel");
    expect(wheelKind({ ...e, deltaY: 7.25 })).toBe("scroll");
    expect(wheelKind({ ...e, deltaX: 12, deltaY: 100 })).toBe("scroll");
  });

  it("zooms exponentially: equal turns give equal ratios, and a pinch is more sensitive", () => {
    expect(zoomFactor("wheel", -100) * zoomFactor("wheel", 100)).toBeCloseTo(1);
    expect(zoomFactor("wheel", -200)).toBeCloseTo(zoomFactor("wheel", -100) ** 2);
    expect(zoomFactor("pinch", -5)).toBeGreaterThan(zoomFactor("wheel", -5));
    expect(transformOf({ x: 1, y: 2, zoom: 3 })).toBe("translate(1 2) scale(3)");
  });

  it("panBy moves the view by the drag", () => {
    expect(panBy({ x: 1, y: 2, zoom: 1 }, 5, -3)).toEqual({ x: 6, y: -1, zoom: 1 });
  });
});
