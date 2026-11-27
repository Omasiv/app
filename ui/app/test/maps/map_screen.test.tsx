import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapNode, MapView } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const entryKey = "entry:site1:content/posts/hello.md";
const urlKey = "url:https://example.com/x";

const nodes: MapNode[] = [
  { key: entryKey, type: "entry", title: "Hello world", note: "", color: "", url: "" },
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
  { key: "saved:s1", type: "saved", title: "Saved article", note: "", color: "", url: "" },
  {
    key: urlKey,
    type: "url",
    title: "https://example.com/x",
    note: "",
    color: "",
    url: "https://example.com/x",
  },
  { key: "tag:go", type: "tag", title: "go", note: "", color: "", url: "" },
  { key: "plan:p1", type: "plan", title: "Launch plan", note: "", color: "", url: "" },
];

const tagEdge: MapEdge = {
  from: entryKey,
  to: "tag:go",
  kind: "tag",
  reason: "Both tagged go",
  label: "",
};

/** A map with discovered nodes and edges, as a refresh would find them. */
async function makeMap(bridge: Bridge, found: { nodes: MapNode[]; edges: MapEdge[] }) {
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
  (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, found);
  return map;
}

function renderMap(bridge: Bridge, mapId: string, onNavigate = vi.fn()) {
  renderScreen(
    <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={mapId} onNavigate={onNavigate} />,
  );
  return onNavigate;
}

