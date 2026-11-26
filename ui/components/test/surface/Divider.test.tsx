import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { colors } from "@pressroom/theme";
import { Divider } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Divider", () => {
  it("is a horizontal hairline separator by default", () => {
    renderThemed(<Divider />);
    const d = screen.getByRole("separator");
    expect(d.getAttribute("aria-orientation")).toBe("horizontal");
    expect(css(d, "height")).toBe("1px");
    expect(css(d, "background-color")).toBe(colors.light.hair);
  });

  it("can stand vertically between columns", () => {
    renderThemed(<Divider orientation="vertical" />);
    const d = screen.getByRole("separator");
    expect(d.getAttribute("aria-orientation")).toBe("vertical");
    expect(css(d, "width")).toBe("1px");
  });

  it("can be inset from both ends", () => {
    renderThemed(
      <>
        <Divider testID="a" />
        <Divider testID="b" inset={16} />
      </>,
    );
    const m = (id: string) =>
      screen
        .getByTestId(id)
        .className.split(" ")
        .filter((c) => /^_m[lrxh]?-/.test(c));
    expect(m("b")).not.toEqual(m("a"));
  });
});

it("uses navigable group headings and includes the count, including zero", () => {
  renderThemed(
    <>
      <Divider title="Today" count={0} />
      <Divider title="Older" count={3} as="h2" />
    </>,
  );
  expect(screen.getByRole("heading", { level: 3, name: /Today.*0/ })).toBeTruthy();
  expect(screen.getByRole("heading", { level: 2, name: /Older.*3/ })).toBeTruthy();
  expect(screen.queryByRole("separator")).toBeNull();
});
