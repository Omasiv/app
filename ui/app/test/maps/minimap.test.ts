import { describe, expect, it } from "vitest";
import { miniFrame, miniToWorld, viewRect, worldToMini } from "../../src/maps/minimap";
import { minimapVisible, MINIMAP_AUTO_NODES } from "../../src/maps/mapDisplay";

const bounds = { minX: -100, minY: -50, maxX: 300, maxY: 150 };
const box = { width: 200, height: 120 };

describe("minimap coordinates", () => {
  it("fits the bounds in the box, centred, and round-trips points", () => {
    const f = miniFrame(bounds, box, 10);
    // 400 x 200 in 180 x 100: limited by the width.
    expect(f.scale).toBeCloseTo(0.45);
    const tl = worldToMini({ x: bounds.minX, y: bounds.minY }, bounds, f);
    const br = worldToMini({ x: bounds.maxX, y: bounds.maxY }, bounds, f);
    expect(tl.x).toBeCloseTo(10);
    expect(br.x).toBeCloseTo(190);
    expect(tl.y + br.y).toBeCloseTo(box.height);
    const p = { x: 42, y: 17 };
    const back = miniToWorld(worldToMini(p, bounds, f), bounds, f);
    expect(back.x).toBeCloseTo(p.x);
    expect(back.y).toBeCloseTo(p.y);
  });

  it("works out the rectangle the canvas shows", () => {
    // Panned so the map origin is at (100, 50) on screen, at 200%.
    const r = viewRect({ x: 100, y: 50, zoom: 2 }, { width: 800, height: 600 });
    expect(r).toEqual({ x: -50, y: -25, w: 400, h: 300 });
  });

  it("shows by default only above the node threshold, unless chosen", () => {
    expect(minimapVisible("auto", MINIMAP_AUTO_NODES)).toBe(false);
    expect(minimapVisible("auto", MINIMAP_AUTO_NODES + 1)).toBe(true);
    expect(minimapVisible("on", 3)).toBe(true);
    expect(minimapVisible("off", 500)).toBe(false);
  });
});
