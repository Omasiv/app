import { describe, expect, it } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { renderApp } from "../support/renderApp";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const ONBOARDED = "omasiv.onboarded";

describe("first run", () => {
  it("opens onboarding on a device that has never had a site or an account", async () => {
    render(<App bridge={createFakeBridge({ sites: [], accounts: [] })} />);
    expect(await screen.findByRole("heading", { name: "omasiv" })).toBeTruthy();
  });

  it("opens Home, not onboarding, when an account exists but no site does", async () => {
    const seed = sampleSeed();
    render(<App bridge={createFakeBridge({ ...seed, sites: [] })} />);
    expect(await screen.findByRole("region", { name: "Sites" })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "omasiv" })).toBeNull();
  });

  it("opens Home, not onboarding, on a device that has had a site before", async () => {
    localStorage.setItem(ONBOARDED, "yes");
    render(<App bridge={createFakeBridge({ sites: [], accounts: [] })} />);
    expect(await screen.findByRole("region", { name: "Sites" })).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "omasiv" })).toBeNull();
  });

  it("removing the last site lands on Home and keeps Accounts reachable", async () => {
    localStorage.setItem(ONBOARDED, "yes");
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    const nav = await screen.findByRole("navigation", { name: "Site" });
    await user.click(within(nav).getByRole("button", { name: "Settings" }));
    await user.click(await screen.findByRole("button", { name: /remove this site/i }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Remove site" }),
    );
    expect(await screen.findByRole("region", { name: "Sites" })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole("heading", { name: "omasiv" })).toBeNull());
    // The sidebar's account row, named after the signed-in account, opens Settings > Accounts.
    expect((await screen.findAllByRole("button", { name: /octocat/i })).length).toBeGreaterThan(0);
  });
});
