import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { Panel } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Panel", () => {
  it("renders its children on the panel colour", () => {
    renderThemed(<Panel testID="p">Hello</Panel>);
    expect(screen.getByText("Hello")).toBeTruthy();
    expect(css(screen.getByTestId("p"), "background-color")).toBe("#ffffff");
  });
  it("floats with a stronger shadow", () => {
    renderThemed(<><Panel testID="a">a</Panel><Panel testID="b" floating>b</Panel></>);
    expect(css(screen.getByTestId("b"), "box-shadow")).not.toBe(css(screen.getByTestId("a"), "box-shadow"));
  });
});
