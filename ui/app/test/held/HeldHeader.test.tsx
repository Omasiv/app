import { afterEach, describe, expect, it } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HeldChange } from "@omasiv/bridge";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderApp } from "../support/renderApp";

const change = (over: Partial<HeldChange> = {}): HeldChange => ({
  rev: "r1",
  message: "Update omasiv.yml",
  paths: ["omasiv.yml"],
  labels: ["Collections"],
  at: "2026-11-22T10:00:00Z",
  quiet: false,
  ...over,
});

const original = window.innerWidth;
const setWidth = (w: number) => {
  Object.defineProperty(window, "innerWidth", { value: w, configurable: true, writable: true });
};
afterEach(() => setWidth(original));

async function app(width: number, held: HeldChange[]) {
  setWidth(width);
  const b = createFakeBridge(sampleSeed());
  b.setHeld("site1", held);
  const user = userEvent.setup();
  await renderApp(<App bridge={b} />);
  const banner = (await screen.findAllByRole("banner"))[0]!;
  return { b, user, banner };
}

describe("Push changes below the sidebar breakpoint", () => {
  it("stays in the sidebar, as its icon, when the sidebar is hidden (under 980px)", async () => {
    const { banner } = await app(900, [change()]);
    await screen.findByRole("button", { name: "Push changes (1)" });
    expect(within(banner).queryByRole("button", { name: /push changes/i })).toBeNull();
    expect(screen.getAllByRole("button", { name: "Push changes (1)" })).toHaveLength(1);
  });

  it("is only in the sidebar when the sidebar is shown", async () => {
    const { banner } = await app(1280, [change()]);
    await screen.findByRole("button", { name: "Push changes (1)" });
    expect(within(banner).queryByRole("button", { name: /push changes/i })).toBeNull();
    expect(screen.getAllByRole("button", { name: "Push changes (1)" })).toHaveLength(1);
  });
});

describe("a refused push keeps the device's collection edit", () => {
  it("survives the refusal and a sync", async () => {
    setWidth(1280);
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: "Settings" }));
    await user.click(await screen.findByText("Collections"));
    await user.click(await screen.findByRole("button", { name: /^edit posts/i }));
    const label = within(await screen.findByRole("region", { name: "Details" })).getByRole(
      "textbox",
      {
        name: "Label",
      },
    );
    await user.clear(label);
    await user.type(label, "Writing");
    await user.click(screen.getByRole("button", { name: "Done" }));
    expect((await screen.findAllByText("Collections saved on this device")).length).toBeGreaterThan(
      0,
    );
    // The host moved omasiv.yml meanwhile: the edit is held and the push is refused.
    b.setHeld("site1", [change({ blocked: ["omasiv.yml"] })]);
    await user.click(await screen.findByRole("button", { name: "Push changes (1)" }));
    const dialog = await screen.findByRole("dialog", { name: "Changes to push" });
    await user.click(within(dialog).getByRole("button", { name: "Push" }));
    expect(await within(dialog).findByText("Push failed")).toBeTruthy();
    // The refusal reason is on screen as well as the title.
    expect(within(dialog).getByText(/changed remotely/)).toBeTruthy();
    const before = b.calls.filter((c) => c.method === "sync").length;
    // There is no Pull button in the push dialog; Sync now (the app's pull) runs from its shortcut.
    await user.keyboard("{Control>}{Shift>}s{/Shift}{/Control}");
    await waitFor(() =>
      expect(b.calls.filter((c) => c.method === "sync").length).toBeGreaterThan(before),
    );
    await user.keyboard("{Escape}");
    expect(within(await screen.findByRole("main")).getAllByText("Writing").length).toBeGreaterThan(
      0,
    );
  });
});
