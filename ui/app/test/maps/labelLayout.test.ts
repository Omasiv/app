import { describe, expect, it } from "vitest";
import { declutter, degrees, type LabelBox } from "../../src/maps/labelLayout";

const box = (key: string, x: number, y: number, priority: number, w = 60, h = 12): LabelBox => ({
  key,
  x,
  y,
  w,
  h,
  priority,
});

describe("declutter", () => {
  it("keeps every label when there is room", () => {
    const kept = declutter([box("a", 0, 0, 1), box("b", 100, 0, 1), box("c", 0, 40, 1)]);
    expect([...kept].sort()).toEqual(["a", "b", "c"]);
  });

  it("drops a label that would cover a more important one", () => {
    const kept = declutter([box("low", 10, 0, 1), box("hub", 0, 0, 9)]);
    expect([...kept]).toEqual(["hub"]);
  });

  it("is deterministic: ties go by key, whatever the input order", () => {
    const a = [box("x", 0, 0, 1), box("y", 20, 0, 1), box("z", 400, 0, 1)];
    expect([...declutter(a)].sort()).toEqual(["x", "z"]);
    expect([...declutter([...a].reverse())].sort()).toEqual(["x", "z"]);
  });

  it("never drops a label for one that was itself dropped", () => {
    // b overlaps a (kept); c overlaps only b, so c has room.
    const kept = declutter([box("a", 0, 0, 9), box("b", 50, 0, 5), box("c", 105, 0, 1)]);
    expect([...kept].sort()).toEqual(["a", "c"]);
  });

  it("shows more labels as the zoom opens space", () => {
    const at = (z: number) =>
      declutter(Array.from({ length: 20 }, (_, i) => box(`n${i}`, i * 30 * z, 0, 20 - i, 50, 12)))
        .size;
    expect(at(0.5)).toBeLessThan(at(2));
    expect(at(4)).toBe(20);
  });

  it("is quick for 500 labels", () => {
    const labels = Array.from({ length: 500 }, (_, i) =>
      box(`n${i}`, (i * 37) % 900, (i * 91) % 600, i % 7),
    );
    const t = performance.now();
    declutter(labels);
    expect(performance.now() - t).toBeLessThan(100);
  });
});

describe("degrees", () => {
  it("counts the links at each node", () => {
    const d = degrees([
      { from: "a", to: "b" },
      { from: "a", to: "c" },
    ]);
    expect(d.get("a")).toBe(2);
    expect(d.get("b")).toBe(1);
  });
});
