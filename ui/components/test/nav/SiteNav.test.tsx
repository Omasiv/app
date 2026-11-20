import { describe, expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SiteNavItem, tileColor, tileInitials } from "../../src";
import { renderThemed } from "../support/render";

describe("site tile", () => {
  it("makes initials and a stable colour from the name", () => {
    expect(tileInitials("Field Notes")).toBe("FN");
    expect(tileInitials("octocat/site")).toBe("OS");
    expect(tileInitials("recipes")).toBe("RE");
    expect(tileColor("Darkroom")).toBe(tileColor("Darkroom"));
  });
});

describe("SiteNavItem", () => {
  it("shows the name, drafts and a spoken conflict count, and presses", async () => {
    const press = vi.fn();
    renderThemed(<ul><SiteNavItem name="Darkroom" drafts={2} conflicts={1} selected onPress={press} /></ul>);
    const b = screen.getByRole("button", { name: /Darkroom/ });
    expect(b.getAttribute("aria-current")).toBe("page");
    expect(b.textContent).toContain("1 conflicts");
    await userEvent.setup().click(b);
    expect(press).toHaveBeenCalled();
  });
  it("is named by the site in the icon strip", () => {
    renderThemed(<ul><SiteNavItem name="Darkroom" compact onPress={() => {}} /></ul>);
    expect(screen.getByRole("button", { name: "Darkroom" })).toBeTruthy();
  });
});

import { SpacesRow } from "../../src";

describe("SpacesRow", () => {
  const sites = [{ id: "a", name: "Field Notes", drafts: 3 }, { id: "b", name: "Darkroom", conflicts: 1 }, { id: "c", name: "Recipes", cloning: true }];
  it("names each space with what needs attention and marks the current one", async () => {
    const onSite = vi.fn(), onHome = vi.fn(), onAdd = vi.fn();
    renderThemed(<SpacesRow sites={sites} currentId="a" onHome={onHome} onSite={onSite} onAdd={onAdd} />);
    expect(screen.getByRole("button", { name: "Field Notes, 3 drafts" }).getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("button", { name: "Darkroom, conflict" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Recipes, getting ready" })).toBeTruthy();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Darkroom, conflict" }));
    await user.click(screen.getByRole("button", { name: "Home" }));
    await user.click(screen.getByRole("button", { name: "Add site" }));
    expect(onSite).toHaveBeenCalledWith("b");
    expect(onHome).toHaveBeenCalled();
    expect(onAdd).toHaveBeenCalled();
  });
  it("marks Home, not a site, while Home is on screen", () => {
    renderThemed(<SpacesRow sites={sites} currentId="a" homeCurrent onHome={() => {}} onSite={() => {}} onAdd={() => {}} />);
    expect(screen.getByRole("button", { name: "Home" }).getAttribute("aria-current")).toBe("page");
    expect(screen.getByRole("button", { name: "Field Notes, 3 drafts" }).getAttribute("aria-current")).toBeNull();
  });
});
