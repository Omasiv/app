import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import { AccountSettings } from "../../src/settings/AccountSettings";
import { SETTINGS_TABS, isAccountTab } from "../../src/settings/settingsTabs";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen as render } from "../support/render";
import { fakeUpdates } from "../updates/fakeUpdates";

describe("the About & updates tab", () => {
  it("sits in the App group with the other device settings, and is an account tab", () => {
    const tab = SETTINGS_TABS.find((t) => t.id === "about");
    expect(tab?.group).toBe("app");
    expect(tab?.label).toBe("About & updates");
    expect(isAccountTab("about")).toBe(true);
  });

  it("shows both parts, About and Updates, with the update controls", async () => {
    const bridge = createFakeBridge(sampleSeed());
    bridge.updates = fakeUpdates({ currentVersion: "0.0.2", phase: "up-to-date" }).updates;
    render(
      <AccountSettings
        bridge={bridge}
        tab="about"
        onTab={() => {}}
        accounts={[]}
        onAccountsChanged={() => {}}
        onAddGit={() => {}}
        sites={[]}
        syncCadence="balanced"
        onSyncCadence={() => {}}
        onSitesChanged={() => {}}
      />,
    );
    expect(await screen.findByRole("heading", { name: "About omasiv" })).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Updates" })).toBeTruthy();
    expect(await screen.findByRole("button", { name: "Check for updates" })).toBeTruthy();
  });
});
