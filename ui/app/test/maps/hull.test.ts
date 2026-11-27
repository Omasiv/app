import { describe, expect, it } from "vitest";
import { convexHull } from "../../src/maps/hull";

describe("convexHull", () => {
  it("keeps the outer corners and drops inner and collinear points", () => {
    const h = convexHull([
      { x: 0, y: 0 },
      { x: 10, y: 0 },
      { x: 10, y: 10 },
      { x: 0, y: 10 },
      { x: 5, y: 5 },
      { x: 5, y: 0 },
    ]);
    expect(h).toHaveLength(4);
    expect(h).toEqual(
      expect.arrayContaining([
        { x: 0, y: 0 },
        { x: 10, y: 0 },
        { x: 10, y: 10 },
        { x: 0, y: 10 },
      ]),
    );
  });

  it("returns one or two points as they are", () => {
    expect(convexHull([{ x: 1, y: 1 }])).toEqual([{ x: 1, y: 1 }]);
    expect(
      convexHull([
        { x: 3, y: 0 },
        { x: 1, y: 0 },
      ]),
    ).toEqual([
      { x: 1, y: 0 },
      { x: 3, y: 0 },
    ]);
  });
});
