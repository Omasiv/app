import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };

/** Opens the app and starts "New map" from the palette, which goes to /library/maps?new=1. */
async function openNewMapDialog(user: ReturnType<typeof userEvent.setup>) {
  fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
  await user.type(screen.getByRole("combobox", { name: /search or run/i }), "new map");
  await user.click(await screen.findByRole("option", { name: /^New map/ }));
  return within(await screen.findByRole("dialog"));
}

describe("maps creation flow", () => {
  it("creates a map from the palette and lands on the map", async () => {
    const bridge = createFakeBridge(seed);
    const [site] = await bridge.listSites();
    const user = userEvent.setup();
    render(<App bridge={bridge} />);
    await screen.findByRole("navigation", { name: "Site" });
    const dialog = await openNewMapDialog(user);
    await user.type(dialog.getByRole("textbox", { name: "Title" }), "Garden");
    await user.click(dialog.getByRole("checkbox", { name: site!.name }));
    await user.click(dialog.getByRole("button", { name: "Create map" }));
    expect(await screen.findByRole("heading", { name: "Garden" })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    const maps = await bridge.listMaps();
    expect(maps.maps.map((m) => m.title)).toEqual(["Garden"]);
  });

  it("closes the new-map dialog without creating anything", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    render(<App bridge={bridge} />);
    await screen.findByRole("navigation", { name: "Site" });
    const dialog = await openNewMapDialog(user);
    await user.click(dialog.getByRole("button", { name: "Cancel" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect((await bridge.listMaps()).maps).toEqual([]);
  });
});
