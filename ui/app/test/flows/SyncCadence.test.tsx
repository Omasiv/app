import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { PreferenceStore } from "@pressroom/theme";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const makeStore = (data: Record<string, string>): PreferenceStore => ({
  get: (k) => data[k] ?? null,
  set: (k, v) => void (data[k] = v),
});

async function openSyncSettings(user: ReturnType<typeof userEvent.setup>) {
  // Account and app settings open from the account at the foot of the sidebar.
  await user.click(await screen.findByRole("button", { name: "octocat" }));
  await user.click(await screen.findByRole("button", { name: "Preferences" }));
}

describe("sync settings in the app", () => {
  it("starts on balanced, remembers the choice on this device, and shows it next time", async () => {
    const data: Record<string, string> = {};
    const user = userEvent.setup();
    const first = await renderApp(
      <App bridge={createFakeBridge(sampleSeed())} preferences={makeStore(data)} />,
    );
    await openSyncSettings(user);
    expect((screen.getByRole("radio", { name: /Balanced/ }) as HTMLInputElement).checked).toBe(
      true,
    );
    await user.click(screen.getByRole("radio", { name: /Relaxed/ }));
    expect(data["sync-cadence"]).toBe("relaxed");
    expect((screen.getByRole("radio", { name: /Relaxed/ }) as HTMLInputElement).checked).toBe(true);
    first.unmount();

    await renderApp(<App bridge={createFakeBridge(sampleSeed())} preferences={makeStore(data)} />);
    await openSyncSettings(user);
    expect((screen.getByRole("radio", { name: /Relaxed/ }) as HTMLInputElement).checked).toBe(true);
  });

  it("changes how this site keeps its saves", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} preferences={makeStore({})} />);
    await user.click(await screen.findByRole("button", { name: "Settings" })); // the site's own settings: General
    await user.click(await screen.findByRole("radio", { name: /One commit per sync/ }));
    await screen.findByRole("radio", { name: /One commit per sync/ });
    expect(b.calls.find((c) => c.method === "setSaveHistory")?.args).toEqual(["site1", "squash"]);
    expect(
      (screen.getByRole("radio", { name: /One commit per sync/ }) as HTMLInputElement).checked,
    ).toBe(true);
  });
});
