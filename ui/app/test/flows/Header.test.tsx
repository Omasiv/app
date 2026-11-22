import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const header = () => screen.getByRole("banner");

describe("Header", () => {
  it("shows a breadcrumb ending in the page title", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await screen.findByRole("banner");
    await screen.findByRole("button", { name: /Hello/ });
    const crumbs = within(header()).getByRole("navigation", { name: /breadcrumb/i });
    expect(crumbs.textContent).toMatch(/Posts/);
    expect(crumbs.textContent).not.toMatch(/octocat/); // a collection list is titled by itself
    expect(within(header()).getByRole("heading", { level: 1, name: "Posts" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /Hello/ }));
    expect(await within(header()).findByRole("heading", { level: 1, name: "Hello" })).toBeTruthy();
    expect(crumbs.textContent).toMatch(/Posts.*Hello/); // inside the editor the trail starts at the collection
    expect(crumbs.textContent).not.toMatch(/octocat/);
    await user.click(within(crumbs).getByRole("button", { name: "Posts" }));
    expect(await within(header()).findByRole("heading", { level: 1, name: "Posts" })).toBeTruthy();
  });

  it("holds the page's actions and state", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await screen.findByRole("banner");
    expect(await within(header()).findByRole("button", { name: /new entry/i })).toBeTruthy();
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    const save = await within(header()).findByRole("button", { name: /save draft/i });
    expect(within(header()).getByText("Published")).toBeTruthy();
    expect(save).toHaveProperty("disabled", true);
    await user.type(screen.getByLabelText(/^Title/), "!");
    expect(within(header()).getByText(/unsaved changes/i)).toBeTruthy();
    await user.click(save);
    expect(await within(header()).findByText(/saved to draft/i)).toBeTruthy();
    expect(within(header()).getByText("Draft")).toBeTruthy();
    // The page itself no longer has its own title row.
    expect(screen.getAllByRole("heading", { level: 1 })).toHaveLength(1);
  });

  it("goes back and forward from the keyboard", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await screen.findByRole("banner");
    expect(within(header()).queryByRole("button", { name: /^(back|forward)$/i })).toBeNull();
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await within(header()).findByRole("heading", { level: 1, name: "Hello" });
    await user.keyboard("{Control>}[[{/Control}");
    expect(await within(header()).findByRole("heading", { level: 1, name: "Posts" })).toBeTruthy();
    await user.keyboard("{Control>}]{/Control}");
    expect(await within(header()).findByRole("heading", { level: 1, name: "Hello" })).toBeTruthy();
  });

  it("back with unsaved changes asks first", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await screen.findByRole("banner");
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    (screen.getByLabelText(/^Title/) as HTMLElement).blur();
    fireEvent.keyDown(document.body, { key: "[", code: "BracketLeft", ctrlKey: true });
    expect(await screen.findByText(/you have unsaved changes/i)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /^discard$/i }));
    expect(await within(header()).findByRole("heading", { level: 1, name: "Posts" })).toBeTruthy();
  });

  it("toggles the sidebar; syncs from the round button", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await screen.findByRole("banner");
    const toggle = await screen.findByRole("button", { name: /hide sidebar/i });
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    await user.click(toggle);
    expect(screen.queryByRole("navigation", { name: "Site" })).toBeNull();
    expect(
      screen.getByRole("button", { name: /show sidebar/i }).getAttribute("aria-expanded"),
    ).toBe("false");
    await user.click(screen.getByRole("button", { name: /show sidebar/i }));
    expect(screen.getByRole("navigation", { name: "Site" })).toBeTruthy();
    expect(within(header()).queryByRole("button", { name: /full screen/i })).toBeNull();
    expect(within(header()).queryByRole("button", { name: /^sync$/i })).toBeNull();
    expect(within(header()).queryByRole("radiogroup", { name: "Theme" })).toBeNull();
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    expect(await screen.findByText(/synced/i)).toBeTruthy();
  });

  it("keyboard: Cmd-[ goes back, Cmd-\\ toggles the sidebar", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await screen.findByRole("banner");
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await within(header()).findByRole("heading", { level: 1, name: "Hello" });
    await user.keyboard("{Control>}[[{/Control}");
    expect(await within(header()).findByRole("heading", { level: 1, name: "Posts" })).toBeTruthy();
    await user.keyboard("{Control>}\\{/Control}");
    expect(screen.queryByRole("navigation", { name: "Site" })).toBeNull();
  });
});

describe("Header search", () => {
  it("opens the command palette from the search pill", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await user.click(
      await within(await screen.findByRole("banner")).findByRole("button", { name: "Search" }),
    );
    expect(await screen.findByRole("dialog")).toBeTruthy();
  });
});
