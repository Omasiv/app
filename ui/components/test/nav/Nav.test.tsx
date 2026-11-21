import { afterEach, describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NavItem, NavSection, Sidebar, Toolbar } from "../../src";
import { renderThemed } from "../support/render";

afterEach(() => {
  delete document.documentElement.dataset.platform;
});

function nav(onPress = vi.fn()) {
  return renderThemed(
    <Sidebar label="Sites">
      <NavSection title="Sites">
        <NavItem label="Field Notes" count={12} selected onPress={onPress} />
        <NavItem label="Darkroom" onPress={onPress} />
      </NavSection>
    </Sidebar>,
  );
}

describe("Sidebar nav", () => {
  it("is a named navigation with a heading and items", () => {
    nav();
    expect(screen.getByRole("navigation", { name: "Sites" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Sites" })).toBeTruthy();
    expect(screen.getByText("12")).toBeTruthy();
  });
  it("marks only the selected item as current", () => {
    nav();
    expect(screen.getByRole("button", { name: /Field Notes/ }).getAttribute("aria-current")).toBe(
      "page",
    );
    expect(
      screen.getByRole("button", { name: /Darkroom/ }).getAttribute("aria-current"),
    ).toBeNull();
  });
  it("activates items from the keyboard", async () => {
    const onPress = vi.fn();
    nav(onPress);
    screen.getByRole("button", { name: /Darkroom/ }).focus();
    await userEvent.keyboard("{Enter}");
    await userEvent.keyboard(" ");
    expect(onPress).toHaveBeenCalledTimes(2);
  });
  it("leaves room for the macOS window buttons only on macOS", () => {
    const { unmount } = nav();
    expect(screen.getByRole("navigation").hasAttribute("data-window-controls")).toBe(false);
    unmount();
    document.documentElement.dataset.platform = "mac";
    nav();
    expect(screen.getByRole("navigation").hasAttribute("data-window-controls")).toBe(true);
  });
});

describe("Toolbar", () => {
  it("is a toolbar with title and slots", () => {
    renderThemed(<Toolbar title="Posts" leading={<span>L</span>} trailing={<span>T</span>} />);
    const bar = screen.getByRole("toolbar");
    expect(bar.textContent).toContain("Posts");
    expect(bar.textContent).toContain("L");
    expect(bar.textContent).toContain("T");
  });
  it("insets for the window buttons on macOS unless told not to", () => {
    document.documentElement.dataset.platform = "mac";
    const { unmount } = renderThemed(<Toolbar title="Posts" />);
    expect(screen.getByRole("toolbar").hasAttribute("data-window-controls")).toBe(true);
    unmount();
    renderThemed(<Toolbar title="Posts" inset={false} />);
    expect(screen.getByRole("toolbar").hasAttribute("data-window-controls")).toBe(false);
  });
});
