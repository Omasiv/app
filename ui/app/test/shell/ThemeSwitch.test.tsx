import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { PreferenceStore } from "@pressroom/theme";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("theme switch", () => {
  it("lets the user pick light, dark or system and keeps it on this device", async () => {
    const data: Record<string, string> = {};
    const store: PreferenceStore = {
      get: (k) => data[k] ?? null,
      set: (k, v) => void (data[k] = v),
    };
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} preferences={store} />);
    // Theme lives in Settings > Accounts now.
    await user.click(await screen.findByRole("button", { name: "octocat" }));
    await user.click(await screen.findByRole("button", { name: "Preferences" }));
    const group = await screen.findByRole("radiogroup", { name: "Theme" });
    const radios = within(group).getAllByRole("radio");
    expect(radios.map((r) => r.textContent)).toEqual(["System", "Light", "Dark"]);
    expect(within(group).getByRole("radio", { name: "System" }).getAttribute("aria-checked")).toBe(
      "true",
    );
    await user.click(within(group).getByRole("radio", { name: "Dark" }));
    expect(data.theme).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
