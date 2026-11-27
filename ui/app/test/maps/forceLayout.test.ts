import { describe, expect, it } from "vitest";
import { forceLayout } from "../../src/maps/forceLayout";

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
});
