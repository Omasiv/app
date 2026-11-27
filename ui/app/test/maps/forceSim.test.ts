import { describe, expect, it } from "vitest";
import { forceLayout } from "../../src/maps/forceLayout";
import { ALPHA_MIN, createForceSim } from "../../src/maps/forceSim";

const nodes = [
  { key: "pin", x: 0, y: 0 },
  ...Array.from({ length: 30 }, (_, i) => ({ key: `n${i}` })),
];
const edges = Array.from({ length: 29 }, (_, i) => ({ from: `n${i}`, to: `n${i + 1}` }));
const start = forceLayout(nodes, edges, 3);
const fixed = new Set(["pin"]);

function run(params: object, seed = 3) {
  const sim = createForceSim(start, fixed, edges, params, seed);
  sim.setParams(params);
  let ticks = 0;
  while (sim.tick() && ticks < 1000) ticks++;
  return { out: sim.positions(), ticks };
}

describe("createForceSim", () => {
  it("is deterministic for the same start, params and seed", () => {
    expect(run({ linkDistance: 300 }).out).toEqual(run({ linkDistance: 300 }).out);
  });

  it("starts from the given positions and cools to a stop", () => {
    const sim = createForceSim(start, fixed, edges, {});
    expect(sim.positions()).toEqual(start);
    expect(sim.tick()).toBe(false);
    sim.setParams({ linkDistance: 250 });
    expect(sim.tick()).toBe(true);
    const { ticks } = run({ linkDistance: 250 });
    expect(ticks).toBeGreaterThan(10);
    expect(ticks).toBeLessThan(400);
    const done = createForceSim(start, fixed, edges, {});
    done.reheat(ALPHA_MIN / 2);
    expect(done.tick()).toBe(false);
  });

  it("moves a little each step, and never a fixed node", () => {
    const sim = createForceSim(start, fixed, edges, { linkDistance: 300 });
    sim.setParams({ linkDistance: 300 });
    sim.tick();
    const next = sim.positions();
    for (const k of Object.keys(start)) {
      const d = Math.hypot(next[k]!.x - start[k]!.x, next[k]!.y - start[k]!.y);
      expect(d).toBeLessThan(80);
    }
    expect(next.pin).toEqual({ x: 0, y: 0 });
    expect(run({ repel: 3, centre: 1 }).out.pin).toEqual({ x: 0, y: 0 });
  });

  it("a longer link distance settles wider", () => {
    const width = (o: Record<string, { x: number; y: number }>) => {
      const xs = Object.values(o).map((p) => p.x);
      return Math.max(...xs) - Math.min(...xs);
    };
    expect(width(run({ linkDistance: 400 }).out)).toBeGreaterThan(
      width(run({ linkDistance: 80 }).out),
    );
  });

  it("is cheap for 500 nodes", () => {
    const many = Array.from({ length: 500 }, (_, i) => ({ key: `k${i}` }));
    const links = Array.from({ length: 700 }, (_, i) => ({
      from: `k${i % 500}`,
      to: `k${(i * 37 + 11) % 500}`,
    }));
    const sim = createForceSim(forceLayout(many, links, 1), new Set(), links, {});
    sim.setParams({ repel: 2 });
    const t = performance.now();
    for (let i = 0; i < 30; i++) sim.tick();
    expect((performance.now() - t) / 30).toBeLessThan(25);
  });
});
