import { describe, expect, it } from "vitest";
import { MAX_ZOOM, MIN_ZOOM, panBy, zoomAt } from "../../src/maps/viewport";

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

  it("clamps zoom to 0.2 to 4", () => {
    const view = { x: 0, y: 0, zoom: 1 };
    expect(MIN_ZOOM).toBe(0.2);
    expect(MAX_ZOOM).toBe(4);
    expect(zoomAt(view, { x: 0, y: 0 }, 100).zoom).toBe(4);
    expect(zoomAt(view, { x: 0, y: 0 }, 0.001).zoom).toBe(0.2);
  });

  it("panBy moves the view by the drag", () => {
    expect(panBy({ x: 1, y: 2, zoom: 1 }, 5, -3)).toEqual({ x: 6, y: -1, zoom: 1 });
  });
});
