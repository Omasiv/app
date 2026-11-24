import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { Kbd } from "../../src";
import { renderThemed } from "../support/render";

describe("Kbd cap", () => {
  it("draws a raised keycap: a thicker bottom edge than the flat key", () => {
    renderThemed(
      <>
        <Kbd>K</Kbd>
        <Kbd cap>S</Kbd>
      </>,
    );
    const flat = getComputedStyle(screen.getByText("K"));
    const cap = getComputedStyle(screen.getByText("S"));
    expect(screen.getByText("S").tagName).toBe("KBD");
    expect(parseFloat(cap.borderBottomWidth)).toBe(2);
    expect(parseFloat(flat.borderBottomWidth)).toBe(1);
  });
});
