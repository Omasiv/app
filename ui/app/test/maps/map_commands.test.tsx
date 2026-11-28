import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactElement } from "react";
import type { Bridge, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { PaletteSources } from "../../src/shell/PaletteSources";
import { ScratchpadCaptureProvider } from "../../src/notes/scratchpadCapture";
import { CaptureSessionProvider } from "../../src/notes/captureSession";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const entryKey = "entry:site1:content/posts/hello.md";
const nodes: MapNode[] = [
  { key: entryKey, type: "entry", title: "Hello world", note: "", color: "", url: "" },
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
];

async function makeMap(bridge: Bridge) {
  const map = await bridge.createMap({
    title: "Garden",
    purpose: "",
    scope: {
      sites: [{ siteId: "site1", collections: [] }],
      library: { notes: true, saved: true },
      tags: [],
      seeds: [],
    },
  });
  (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, {
    nodes,
    edges: [],
  });
  return map;
}

/** The map screen beside the global palette sources, as App mounts them. */
function renderWithPalette(bridge: Bridge, mapId: string, go = vi.fn()) {
  const ui: ReactElement = (
    <>
      <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={mapId} onNavigate={vi.fn()} />
      <ScratchpadCaptureProvider bridge={bridge}>
        <CaptureSessionProvider>
          <PaletteSources
            bridge={bridge}
            sites={[]}
            siteId=""
            collections={[]}
            syncedAt={0}
            go={go as never}
            selectSite={() => {}}
          />
        </CaptureSessionProvider>
      </ScratchpadCaptureProvider>
    </>
  );
  renderScreen(ui);
  return go;
}

/** Opens the palette with ctrl+k and returns its search box. */
function openPalette() {
  fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
  return screen.getByRole("combobox", { name: /search or run/i });
}

describe("map screen commands", () => {
  it("map screen registers its commands and they appear in the palette with their aliases", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge);
    renderWithPalette(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });
    // Connect nodes starts from a selected node, so one is selected first.
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));

    const input = openPalette();
    const cases: [string, RegExp][] = [
      ["new node", /^Add node/],
      ["add idea", /^Add node/],
      ["scope", /^Edit scope/],
      ["reload map", /^Refresh map/],
      ["link nodes", /^Connect nodes/],
      ["export svg", /^Export map as SVG/],
      ["mermaid diagram", /^Export map as Mermaid/],
    ];
    for (const [query, name] of cases) {
      await user.clear(input);
      await user.type(input, query);
      expect(await screen.findByRole("option", { name })).toBeTruthy();
    }
  });

  it("running Refresh map calls refreshMap", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge);
    const refresh = vi.spyOn(bridge, "refreshMap");
    renderWithPalette(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });
    const before = refresh.mock.calls.length;

    const user = userEvent.setup();
    const input = openPalette();
    await user.type(input, "refresh map");
    await user.click(await screen.findByRole("option", { name: /^Refresh map/ }));
    await waitFor(() => expect(refresh.mock.calls.length).toBe(before + 1));
    expect(refresh).toHaveBeenLastCalledWith(map.id);
  });

  it("running Export map as SVG or Mermaid opens the save dialog with the right file", async () => {
    const bridge = createFakeBridge({ ...seed, savePath: "/home/me/garden.svg" });
    const map = await makeMap(bridge);
    const save = vi.spyOn(bridge, "saveExportFile");
    renderWithPalette(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });

    const user = userEvent.setup();
    const input = openPalette();
    await user.type(input, "export map as svg");
    await user.click(await screen.findByRole("option", { name: /^Export map as SVG/ }));
    await waitFor(() => expect(save).toHaveBeenCalledTimes(1));
    expect(save.mock.calls[0]![0]).toMatchObject({
      suggestedName: "garden.svg",
      mime: "image/svg+xml",
    });
    const again = openPalette();
    await user.clear(again);
    await user.type(again, "mermaid diagram");
    await user.click(await screen.findByRole("option", { name: /^Export map as Mermaid/ }));
    await waitFor(() => expect(save).toHaveBeenCalledTimes(2));
    expect(save.mock.calls[1]![0]).toMatchObject({ suggestedName: "garden.mmd" });
  });

  it('"new map" still opens creation from the map screen', async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge);
    const go = renderWithPalette(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });

    const user = userEvent.setup();
    const input = openPalette();
    await user.type(input, "new map");
    await user.click(await screen.findByRole("option", { name: /^New map/ }));
    await waitFor(() => expect(go).toHaveBeenCalledWith({ kind: "library-maps", create: true }));
  });

  it("Edit scope from the palette opens the scope dialog", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge);
    renderWithPalette(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });

    const user = userEvent.setup();
    const input = openPalette();
    await user.type(input, "scope");
    await user.click(await screen.findByRole("option", { name: /^Edit scope/ }));
    const d = await screen.findByRole("dialog", { name: "Edit scope" });
    expect(within(d).getByRole("button", { name: "Save scope" })).toBeTruthy();
  });
});
