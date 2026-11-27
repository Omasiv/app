import { describe, expect, it } from "vitest";
import { componentsOf, coreKeys, packedLayout } from "../../src/maps/packLayout";
import { CORE_FIT_ZOOM, boundsOf, fitView, MIN_ZOOM } from "../../src/maps/viewport";

const chain = (prefix: string, n: number) =>
  Array.from({ length: n - 1 }, (_, i) => ({ from: `${prefix}${i}`, to: `${prefix}${i + 1}` }));
const keysOf = (prefix: string, n: number) => Array.from({ length: n }, (_, i) => `${prefix}${i}`);

const nodes = [
  ...keysOf("a", 14),
  ...keysOf("b", 4),
  ...keysOf("c", 3),
  ...keysOf("o", 9), // orphans
].map((key) => ({ key }));
const edges = [...chain("a", 14), ...chain("b", 4), ...chain("c", 3)];

describe("componentsOf", () => {
  it("groups linked nodes, largest first, orphans alone", () => {
    const comps = componentsOf(
      nodes.map((n) => n.key),
      edges,
    );
    expect(comps.map((c) => c.length)).toEqual([14, 4, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1]);
    expect(comps[0]![0]).toBe("a0");
  });
});

describe("packedLayout", () => {
  it("is deterministic for the same input, seed and params", () => {
    const p = { linkDistance: 180, repel: 1.2, centre: 0.3 };
    expect(packedLayout(nodes, edges, 7, p)).toEqual(packedLayout(nodes, edges, 7, p));
    expect(packedLayout([...nodes].reverse(), edges, 7, p)).toEqual(
      packedLayout(nodes, edges, 7, p),
    );
  });

  it("puts the main component at the middle and the small ones in tidy rows below it", () => {
    const out = packedLayout(nodes, edges, 7);
    const main = keysOf("a", 14).map((k) => out[k]!);
    const mainBottom = Math.max(...main.map((p) => p.y));
    const mainMidX = (Math.min(...main.map((p) => p.x)) + Math.max(...main.map((p) => p.x))) / 2;
    expect(Math.abs(mainMidX)).toBeLessThan(1);
    for (const k of [...keysOf("b", 4), ...keysOf("c", 3), ...keysOf("o", 9)])
      expect(out[k]!.y).toBeGreaterThan(mainBottom);
    // Orphans share a few shelves instead of flying out: far narrower than a ring of 9 hops.
    const ox = keysOf("o", 9).map((k) => out[k]!.x);
    expect(Math.max(...ox) - Math.min(...ox)).toBeLessThan(2500);
  });

  it("keeps the nodes of every component apart from the other components", () => {
    const out = packedLayout(nodes, edges, 7);
    const box = (ks: string[]) =>
      boundsOf(
        ks.map((k) => out[k]!),
        0,
        0,
      )!;
    const a = box(keysOf("a", 14));
    const b = box(keysOf("b", 4));
    const c = box(keysOf("c", 3));
    const apart = (p: typeof a, q: typeof a) =>
      p.maxX < q.minX || q.maxX < p.minX || p.maxY < q.minY || q.maxY < p.minY;
    expect(apart(a, b) && apart(a, c) && apart(b, c)).toBe(true);
  });

  it("never moves a placed node, and leaves its component where it is", () => {
    const placed = nodes.map((n) => (n.key === "b1" ? { ...n, x: 900, y: -700 } : n));
    const out = packedLayout(placed, edges, 7);
    expect(out.b1).toEqual({ x: 900, y: -700 });
    const bs = keysOf("b", 4).map((k) => out[k]!);
    expect(Math.min(...bs.map((p) => p.y))).toBeLessThan(0);
  });
});

describe("core fit", () => {
  it("frames the largest cluster and ignores far-off orphans", () => {
    const keys = nodes.map((n) => n.key);
    expect(coreKeys(keys, edges)).toEqual(keysOf("a", 14).sort());
    // No real cluster: everything is framed.
    expect(coreKeys(["x", "y"], [{ from: "x", to: "y" }])).toEqual(["x", "y"]);
  });

  it("does not shrink the core below the floor, but a show-all fit may", () => {
    const wide = boundsOf(
      [
        { x: -6000, y: -3000 },
        { x: 6000, y: 3000 },
      ],
      100,
      30,
    );
    const size = { width: 900, height: 600 };
    expect(fitView(wide, size, 60, CORE_FIT_ZOOM).zoom).toBe(CORE_FIT_ZOOM);
    const all = fitView(wide, size, 60, MIN_ZOOM);
    expect(all.zoom).toBeLessThan(CORE_FIT_ZOOM);
    expect(all.zoom).toBeGreaterThanOrEqual(MIN_ZOOM);
  });
});
