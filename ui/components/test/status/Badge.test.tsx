import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { colors } from "@pressroom/theme";
import { Badge } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Badge", () => {
  it("takes its state's colours in each scheme", () => {
    const { unmount } = renderThemed(<Badge state="draft">Draft</Badge>);
    expect(css(screen.getByText("Draft"), "color")).toBe(colors.light.blue);
    unmount();
    renderThemed(<Badge state="draft">Draft</Badge>, { scheme: "dark" });
    expect(css(screen.getByText("Draft"), "color")).toBe(colors.dark.blue);
  });
  it("cuts long text with an ellipsis at maxWidth", () => {
    renderThemed(
      <Badge state="neutral" maxWidth={72}>
        a-very-long-tag-name
      </Badge>,
    );
    const el = screen.getByText("a-very-long-tag-name");
    expect(css(el, "max-width")).toBe("72px");
    expect(css(el, "text-overflow")).toBe("ellipsis");
  });
});
