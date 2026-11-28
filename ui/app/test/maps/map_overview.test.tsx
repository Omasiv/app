import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { mapOverview } from "../../src/maps/mapStats";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const node = (key: string, type: MapNode["type"], title: string): MapNode => ({
  key,
  type,
  title,
  note: "",
  color: "",
  url: "",
});
const nodes: MapNode[] = [
  node("entry:site1:content/posts/hello.md", "entry", "Hello world"),
  node("note:n1", "note", "Ideas"),
  node("note:n2", "note", "Drafts"),
  node("tag:go", "tag", "go"),
  node("plan:p1", "plan", "Loner"),
];
const edge = (from: string, to: string, kind: MapEdge["kind"]): MapEdge => ({
  from,
  to,
  kind,
  reason: "because",
  label: "",
});
const edges: MapEdge[] = [
  edge("note:n1", "tag:go", "tag"),
  edge("note:n2", "tag:go", "tag"),
  edge("entry:site1:content/posts/hello.md", "tag:go", "tag"),
  edge("note:n1", "note:n2", "note-link"),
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
  renderScreen(
    <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={map.id} onNavigate={vi.fn()} />,
  );
  await screen.findByRole("button", { name: "Note: Ideas" });
  return map;
}

beforeEach(() => localStorage.clear());

describe("mapOverview", () => {
  it("counts kinds, orphans and hubs", () => {
    const g = {
      nodes: nodes.map((n) => ({
        ...n,
        missing: n.key === "plan:p1",
        manual: false,
        x: null,
        y: null,
      })),
      edges: edges.map((e) => ({
        ...e,
        manual: false,
        annotated: false,
        vanished: false,
        excluded: false,
      })),
    };
    const s = mapOverview(g.nodes, g.edges);
    expect(s).toMatchObject({ nodes: 5, edges: 4, orphans: 1, byNode: { note: 2, tag: 1 } });
    expect(s.byEdge).toEqual({ tag: 3, "note-link": 1 });
    expect(s.hubs[0]!.node.key).toBe("tag:go");
    expect(s.hubs[0]!.degree).toBe(3);
    expect(s.missing.map((n) => n.key)).toEqual(["plan:p1"]);
  });
});

describe("map overview panel", () => {
  it("shows tiles, kinds, hubs and missing nodes when nothing is selected", async () => {
    await open(createFakeBridge(seed));
    const panel = screen.getByRole("complementary", { name: "Selected" });
    expect(within(panel).getByLabelText("5 nodes, 4 edges")).toBeTruthy();
    expect(within(panel).getByRole("button", { name: "Note, 2, shown" })).toBeTruthy();
    expect(within(panel).getByRole("button", { name: "Shared tag, 3, shown" })).toBeTruthy();
    expect(within(panel).getByRole("button", { name: "go, 3 connections" })).toBeTruthy();
    expect(within(panel).queryByRole("list", { name: "Missing nodes" })).toBeNull();
  });

  it("a kind row toggles that kind in the filter, and can toggle it back", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "Tag, 1, shown" }));
    await waitFor(() => expect(screen.queryByRole("button", { name: "Tag: go" })).toBeNull());
    expect(
      JSON.parse(
        localStorage.getItem(
          Object.keys(localStorage).find((k) => k.startsWith("pr-map-filter"))!,
        )!,
      ).hiddenNodes,
    ).toEqual(["tag"]);
    await user.click(screen.getByRole("button", { name: "Tag, 1, hidden" }));
    expect(await screen.findByRole("button", { name: "Tag: go" })).toBeTruthy();
  });

  it("clicking a hub selects it", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "go, 3 connections" }));
    expect(await screen.findByRole("heading", { name: "go" })).toBeTruthy();
  });

  it("the panel collapses, stays collapsed when the screen is opened again, and expands", async () => {
    const user = userEvent.setup();
    const bridge = createFakeBridge(seed);
    await open(bridge);
    await user.click(screen.getByRole("button", { name: "Hide the panel" }));
    expect(screen.queryByLabelText("5 nodes, 4 edges")).toBeNull();
    expect(localStorage.getItem("pr-map-inspector-collapsed-v1")).toBe("1");
    await user.click(screen.getByRole("button", { name: "Show the panel" }));
    expect(await screen.findByLabelText("5 nodes, 4 edges")).toBeTruthy();
    expect(localStorage.getItem("pr-map-inspector-collapsed-v1")).toBeNull();
  });

  it("starts collapsed when it was left collapsed", async () => {
    localStorage.setItem("pr-map-inspector-collapsed-v1", "1");
    await open(createFakeBridge(seed));
    expect(screen.getByRole("button", { name: "Show the panel" })).toBeTruthy();
  });
});
