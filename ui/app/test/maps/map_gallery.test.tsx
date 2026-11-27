import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapGraphEdge, MapGraphNode, MapNode } from "@pressroom/bridge";
import { MapsScreen } from "../../src/maps";
import { sortMaps } from "../../src/maps/MapsScreen";
import { thumbnail } from "../../src/maps/thumbnail";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };

const nodes: MapNode[] = [
  { key: "note:a", type: "note", title: "A", note: "", color: "", url: "" },
  { key: "note:b", type: "note", title: "B", note: "", color: "", url: "" },
  { key: "tag:t", type: "tag", title: "t", note: "", color: "", url: "" },
];
const edges: MapEdge[] = [{ from: "note:a", to: "note:b", kind: "link", reason: "", label: "" }];

async function make(bridge: Bridge, title: string, withNodes = false) {
  const map = await bridge.createMap({
    title,
    purpose: "",
    scope: {
      sites: [{ siteId: "site1", collections: [] }],
      library: { notes: true, saved: false },
      tags: ["x", "y", "z"],
      seeds: [],
    },
  });
  if (withNodes)
    (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, { nodes, edges });
  return map;
}

const show = (bridge: Bridge, onOpen = vi.fn()) =>
  renderScreen(
    <MapsScreen
      bridge={bridge}
      sites={[]}
      creating={false}
      onCreating={() => {}}
      onOpen={onOpen}
    />,
  );

beforeEach(() => localStorage.clear());

describe("maps gallery", () => {
  it("renders a card per map with scope, size, a preview and opens on click", async () => {
    const bridge = createFakeBridge(seed);
    const map = await make(bridge, "Garden", true);
    await bridge.refreshMap(map.id);
    const onOpen = vi.fn();
    const user = userEvent.setup();
    const { container } = show(bridge, onOpen);
    const grid = await screen.findByRole("list", { name: "Maps" });
    expect(within(grid).getByText("Garden")).toBeTruthy();
    expect(await within(grid).findByText("1 site, Notes, 3 tags")).toBeTruthy();
    expect(await within(grid).findByText(/3 nodes, 1 link$/)).toBeTruthy();
    await waitFor(() => expect(container.querySelectorAll("[data-thumb-dot]").length).toBe(3));
    await user.click(screen.getByRole("button", { name: "Open Garden" }));
    expect(onOpen).toHaveBeenCalledWith(map.id);
  });

  it("searches by title and sorts", async () => {
    const bridge = createFakeBridge(seed);
    await make(bridge, "Beta");
    await make(bridge, "Alpha");
    const user = userEvent.setup();
    show(bridge);
    await screen.findByRole("button", { name: "Open Alpha" });
    await user.selectOptions(screen.getByRole("combobox", { name: "Sort maps" }), "name");
    const names = () =>
      screen.getAllByRole("button", { name: /^Open / }).map((b) => b.getAttribute("aria-label"));
    expect(names()).toEqual(["Open Alpha", "Open Beta"]);
    await user.type(screen.getByRole("searchbox", { name: "Search maps" }), "bet");
    expect(names()).toEqual(["Open Beta"]);
    await user.clear(screen.getByRole("searchbox", { name: "Search maps" }));
    await user.type(screen.getByRole("searchbox", { name: "Search maps" }), "zzz");
    expect(await screen.findByText("No map matches that search.")).toBeTruthy();
  });

  it("card menu refreshes and deletes after a confirm", async () => {
    const bridge = createFakeBridge(seed);
    const map = await make(bridge, "Garden");
    const refresh = vi.spyOn(bridge, "refreshMap");
    const del = vi.spyOn(bridge, "deleteMap");
    const user = userEvent.setup();
    show(bridge);
    await screen.findByRole("button", { name: "Open Garden" });
    await user.click(screen.getByRole("button", { name: "Actions for Garden" }));
    await user.click(await screen.findByRole("menuitem", { name: "Refresh" }));
    await waitFor(() => expect(refresh).toHaveBeenCalledWith(map.id));
    await user.click(screen.getByRole("button", { name: "Actions for Garden" }));
    await user.click(await screen.findByRole("menuitem", { name: "Delete" }));
    expect(del).not.toHaveBeenCalled();
    await user.click(await screen.findByRole("button", { name: "Delete map" }));
    await waitFor(() => expect(del).toHaveBeenCalledWith(map.id, expect.any(String)));
    await waitFor(() => expect(screen.queryByRole("button", { name: "Open Garden" })).toBeNull());
  });

  it("card menu opens the scope dialog", async () => {
    const bridge = createFakeBridge(seed);
    await make(bridge, "Garden");
    const user = userEvent.setup();
    show(bridge);
    await screen.findByRole("button", { name: "Open Garden" });
    await user.click(screen.getByRole("button", { name: "Actions for Garden" }));
    await user.click(await screen.findByRole("menuitem", { name: "Edit scope" }));
    expect(await screen.findByRole("dialog", { name: "Edit scope" })).toBeTruthy();
  });

  it("has one New map button: in the empty state when there are no maps", async () => {
    show(createFakeBridge(seed));
    expect(await screen.findByText("No maps yet")).toBeTruthy();
    expect(screen.getAllByRole("button", { name: "New map" })).toHaveLength(1);
  });

  it("with maps the single New map button is in the tools row", async () => {
    const bridge = createFakeBridge(seed);
    await make(bridge, "Garden");
    show(bridge);
    await screen.findByRole("button", { name: "Open Garden" });
    expect(screen.getAllByRole("button", { name: "New map" })).toHaveLength(1);
  });
});

describe("sortMaps and thumbnail", () => {
  it("sorts by updated, name and size", () => {
    const m = (title: string, nodes: number, updated: string) => ({
      id: title,
      title,
      nodes,
      updated,
    });
    const maps = [m("b", 5, "2024-01-01"), m("a", 9, "2023-01-01"), m("c", 1, "2025-01-01")];
    expect(sortMaps(maps, "updated").map((x) => x.id)).toEqual(["c", "b", "a"]);
    expect(sortMaps(maps, "name").map((x) => x.id)).toEqual(["a", "b", "c"]);
    expect(sortMaps(maps, "size").map((x) => x.id)).toEqual(["a", "b", "c"]);
  });

  const gn = (key: string, x: number | null = null, y: number | null = null) =>
    ({ key, type: "note", title: key, note: "", color: "", url: "", x, y }) as MapGraphNode;
  const ge = (from: string, to: string) => ({ from, to, kind: "link" }) as MapGraphEdge;

  it("is deterministic and fits its box", () => {
    const ns = [gn("a"), gn("b"), gn("c"), gn("d")];
    const es = [ge("a", "b"), ge("b", "c")];
    const one = thumbnail(ns, es);
    expect(thumbnail(ns, es)).toEqual(one);
    expect(one.dots).toHaveLength(4);
    expect(one.lines).toHaveLength(2);
    for (const d of one.dots) {
      expect(d.x).toBeGreaterThanOrEqual(0);
      expect(d.x).toBeLessThanOrEqual(260);
      expect(d.y).toBeLessThanOrEqual(120);
    }
  });

  it("uses saved positions when the map has them", () => {
    const t = thumbnail([gn("a", 0, 0), gn("b", 100, 0)], [ge("a", "b")]);
    const [a, b] = t.dots;
    expect(b!.x).toBeGreaterThan(a!.x);
    expect(b!.y).toBeCloseTo(a!.y);
  });

  it("draws nothing for an empty map", () => {
    expect(thumbnail([], [])).toEqual({ dots: [], lines: [] });
  });
});
