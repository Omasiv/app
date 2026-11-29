import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { colors } from "@omasiv/theme";
import userEvent from "@testing-library/user-event";
import { Badge, StatusBadge } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Badge", () => {
  it("takes its state's colours in each scheme", () => {
    const { unmount } = renderThemed(<Badge state="draft">Draft</Badge>);
    expect(css(screen.getByText("Draft"), "color")).toBe(colors.light.blue);
    unmount();
    renderThemed(<Badge state="draft">Draft</Badge>, { scheme: "dark" });
    expect(css(screen.getByText("Draft"), "color")).toBe(colors.dark.blue);
  });
  it("size md is a taller bordered chip in the main text colour", () => {
    renderThemed(
      <Badge state="neutral" size="md">
        Hugo
      </Badge>,
    );
    const el = screen.getByText("Hugo");
    expect(css(el, "height")).toBe("28px");
    expect(css(el, "font-size")).toBe("13px");
    expect(css(el, "color")).toBe(colors.light.text);
    expect(css(el, "border-width")).toBe("1px");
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

it("StatusBadge retains the same status name in its full label and compact dot", async () => {
  renderThemed(
    <StatusBadge state="published" detail="Connected to Cloudflare">
      Linked
    </StatusBadge>,
  );
  expect(screen.getByText("Linked").closest(".pr-status-full")).not.toBeNull();
  const dot = screen.getByRole("img", { name: "Linked" });
  expect(dot.tabIndex).toBe(0);
  await userEvent.hover(screen.getByRole("img", { name: "Connected to Cloudflare" }));
  expect(await screen.findByText("Connected to Cloudflare")).toBeTruthy();
});
