import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Field } from "../../src";
import { renderThemed } from "../support/render";

describe("Field", () => {
  it("insets plain-text content to line up with its help line", () => {
    renderThemed(
      <Field label="Permission" help="Help line">
        Not allowed yet
      </Field>,
    );
    const text = screen.getByText("Not allowed yet");
    const help = screen.getByText("Help line");
    // Both carry the same horizontal inset (2.5), so the two lines share a left edge.
    expect(text.closest("div")).toBeTruthy();
    expect(getComputedStyle(text.parentElement!).paddingLeft).toBe(
      getComputedStyle(help).paddingLeft,
    );
  });
});
