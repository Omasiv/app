import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapGraphEdge, MapGraphNode, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { applyFilter, NO_FILTER, toggleKind } from "../../src/maps/mapFilter";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const gn = (key: string, type: string): MapGraphNode =>
  ({ key, type, title: key, note: "", color: "", url: "" }) as MapGraphNode;
const ge = (from: string, to: string, kind: string): MapGraphEdge =>
  ({ from, to, kind, reason: "" }) as MapGraphEdge;

describe("applyFilter", () => {
  const nodes = [gn("a", "note"), gn("b", "note"), gn("t", "tag"), gn("o", "plan")];
  const edges = [ge("a", "b", "link"), ge("a", "t", "tag")];

  it("passes everything through when nothing is hidden", () => {
    expect(applyFilter(nodes, edges, NO_FILTER)).toEqual({ nodes, edges });
  });

  it("hides orphans", () => {
    const r = applyFilter(nodes, edges, { ...NO_FILTER, hideOrphans: true });
    expect(r.nodes.map((n) => n.key)).toEqual(["a", "b", "t"]);
    expect(r.edges).toHaveLength(2);
  });

  it("hides a node kind with the edges that touch it", () => {
    const r = applyFilter(nodes, edges, { ...NO_FILTER, hiddenNodes: ["tag"] });
    expect(r.nodes.map((n) => n.key)).toEqual(["a", "b", "o"]);
    expect(r.edges.map((e) => e.kind)).toEqual(["link"]);
  });

  it("hides an edge kind without orphaning its nodes", () => {
    const r = applyFilter(nodes, edges, {
      hideOrphans: true,
      hiddenNodes: [],
      hiddenEdges: ["tag"],
    });
    expect(r.nodes.map((n) => n.key)).toEqual(["a", "b", "t"]);
    expect(r.edges.map((e) => e.kind)).toEqual(["link"]);
  });

  it("toggles a kind", () => {
    expect(toggleKind(["tag"], "tag", true)).toEqual([]);
    expect(toggleKind([], "tag", false)).toEqual(["tag"]);
  });
});

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const nodes: MapNode[] = [
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
  { key: "note:n2", type: "note", title: "Garden", note: "", color: "", url: "" },
  { key: "tag:go", type: "tag", title: "go", note: "", color: "", url: "" },
  { key: "plan:p1", type: "plan", title: "Loner", note: "", color: "", url: "" },
];
const edges: MapEdge[] = [
  { from: "note:n1", to: "note:n2", kind: "link", reason: "", label: "" },
  { from: "note:n1", to: "tag:go", kind: "tag", reason: "", label: "" },
];

async function open(bridge: Bridge) {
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
  (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, { nodes, edges });
  const utils = renderScreen(
    <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={map.id} onNavigate={vi.fn()} />,
  );
  await screen.findByRole("button", { name: "Note: Ideas" });
  return { map, ...utils };
}

beforeEach(() => localStorage.clear());

describe("map filter popover", () => {
  it("hides orphans and kinds, says N of M, and remembers it per map", async () => {
    const user = userEvent.setup();
    const bridge = createFakeBridge(seed);
    const { map, unmount } = await open(bridge);
    await user.click(screen.getByRole("button", { name: "Filter nodes and edges" }));
    const panel = await screen.findByRole("dialog", { name: "Filter" });
    expect(panel).toBeTruthy();
    await user.click(screen.getByRole("switch", { name: "Hide orphans" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: "Plan: Loner" })).toBeNull());
    await user.click(screen.getByRole("checkbox", { name: "Tag" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: /^Tag: go/ })).toBeNull());
    expect(screen.getByText("2 of 4 nodes, 1 edge")).toBeTruthy();
    expect(JSON.parse(localStorage.getItem(`pr-map-filter-v1:${map.id}`)!)).toMatchObject({
      hideOrphans: true,
      hiddenNodes: ["tag"],
    });
    unmount();
    renderScreen(
      <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={map.id} onNavigate={vi.fn()} />,
    );
    await screen.findByRole("button", { name: "Note: Ideas" });
    expect(screen.queryByRole("button", { name: "Plan: Loner" })).toBeNull();
  });
});
