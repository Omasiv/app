import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { CropBox, cropBetween, cropResize } from "../../src";
import { renderThemed } from "../support/render";

const picture = { w: 1000, h: 500 };
const box = { x: 0.1, y: 0.2, w: 0.5, h: 0.5 };

describe("CropBox", () => {
  it("is a named group that can take focus, with its size in pixels", () => {
    renderThemed(<CropBox value={box} picture={picture} onChange={() => {}} />);
    const group = screen.getByRole("group", { name: /^Crop box, 500 by 250 pixels/ });
    expect(group.getAttribute("tabindex")).toBe("0");
  });

  it("moves one pixel with an arrow key, ten with Shift", async () => {
    const onChange = vi.fn();
    renderThemed(<CropBox value={box} picture={picture} onChange={onChange} />);
    const user = userEvent.setup();
    screen.getByRole("group", { name: /^Crop box/ }).focus();
    await user.keyboard("{ArrowRight}");
    expect(onChange.mock.lastCall?.[0].x).toBeCloseTo(0.1 + 1 / 1000);
    await user.keyboard("{Shift>}{ArrowDown}{/Shift}");
    expect(onChange.mock.lastCall?.[0].y).toBeCloseTo(0.2 + 10 / 500);
  });

  it("resizes from the bottom-right with Option and an arrow key, keeping the shape", async () => {
    const onChange = vi.fn();
    // A square in pixels (200 × 200 on a 1000 × 500 picture), with room to grow.
    const square = { x: 0.1, y: 0.2, w: 0.2, h: 0.4 };
    renderThemed(<CropBox value={square} picture={picture} ratio={1} onChange={onChange} />);
    const user = userEvent.setup();
    screen.getByRole("group", { name: /^Crop box/ }).focus();
    await user.keyboard("{Alt>}{ArrowRight}{/Alt}");
    const next = onChange.mock.lastCall?.[0];
    // The width grows by a pixel, and the height follows to keep it square.
    expect(next.w).toBeCloseTo(0.2 + 1 / 1000);
    expect(next.h * picture.h).toBeCloseTo(next.w * picture.w);
  });

  it("never moves the box off the picture", async () => {
    const onChange = vi.fn();
    renderThemed(
      <CropBox value={{ x: 0.5, y: 0, w: 0.5, h: 1 }} picture={picture} onChange={onChange} />,
    );
    const user = userEvent.setup();
    screen.getByRole("group", { name: /^Crop box/ }).focus();
    await user.keyboard("{ArrowRight}{ArrowUp}");
    expect(onChange.mock.lastCall?.[0]).toMatchObject({ x: 0.5, y: 0 });
  });
});

describe("cropBetween", () => {
  it("spans a drag from any corner to the other, as a free box", () => {
    const b = cropBetween(0.6, 0.7, 0.2, 0.3, picture, null);
    expect(b.x).toBeCloseTo(0.2);
    expect(b.y).toBeCloseTo(0.3);
    expect(b.w).toBeCloseTo(0.4);
    expect(b.h).toBeCloseTo(0.4);
  });

  it("grows the height from the width when a shape is kept", () => {
    const b = cropBetween(0, 0, 0.5, 0.1, picture, 1);
    expect(b.x).toBe(0);
    expect(b.y).toBe(0);
    expect(b.w * picture.w).toBeCloseTo(b.h * picture.h);
  });
});

describe("cropResize", () => {
  it("drags a corner and keeps the opposite corner put", () => {
    const next = cropResize({ x: 0.2, y: 0.2, w: 0.4, h: 0.4 }, "tl", -0.1, -0.1, picture, null);
    expect(next.x + next.w).toBeCloseTo(0.6);
    expect(next.y + next.h).toBeCloseTo(0.6);
    expect(next.x).toBeCloseTo(0.1);
  });
});
