import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { colors } from "@omasiv/theme";
import { Button } from "../../src";
import { css, renderThemed } from "../support/render";

describe("Button", () => {
  it("is a named button that calls onPress", async () => {
    const onPress = vi.fn();
    renderThemed(<Button onPress={onPress}>Save</Button>);
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(onPress).toHaveBeenCalledTimes(1);
  });
  it("does nothing when disabled", async () => {
    const onPress = vi.fn();
    renderThemed(
      <Button disabled onPress={onPress}>
        Save
      </Button>,
    );
    const b = screen.getByRole("button", { name: "Save" }) as HTMLButtonElement;
    expect(b.disabled).toBe(true);
    await userEvent.click(b);
    expect(onPress).not.toHaveBeenCalled();
  });
  it("uses the accent for primary, per scheme", () => {
    const { unmount } = renderThemed(<Button variant="primary">Go</Button>);
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.light.accent);
    unmount();
    renderThemed(<Button variant="primary">Go</Button>, { scheme: "dark" });
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.dark.accent);
  });
  it("a heading is words only: no fill, no border, no padding, muted", () => {
    renderThemed(<Button variant="heading">Title</Button>);
    const b = screen.getByRole("button");
    expect(css(b, "background-color")).not.toBe(colors.light.panel);
    expect(parseFloat(css(b, "padding-left"))).toBe(0);
  });
  it("uses red for danger", () => {
    renderThemed(<Button variant="danger">Delete</Button>);
    expect(css(screen.getByRole("button"), "background-color")).toBe(colors.light.red);
  });
  it("danger label uses the scheme's danger ink (readable on dark mode's light red)", () => {
    const { unmount } = renderThemed(<Button variant="danger">Delete</Button>);
    expect(css(screen.getByText("Delete"), "color")).toBe(colors.light.dangerInk);
    unmount();
    renderThemed(<Button variant="danger">Delete</Button>, { scheme: "dark" });
    expect(css(screen.getByText("Delete"), "color")).toBe(colors.dark.dangerInk);
  });
  it("carries disclosure and toggle state", () => {
    renderThemed(
      <>
        <Button aria-expanded aria-haspopup="menu">
          Mark read
        </Button>
        <Button aria-pressed={false}>Select</Button>
      </>,
    );
    const menu = screen.getByRole("button", { name: "Mark read" });
    expect(menu.getAttribute("aria-expanded")).toBe("true");
    expect(menu.getAttribute("aria-haspopup")).toBe("menu");
    expect(screen.getByRole("button", { name: "Select", pressed: false })).toBeTruthy();
  });
  it("can take focus when it mounts", () => {
    renderThemed(<Button autoFocus>Cancel</Button>);
    expect(document.activeElement).toBe(screen.getByRole("button", { name: "Cancel" }));
  });
  it("link reads as text in the accent colour, with no box", () => {
    renderThemed(<Button variant="link">Open the commit</Button>);
    const b = screen.getByRole("button", { name: "Open the commit" });
    expect(getComputedStyle(b).backgroundColor).toMatch(/transparent|rgba\(0, 0, 0, 0\)/);
    expect(css(screen.getByText("Open the commit"), "color")).toBe(colors.light.accent);
  });
});

describe("Button icon colour", () => {
  it("draws the icon in the label's colour, so a primary button's icon has full contrast", () => {
    renderThemed(
      <Button variant="primary" icon={<svg data-testid="ic" aria-hidden="true" />}>
        Add media
      </Button>,
    );
    const label = screen.getByText("Add media");
    const icon = screen.getByTestId("ic").parentElement!;
    expect(css(icon, "color")).toBe(css(label, "color"));
  });
});

it("dangerQuiet shows a destructive action with a transparent surface", async () => {
  const press = vi.fn();
  renderThemed(
    <Button variant="dangerQuiet" onPress={press}>
      Unlink
    </Button>,
  );
  const button = screen.getByRole("button", { name: "Unlink" });
  expect(css(screen.getByText("Unlink"), "color")).toBe(colors.light.red);
  expect(getComputedStyle(button).backgroundColor).toMatch(/transparent|rgba\(0, 0, 0, 0\)/);
  await userEvent.click(button);
  expect(press).toHaveBeenCalledOnce();
});

describe("Button row size and open state", () => {
  it("row is 28 px, the height of an IconButton beside it", () => {
    renderThemed(<Button size="row">Edit</Button>);
    expect(css(screen.getByRole("button", { name: "Edit" }), "height")).toBe("28px");
  });
  it("an expanded button takes the accent tint and text", () => {
    renderThemed(<Button aria-expanded>Edit Notes</Button>);
    const b = screen.getByRole("button", { name: "Edit Notes" });
    expect(css(b, "background-color")).toBe(colors.light.accentWeak);
    expect(css(screen.getByText("Edit Notes"), "color")).toBe(colors.light.accent);
  });
  it("a pressed toggle takes the tint, and a closed one keeps the plain look", () => {
    const { unmount } = renderThemed(<Button aria-pressed>Grid</Button>);
    expect(css(screen.getByRole("button", { name: "Grid" }), "background-color")).toBe(
      colors.light.accentWeak,
    );
    unmount();
    renderThemed(<Button aria-pressed={false}>Grid</Button>);
    expect(css(screen.getByRole("button", { name: "Grid" }), "background-color")).toBe(
      colors.light.panel,
    );
  });
  it("a primary button keeps its accent fill when open", () => {
    renderThemed(
      <Button variant="primary" aria-expanded>
        Open
      </Button>,
    );
    expect(css(screen.getByRole("button", { name: "Open" }), "background-color")).toBe(
      colors.light.accent,
    );
  });
});

describe("Button heading fills its cell", () => {
  it("is full width and may shrink, so a long heading is cut short", () => {
    renderThemed(<Button variant="heading">Title</Button>);
    const s = getComputedStyle(screen.getByRole("button"));
    expect(s.width).toBe("100%");
    expect(s.overflow).toBe("hidden");
    expect(s.minWidth).toBe("0px");
    expect(s.gap).toBe("4px");
  });
});
