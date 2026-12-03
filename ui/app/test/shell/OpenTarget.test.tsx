import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import type { NotificationsBridge } from "@omasiv/bridge";
import { App } from "../../src/App";
import { renderApp } from "../support/renderApp";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

/** A bridge whose notification click has already brought the window to `target`. */
function openedWith(target: string, seed = sampleSeed()) {
  const bridge = createFakeBridge(seed);
  const notifications = {
    status: vi.fn(async () => ({ update: true, crosspost: true, sync: true, allowed: true })),
    setPref: vi.fn(async () => {}),
    allow: vi.fn(async () => true),
    takeOpened: vi.fn(async () => target),
    onOpened: vi.fn(() => () => {}),
    test: vi.fn(),
  } as unknown as NotificationsBridge;
  bridge.notifications = notifications;
  return bridge;
}

describe("opening an address from outside the window", () => {
  it("opens the site page it names", async () => {
    await renderApp(<App bridge={openedWith("/sites/site1/overview")} />);
    expect(await screen.findByRole("navigation", { name: "Site" })).toBeTruthy();
  });

  it("says so, and opens Home, when the site is not on this device", async () => {
    // With no sites, Home is the only place the app can be, so the page is checked directly.
    render(<App bridge={openedWith("/sites/nope/overview", { ...sampleSeed(), sites: [] })} />);
    expect(await screen.findByText("That site isn't on this device")).toBeTruthy();
    expect(await screen.findByRole("region", { name: "Sites" })).toBeTruthy();
  });
});
