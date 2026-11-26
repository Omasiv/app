import { describe, expect, it, vi } from "vitest";
import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { tileColor, tileInitials } from "../../src";
import { renderThemed } from "../support/render";

describe("site tile", () => {
  it("makes initials and a stable colour from the name", () => {
    expect(tileInitials("Field Notes")).toBe("FN");
    expect(tileInitials("octocat/site")).toBe("OS");
    expect(tileInitials("recipes")).toBe("RE");
    expect(tileColor("Darkroom")).toBe(tileColor("Darkroom"));
  });
});

import { SpacesRow } from "../../src";

describe("SpacesRow overflow", () => {
  it("stays one line and scrolls sideways as sites are added, rather than wrapping", () => {
    const sites = Array.from({ length: 12 }, (_, i) => ({ id: `s${i}`, name: `Site ${i}` }));
    renderThemed(
      <SpacesRow
        sites={sites}
        onHome={() => {}}
        onLibrary={() => {}}
        onSite={() => {}}
        onAdd={() => {}}
      />,
    );
    const s = getComputedStyle(screen.getByRole("list", { name: "Sites" }));
    expect(s.flexWrap).toBe("nowrap");
    expect(s.overflowX).toBe("auto");
  });
  it("puts Home, Library and Reader on their own row, and keeps Add outside the scrolling sites", () => {
    renderThemed(
      <SpacesRow
        sites={[{ id: "a", name: "Alpha" }]}
        onHome={() => {}}
        onLibrary={() => {}}
        onReader={() => {}}
        onSite={() => {}}
        onAdd={() => {}}
      />,
    );
    const places = screen.getByRole("list", { name: "Places" });
    for (const n of ["Home", "Library", "Reader"])
      expect(places.contains(screen.getByRole("button", { name: n }))).toBe(true);
    const sites = screen.getByRole("list", { name: "Sites" });
    expect(sites.contains(screen.getByRole("button", { name: "Alpha" }))).toBe(true);
    const add = screen.getByRole("button", { name: "Add site" });
    expect(sites.contains(add)).toBe(false);
    expect(screen.getByRole("group", { name: "Spaces" }).contains(add)).toBe(true);
  });
});

describe("SpacesRow", () => {
  const sites = [
    { id: "a", name: "Field Notes", drafts: 3 },
    { id: "b", name: "Darkroom", conflicts: 1 },
    { id: "c", name: "Recipes", cloning: true },
  ];
  it("names each space with what needs attention and marks the current one", async () => {
    const onSite = vi.fn(),
      onHome = vi.fn(),
      onAdd = vi.fn();
    renderThemed(
      <SpacesRow
        sites={sites}
        currentId="a"
        onHome={onHome}
        onLibrary={() => {}}
        onSite={onSite}
        onAdd={onAdd}
      />,
    );
    expect(
      screen.getByRole("button", { name: "Field Notes, 3 drafts" }).getAttribute("aria-current"),
    ).toBe("page");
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
    renderThemed(
      <SpacesRow
        sites={sites}
        currentId="a"
        homeCurrent
        onHome={() => {}}
        onLibrary={() => {}}
        onSite={() => {}}
        onAdd={() => {}}
      />,
    );
    expect(screen.getByRole("button", { name: "Home" }).getAttribute("aria-current")).toBe("page");
    expect(
      screen.getByRole("button", { name: "Field Notes, 3 drafts" }).getAttribute("aria-current"),
    ).toBeNull();
  });
});

describe("SpacesRow rail", () => {
  it("opens the short-window Places menu on hover and supports keyboard selection", async () => {
    const media = Object.assign(new EventTarget(), { matches: false });
    const other = Object.assign(new EventTarget(), { matches: false });
    vi.stubGlobal("matchMedia", (query: string) =>
      query === "(max-height: 600px)" ? media : other,
    );
    try {
      const onLibrary = vi.fn();
      renderThemed(
        <SpacesRow
          rail
          sites={[]}
          homeCurrent
          onHome={() => {}}
          onLibrary={onLibrary}
          onReader={() => {}}
          onSite={() => {}}
          onAdd={() => {}}
        />,
      );
      expect(screen.getByRole("button", { name: "Home" })).toBeTruthy();
      act(() => {
        media.matches = true;
        media.dispatchEvent(new Event("change"));
      });
      expect(screen.queryByRole("button", { name: "Home" })).toBeNull();
      expect(screen.getByRole("button", { name: "Sites" })).toBeTruthy();

      const user = userEvent.setup();
      const trigger = screen.getByRole("button", { name: "Places" });
      trigger.focus();
      await user.hover(trigger);
      const home = await screen.findByRole("menuitemradio", { name: "Home", checked: true });
      expect(document.activeElement).toBe(trigger);
      await user.keyboard("{Enter}");
      await waitFor(() => expect(document.activeElement).toBe(home));
      await user.keyboard("{ArrowDown}{Enter}");
      expect(onLibrary).toHaveBeenCalledOnce();
      expect(screen.queryByRole("menu", { name: "Places" })).toBeNull();
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it("keeps one tile for the current site; the rest open from it, with Add", async () => {
    const onSite = vi.fn();
    const onAdd = vi.fn();
    const sites = Array.from({ length: 9 }, (_, i) => ({ id: `s${i}`, name: `Site ${i}` }));
    renderThemed(
      <SpacesRow
        rail
        sites={sites}
        currentId="s3"
        onHome={() => {}}
        onLibrary={() => {}}
        onSite={onSite}
        onAdd={onAdd}
      />,
    );
    // Only the switcher is in the rail: no tile per site, no loose Add.
    expect(screen.queryByRole("button", { name: "Site 5" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Add site" })).toBeNull();
    const sw = screen.getByRole("button", { name: "Switch site, Site 3" });
    expect(sw.getAttribute("aria-haspopup")).toBeTruthy();
    await userEvent.click(sw);
    await userEvent.click(await screen.findByRole("menuitem", { name: "Site 5" }));
    expect(onSite).toHaveBeenCalledWith("s5");
    await userEvent.click(screen.getByRole("button", { name: "Switch site, Site 3" }));
    await userEvent.click(await screen.findByRole("menuitem", { name: "Add site" }));
    expect(onAdd).toHaveBeenCalled();
  });
});

describe("SpacesRow placesOnly", () => {
  it("shows only the Home, Library and Reader track, with no sites row", () => {
    renderThemed(
      <SpacesRow
        placesOnly
        sites={[{ id: "a", name: "Alpha" }]}
        onHome={() => {}}
        onLibrary={() => {}}
        onReader={() => {}}
        onSite={() => {}}
        onAdd={() => {}}
      />,
    );
    expect(screen.getByRole("list", { name: "Places" })).toBeTruthy();
    expect(screen.queryByRole("list", { name: "Sites" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Add site" })).toBeNull();
  });
});
