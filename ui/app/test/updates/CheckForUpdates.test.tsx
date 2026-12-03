import { describe, expect, it } from "vitest";
import { act, screen, waitFor } from "@testing-library/react";
import { App } from "../../src/App";
import { renderApp } from "../support/renderApp";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { fakeUpdates } from "./fakeUpdates";

describe("Check for Updates from the menu", () => {
  it("says it is checking, then what the check found", async () => {
    const fake = fakeUpdates({ currentVersion: "0.0.2", phase: "up-to-date" });
    const bridge = createFakeBridge(sampleSeed());
    bridge.updates = fake.updates;
    // The menu's item sends its command id to the page (desktop/menu.go).
    let menuCommand: ((id: string) => void) | undefined;
    bridge.onMenuCommand = (cb) => {
      menuCommand = cb;
      return () => {};
    };
    await renderApp(<App bridge={bridge} />);
    await waitFor(() => expect(menuCommand).toBeDefined());

    act(() => menuCommand!("check-updates"));
    expect(await screen.findByText("Checking for updates…")).toBeTruthy();
    expect(fake.updates.checkNow).toHaveBeenCalledTimes(1);

    act(() => fake.set({ phase: "checking" }));
    act(() => fake.set({ phase: "up-to-date" }));
    expect(await screen.findByText("omasiv 0.0.2 is up to date")).toBeTruthy();
  });
});
