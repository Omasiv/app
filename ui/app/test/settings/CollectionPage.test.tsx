import { describe, expect, it } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { SiteSummary } from "@omasiv/bridge";
import { Collections } from "../../src/settings/Collections";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

async function open() {
  const b = createFakeBridge(sampleSeed());
  const site: SiteSummary = (await b.listSites())[0];
  const user = userEvent.setup();
  renderScreen(<Collections bridge={b} site={site} onChanged={() => {}} />);
  await user.click(await screen.findByRole("button", { name: /^edit posts/i }));
  return { user };
}

describe("collection page", () => {
  it("replaces the list with a page of three sections", async () => {
    await open();
    expect(await screen.findByRole("heading", { name: /^edit posts$/i })).toBeTruthy();
    for (const name of ["Details", "List page", "Fields"]) {
      expect(screen.getByRole("region", { name })).toBeTruthy();
    }
    expect(screen.queryByRole("button", { name: /^edit posts/i })).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("has a Collections back control that returns to the list", async () => {
    const { user } = await open();
    await user.click(
      within(screen.getByRole("banner")).getByRole("button", { name: "Collections" }),
    );
    expect(await screen.findByRole("button", { name: /^edit posts/i })).toBeTruthy();
  });
});
