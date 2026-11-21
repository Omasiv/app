import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { screen } from "@testing-library/react";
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
    const select = (await screen.findByRole("combobox", { name: "Theme" })) as HTMLSelectElement;
    expect(select.value).toBe("system");
    expect([...select.options].map((o) => o.textContent)).toEqual(["System", "Light", "Dark"]);
    await user.selectOptions(select, "dark");
    expect(data.theme).toBe("dark");
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