describe("map screen", () => {
  it("calls refreshMap on open", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const refresh = vi.spyOn(bridge, "refreshMap");
    renderMap(bridge, map.id);
    await waitFor(() => expect(refresh).toHaveBeenCalledWith(map.id));
    expect(await screen.findByRole("heading", { name: "Garden" })).toBeTruthy();
  });

  it("renders a node per entry, note, saved item, link, tag and plan with distinct shapes", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    renderMap(bridge, map.id);
    const expected: [string, string][] = [
      ["Entry: Hello world", "entry"],
      ["Note: Ideas", "note"],
      ["Saved item: Saved article", "saved"],
      ["Link: https://example.com/x", "url"],
      ["Tag: go", "tag"],
      ["Plan: Launch plan", "plan"],
    ];
    const types = new Set<string>();
    for (const [name, type] of expected) {
      const node = await screen.findByRole("button", { name });
      expect(node.getAttribute("data-type")).toBe(type);
      types.add(node.getAttribute("data-type")!);
    }
    expect(types.size).toBe(6);
  });

  it("selecting an edge shows its reason", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [tagEdge] });
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Shared tag: Hello world to go" }));
    expect(await screen.findByText("Both tagged go")).toBeTruthy();
  });

  it("Open on an entry node goes to the entry route", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const user = userEvent.setup();
    const onNavigate = renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Entry: Hello world" }));
    await user.click(await screen.findByRole("button", { name: "Open" }));
    await waitFor(() =>
      expect(onNavigate).toHaveBeenCalledWith({
        kind: "entry",
        siteId: "site1",
        ref: { collection: "posts", path: "content/posts/hello.md" },
      }),
    );
  });

  it("Open on a note node goes to the note route", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const user = userEvent.setup();
    const onNavigate = renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Note: Ideas" }));
    await user.click(await screen.findByRole("button", { name: "Open" }));
    expect(onNavigate).toHaveBeenCalledWith({ kind: "library-notes", noteId: "n1" });
  });

  it("marks a missing node and disables its Open", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const real = bridge.refreshMap.bind(bridge);
    vi.spyOn(bridge, "refreshMap").mockImplementation(async (id) => {
      const v: MapView = await real(id);
      return {
        ...v,
        graph: {
          ...v.graph,
          nodes: v.graph.nodes.map((n) => (n.key === entryKey ? { ...n, missing: true } : n)),
        },
      };
    });
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: /^Entry: Hello world, missing/ }));
    const open = await screen.findByRole("button", { name: "Open" });
    const disabled = open.matches(":disabled") || open.getAttribute("aria-disabled") === "true";
    expect(disabled).toBe(true);
    expect(screen.getByText(/no longer in the map's scope/)).toBeTruthy();
  });

  it("shows the truncation warning at the node cap", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const real = bridge.refreshMap.bind(bridge);
    vi.spyOn(bridge, "refreshMap").mockImplementation(async (id) => {
      const v: MapView = await real(id);
      return { ...v, graph: { ...v.graph, truncated: true } };
    });
    renderMap(bridge, map.id);
    const warning = await screen.findByText(/narrow the scope/i);
    expect(warning.textContent).toContain("500");
  });

  it("shows a vanished annotated edge as no longer found", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [tagEdge] });
    await bridge.editMap(map.id, map.revision, [
      { op: "annotateEdge", edge: tagEdge, text: "Keep this link" },
    ]);
    (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, {
      nodes,
      edges: [],
    });
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Shared tag: Hello world to go" }));
    const inspector = (await screen.findByText(/no longer found/)).closest("aside") ?? document;
    expect(within(inspector as HTMLElement).getByText("Keep this link")).toBeTruthy();
  });

  it("Open on a link node opens its URL through the bridge", async () => {
    const bridge = createFakeBridge(seed);
    const openUrl = vi.fn(async () => {});
    bridge.openUrl = openUrl;
    const map = await makeMap(bridge, { nodes, edges: [] });
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Link: https://example.com/x" }));
    await user.click(await screen.findByRole("button", { name: "Open link" }));
    await waitFor(() => expect(openUrl).toHaveBeenCalledWith("https://example.com/x"));
  });

  it("disables Open link for a javascript: URL and never opens it", async () => {
    const bridge = createFakeBridge(seed);
    const openUrl = vi.fn(async () => {});
    bridge.openUrl = openUrl;
    const bad = {
      key: "url:javascript:alert(1)",
      type: "url" as const,
      title: "javascript:alert(1)",
      note: "",
      color: "",
      url: "javascript:alert(1)",
    };
    const map = await makeMap(bridge, { nodes: [bad], edges: [] });
    const user = userEvent.setup();
    renderMap(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Link: javascript:alert(1)" }));
    const open = await screen.findByRole("button", { name: "Open link" });
    const disabled = open.matches(":disabled") || open.getAttribute("aria-disabled") === "true";
    expect(disabled).toBe(true);
    expect(screen.getByText(/Only web addresses/)).toBeTruthy();
    await user.click(open);
    expect(openUrl).not.toHaveBeenCalled();
  });

  it("a plain click on empty background clears the selection", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const user = userEvent.setup();
    const { container } = renderScreen(
      <MapScreen bridge={bridge} sites={[]} mapId={map.id} onNavigate={vi.fn()} />,
    );
    await user.click(await screen.findByRole("button", { name: "Note: Ideas" }));
    expect(await screen.findByRole("heading", { name: "Ideas" })).toBeTruthy();
    const bg = container.querySelector("[data-bg]")!;
    fireEvent.pointerDown(bg, { clientX: 10, clientY: 10, pointerId: 1 });
    fireEvent.pointerUp(bg, { clientX: 10, clientY: 10, pointerId: 1 });
    fireEvent.click(bg);
    expect(await screen.findByText(/Select a node or an edge/)).toBeTruthy();
  });

  it("dragging the background pans without clearing the selection", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const user = userEvent.setup();
    const { container } = renderScreen(
      <MapScreen bridge={bridge} sites={[]} mapId={map.id} onNavigate={vi.fn()} />,
    );
    await user.click(await screen.findByRole("button", { name: "Note: Ideas" }));
    const svg = container.querySelector("svg.pr-map-canvas")!;
    const world = () => svg.querySelector(":scope > g")!.getAttribute("transform");
    const before = world();
    const bg = container.querySelector("[data-bg]")!;
    fireEvent.pointerDown(bg, { clientX: 10, clientY: 10, pointerId: 1 });
    fireEvent.pointerMove(svg, { clientX: 60, clientY: 40, pointerId: 1 });
    fireEvent.pointerUp(svg, { clientX: 60, clientY: 40, pointerId: 1 });
    fireEvent.click(svg);
    // The transform is written on the next animation frame, not at the event.
    await waitFor(() => expect(world()).not.toBe(before));
    expect(screen.getByRole("heading", { name: "Ideas" })).toBeTruthy();
  });
});
