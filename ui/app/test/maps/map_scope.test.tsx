import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapNode, MapView } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const sites = seed.sites ?? [];
const entryKey = "entry:site1:content/posts/hello.md";
const newKey = "entry:site1:content/posts/new.md";

const nodes: MapNode[] = [
  { key: entryKey, type: "entry", title: "Hello world", note: "", color: "", url: "" },
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
];
const newNode: MapNode = {
  key: newKey,
  type: "entry",
  title: "Brand new post",
  note: "",
  color: "",
  url: "",
};

/** A map whose scope names the given sites, with the given discovered layer. */
async function makeMap(bridge: Bridge, found: { nodes: MapNode[] }, siteIds: string[] = ["site1"]) {
  const map = await bridge.createMap({
    title: "Garden",
    purpose: "",
    scope: {
      sites: siteIds.map((siteId) => ({ siteId, collections: [] })),
      library: { notes: true, saved: true },
      tags: [],
      seeds: [],
    },
  });
  (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, {
    nodes: found.nodes,
    edges: [],
  });
  return map;
}

function renderMap(bridge: Bridge, mapId: string) {
  return renderScreen(
    <MapScreen bridge={bridge} sites={sites} mapId={mapId} onNavigate={vi.fn()} />,
  );
}

/** Edit scope lives in the display settings menu. */
async function openScope(user: ReturnType<typeof userEvent.setup>) {
  await user.click(screen.getByRole("button", { name: "Display settings" }));
  await user.click(await screen.findByRole("button", { name: "Edit scope" }));
}

/** The scope dialog as it is open now. */
const dialog = () => screen.getByRole("dialog", { name: "Edit scope" });

describe("map scope editing", () => {
  it("edit scope refreshes and shows new nodes", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes });
    const update = vi.spyOn(bridge, "updateMapScope");
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });
    expect(screen.queryByRole("button", { name: "Entry: Brand new post" })).toBeNull();

    // The revision the screen holds: nothing has changed since it loaded.
    const current = await bridge.getMap(map.id);
    await openScope(user);
    const d = within(dialog());
    await user.click(d.getByRole("checkbox", { name: "Saved items" }));
    await user.type(d.getByRole("textbox", { name: "Tags" }), "go");
    // A new post now lies in scope; the core finds it when the scope is saved.
    (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, {
      nodes: [...nodes, newNode],
      edges: [],
    });
    await user.click(d.getByRole("button", { name: "Save scope" }));

    expect(update).toHaveBeenCalledTimes(1);
    expect(update).toHaveBeenCalledWith(map.id, current.revision, {
      sites: [{ siteId: "site1", collections: [] }],
      library: { notes: true, saved: false },
      tags: ["go"],
      seeds: [],
    });
    expect(await screen.findByRole("button", { name: "Entry: Brand new post" })).toBeTruthy();
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it('scope dialog keeps a removed site as "no longer available" until removed', async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes }, ["site1", "gone-site"]);
    const update = vi.spyOn(bridge, "updateMapScope");
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });

    await openScope(user);
    expect(within(dialog()).getByText(/gone-site is no longer available/)).toBeTruthy();
    // Saving without touching it keeps the site in the scope.
    await user.click(within(dialog()).getByRole("button", { name: "Save scope" }));
    await waitFor(() => expect(update).toHaveBeenCalledTimes(1));
    expect(update.mock.calls[0]![2].sites.map((s) => s.siteId)).toEqual(["site1", "gone-site"]);

    // Opened again, the site is still flagged; removing it drops it from the scope.
    await openScope(user);
    expect(within(dialog()).getByText(/gone-site is no longer available/)).toBeTruthy();
    await user.click(within(dialog()).getByRole("button", { name: "gone-site" }));
    expect(within(dialog()).queryByText(/no longer available/)).toBeNull();
    await user.click(within(dialog()).getByRole("button", { name: "Save scope" }));
    await waitFor(() => expect(update).toHaveBeenCalledTimes(2));
    expect(update.mock.calls[1]![2].sites.map((s) => s.siteId)).toEqual(["site1"]);
  });

  it("truncation warning has an Edit scope action that opens the dialog", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes });
    const real = bridge.refreshMap.bind(bridge);
    vi.spyOn(bridge, "refreshMap").mockImplementation(async (id) => {
      const v: MapView = await real(id);
      return { ...v, graph: { ...v.graph, truncated: true } };
    });
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await screen.findByText(/narrow the scope/i);
    // Two buttons share the name: the header's comes first, the warning's second.
    const fromWarning = screen.getByRole("button", { name: "Edit scope" });
    await user.click(fromWarning!);
    expect(dialog()).toBeTruthy();
    expect(within(dialog()).getByRole("button", { name: "Save scope" })).toBeTruthy();
  });

  it("stale revision on scope save shows the reload notice and keeps the form", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes });
    const update = vi.spyOn(bridge, "updateMapScope");
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });
    await openScope(user);

    // Another writer changes the map while the dialog is open.
    const external = await bridge.saveMapLayout(map.id, map.revision, {
      version: 1,
      positions: {},
      view: { x: 0, y: 0, zoom: 1 },
    });
    const d = within(dialog());
    await user.type(d.getByRole("textbox", { name: "Tags" }), "kept");
    await user.click(d.getByRole("button", { name: "Save scope" }));

    await waitFor(() => expect(update).toHaveBeenCalledTimes(1));
    expect(await d.findByText(/changed elsewhere/)).toBeTruthy();
    // The form is still open with what was typed.
    expect((d.getByRole("textbox", { name: "Tags" }) as HTMLInputElement).value).toBe("kept");

    await user.click(d.getByRole("button", { name: "Reload" }));
    await waitFor(() => expect(d.queryByText(/changed elsewhere/)).toBeNull());
    await user.click(d.getByRole("button", { name: "Save scope" }));
    await waitFor(() => expect(update).toHaveBeenCalledTimes(2));
    expect(update.mock.calls[1]![1]).toBe(external.revision);
    expect(update.mock.calls[1]![2].tags).toEqual(["kept"]);
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });

  it("a seed can be removed from the scope", async () => {
    const bridge = createFakeBridge(seed);
    const map = await bridge.createMap({
      title: "Garden",
      purpose: "",
      scope: {
        sites: [{ siteId: "site1", collections: [] }],
        library: { notes: true, saved: true },
        tags: [],
        seeds: [entryKey],
      },
    });
    (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, {
      nodes,
      edges: [],
    });
    const update = vi.spyOn(bridge, "updateMapScope");
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await screen.findByRole("button", { name: "Note: Ideas" });
    await openScope(user);
    await user.click(within(dialog()).getByRole("button", { name: "Remove seed Hello world" }));
    await user.click(within(dialog()).getByRole("button", { name: "Save scope" }));
    await waitFor(() => expect(update).toHaveBeenCalledTimes(1));
    expect(update.mock.calls[0]![2].seeds).toEqual([]);
  });
});
