import { expect, test } from "vitest";
import { geometry, type LiveEdit } from "../../src/media/LiveCanvas";

const edit = (changes: Partial<LiveEdit> = {}): LiveEdit => ({
  rotate: 0,
  flipH: false,
  flipV: false,
  crop: null,
  width: "",
  canvas: null,
  fill: { mode: "none" },
  ...changes,
});

test("rotation precedes fractional cropping and resizing", () => {
  expect(
    geometry(
      { w: 1200, h: 800 },
      edit({ rotate: 90, crop: { x: 0.25, y: 0.1, w: 0.5, h: 0.5 }, width: 200 }),
    ),
  ).toEqual({
    rot: { w: 800, h: 1200 },
    cut: { x: 200, y: 120, w: 400, h: 600 },
    box: { w: 200, h: 300 },
    out: { w: 200, h: 300 },
  });
});

test("width never enlarges the cropped picture", () => {
  expect(geometry({ w: 100, h: 50 }, edit({ width: 1000 })).out).toEqual({ w: 100, h: 50 });
});

test("a small canvas scales down proportionally and a large canvas never scales up", () => {
  expect(geometry({ w: 1000, h: 800 }, edit({ canvas: { w: 300, h: 200 } }))).toMatchObject({
    out: { w: 300, h: 200 },
    box: { w: 250, h: 200 },
  });
  expect(geometry({ w: 100, h: 80 }, edit({ canvas: { w: 300, h: 200 } }))).toMatchObject({
    out: { w: 300, h: 200 },
    box: { w: 100, h: 80 },
  });
});

test("a subpixel crop retains at least one pixel", () => {
  expect(
    geometry({ w: 10, h: 10 }, edit({ crop: { x: 0.1, y: 0.1, w: 0.001, h: 0.001 } })).box,
  ).toEqual({ w: 1, h: 1 });
});
