import { describe, expect, it } from "vitest";
import { forceLayout, MIN_DISTANCE } from "../../src/maps/forceLayout";

const MIN = 40;

function dist(a: { x: number; y: number }, b: { x: number; y: number }) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

describe("forceLayout", () => {
  it("keeps saved positions and places new nodes without overlap", () => {
    const nodes = [
      { key: "a", x: 0, y: 0 },
      { key: "b", x: 10, y: 0 },
      ...Array.from({ length: 12 }, (_, i) => ({ key: `n${i}` })),
    ];
    const edges = [
      { from: "a", to: "n0" },
      { from: "n0", to: "n1" },
      { from: "b", to: "n5" },
    ];
    const out = forceLayout(nodes, edges, 3);
    expect(out.a).toEqual({ x: 0, y: 0 });
    expect(out.b).toEqual({ x: 10, y: 0 });
    const fixed = new Set(["a", "b"]);
    const keys = nodes.map((n) => n.key);
    for (const k of keys) expect(out[k]).toBeDefined();
    for (let i = 0; i < keys.length; i++) {
      for (let j = i + 1; j < keys.length; j++) {
        const ki = keys[i]!;
        const kj = keys[j]!;
        if (fixed.has(ki) && fixed.has(kj)) continue;
        expect(dist(out[ki]!, out[kj]!)).toBeGreaterThanOrEqual(MIN - 1e-6);
      }
    }
  });

  it("is deterministic for a seed", () => {
    const nodes = Array.from({ length: 8 }, (_, i) => ({ key: `k${i}` }));
    const edges = [
      { from: "k0", to: "k1" },
      { from: "k2", to: "k3" },
    ];
    const first = forceLayout(nodes, edges, 42);
    expect(forceLayout(nodes, edges, 42)).toEqual(first);
    expect(forceLayout(nodes, edges, 43)).not.toEqual(first);
  });

  it("keeps fixed positions and separates 300 new nodes by the minimum distance", () => {
    const fixed = Array.from({ length: 5 }, (_, i) => ({ key: `f${i}`, x: i * 10, y: -i * 7 }));
    const free = Array.from({ length: 300 }, (_, i) => ({ key: `n${i}` }));
    const edges = free.slice(1).map((n, i) => ({ from: free[i]!.key, to: n.key }));
    const out = forceLayout([...fixed, ...free], edges, 9);
    for (const f of fixed) expect(out[f.key]).toEqual({ x: f.x, y: f.y });
    const keys = Object.keys(out);
    let min = Infinity;
    for (let i = 0; i < keys.length; i++) {
      for (let j = i + 1; j < keys.length; j++) {
        const fixedPair = keys[i]!.startsWith("f") && keys[j]!.startsWith("f");
        if (fixedPair) continue;
        min = Math.min(min, dist(out[keys[i]!]!, out[keys[j]!]!));
      }
    }
    expect(min).toBeGreaterThanOrEqual(MIN_DISTANCE - 1e-6);
  });

  it("lays out 500 nodes and 800 edges quickly", () => {
    const nodes = Array.from({ length: 500 }, (_, i) => ({ key: `k${i}` }));
    const edges = Array.from({ length: 800 }, (_, i) => ({
      from: `k${i % 500}`,
      to: `k${(i * 37 + 11) % 500}`,
    }));
    const start = performance.now();
    const out = forceLayout(nodes, edges, 1);
    expect(performance.now() - start).toBeLessThan(1500);
    expect(Object.keys(out)).toHaveLength(500);
  });
});
