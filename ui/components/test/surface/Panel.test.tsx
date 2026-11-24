import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { colors } from "@pressroom/theme";
import { Button, Panel } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Panel", () => {
  it("is flat by default: its children on the page, with no border, radius or shadow", () => {
    renderThemed(<Panel testID="p">Hello</Panel>);
    expect(screen.getByText("Hello")).toBeTruthy();
    const p = screen.getByTestId("p");
    expect(getComputedStyle(p).backgroundColor).toMatch(/^(transparent|rgba\(0, 0, 0, 0\)|)$/);
    expect(css(p, "box-shadow")).toMatch(/^(none|)$/);
    expect(css(p, "border-top-width")).toMatch(/^(0|0px|)$/);
    expect(css(p, "border-top-left-radius")).toMatch(/^(0|0px|)$/);
  });

  it("floating stays elevated: panel colour, border and the float shadow", () => {
    renderThemed(
      <Panel testID="f" floating>
        b
      </Panel>,
      { scheme: "dark" },
    );
    const f = screen.getByTestId("f");
    expect(css(f, "background-color")).toBe(colors.dark.panel);
    expect(css(f, "box-shadow")).toMatch(/0 2px 6px/);
    expect(css(f, "border-top-width")).toBe("1px");
  });

  it("danger is a red rule along the top, not a box", () => {
    renderThemed(
      <Panel testID="d" danger>
        Remove
      </Panel>,
    );
    const d = screen.getByTestId("d");
    expect(css(d, "border-top-width")).toBe("1px");
    expect(css(d, "border-top-color")).toBe(colors.light.red);
    expect(css(d, "border-left-width")).toMatch(/^(0|0px|)$/);
  });

  it("default buttons take the panel colour of each scheme", () => {
    renderThemed(<Button>b</Button>, { scheme: "dark" });
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.dark.panel);
  });
});
