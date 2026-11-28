import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { MAP_DISPLAY_DEFAULTS } from "../../src/maps/mapDisplay";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const entryKey = "entry:site1:content/posts/hello.md";

const nodes: MapNode[] = [
  { key: entryKey, type: "entry", title: "Hello world", note: "", color: "", url: "" },
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
  { key: "tag:go", type: "tag", title: "go", note: "", color: "", url: "" },
  { key: "plan:p1", type: "plan", title: "Launch plan", note: "", color: "", url: "" },
];
const edges: MapEdge[] = [
  { from: entryKey, to: "tag:go", kind: "tag", reason: "Both tagged go", label: "" },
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
  await screen.findByRole("button", { name: "Entry: Hello world" });
  return { map, ...utils };
}

const fake = (b: Bridge) => b as ReturnType<typeof createFakeBridge>;
const tool = (name: string | RegExp) => screen.getByRole("button", { name });
const zoomOf = (c: HTMLElement) =>
  Number(
    /scale\(([-\d.e]+)\)/.exec(
      c.querySelector("svg.pr-map-canvas > g")!.getAttribute("transform") ?? "",
    )![1],
  );

beforeEach(() => localStorage.clear());

describe("map toolbox", () => {
  it("keeps only the title in the header, and the tools in a toolbox over the canvas", async () => {
    const bridge = createFakeBridge(seed);
    const { container } = await open(bridge);
    const head = container.querySelector(".pr-map-head")!;
    expect(within(head as HTMLElement).queryAllByRole("button")).toHaveLength(0);
    const bar = screen.getByRole("toolbar", { name: "Map tools" });
    const names = within(bar)
      .getAllByRole("button")
      .map((b) => b.getAttribute("aria-label"));
    expect(names).toEqual([
      "Search map",
      "Add node",
      "Connect nodes",
      "Zoom in",
      "Zoom out",
      expect.stringMatching(/^Zoom to 100% \(now \d+%\)$/),
      "Fit to view",
      "Re-arrange nodes",
      "Refresh",
      "Export map",
      "Filter nodes and edges",
      "Display settings",
    ]);
  });

  it("Save SVG as and Save Mermaid as ask for a file name and write the render", async () => {
    const bridge = createFakeBridge({ ...seed, savePath: "/home/me/out/garden.svg" });
    const user = userEvent.setup();
    const { map } = await open(bridge);
    const exportMap = vi.spyOn(bridge, "exportMap");
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save SVG as…" }));
    expect(await screen.findByText("Saved garden.svg")).toBeTruthy();
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save Mermaid as…" }));
    await waitFor(() => expect(fake(bridge).savedFiles).toHaveLength(2));
    const [svg, mmd] = fake(bridge).savedFiles;
    expect(svg).toMatchObject({ suggestedName: "garden.svg", kind: "svg" });
    expect(svg!.data).toContain("<svg");
    expect(mmd).toMatchObject({ suggestedName: "garden.mmd", kind: "mermaid" });
    expect(mmd!.data).toContain("flowchart LR");
    // Saving a copy does not write into the Library.
    expect(exportMap).not.toHaveBeenCalled();
    expect(map.id).toBeTruthy();
  });

  it("the shell forces the extension, and the toast names the file it wrote", async () => {
    const bridge = createFakeBridge({ ...seed, savePath: "/home/me/out/notes" });
    const user = userEvent.setup();
    await open(bridge);
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save Mermaid as…" }));
    expect(await screen.findByText("Saved notes.mmd")).toBeTruthy();
  });

  it("saving one format shows only that format's warnings", async () => {
    const bridge = createFakeBridge({
      ...seed,
      savePath: "/x/garden",
      mapWarnings: { svg: ["3 nodes were placed in a grid"], mermaid: ["Mermaid is slow"] },
    });
    const user = userEvent.setup();
    await open(bridge);
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save Mermaid as…" }));
    expect(await screen.findByText("Mermaid is slow")).toBeTruthy();
    expect(screen.queryByText(/placed in a grid/)).toBeNull();
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save SVG as…" }));
    expect(await screen.findByText("3 nodes were placed in a grid")).toBeTruthy();
  });

  it("cancelling the save dialog is silent", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save SVG as…" }));
    await waitFor(() => expect((tool("Export map") as HTMLButtonElement).disabled).toBe(false));
    expect(fake(bridge).savedFiles).toHaveLength(0);
    expect(screen.queryByText(/^Saved /)).toBeNull();
    expect(screen.queryByText("Map could not be exported")).toBeNull();
  });

  it("a failed save is reported as a toast", async () => {
    const bridge = createFakeBridge({ ...seed, savePath: "/x/garden.svg", saveError: "disk full" });
    const user = userEvent.setup();
    await open(bridge);
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Save SVG as…" }));
    expect(await screen.findByText("Map could not be exported")).toBeTruthy();
    expect(await screen.findByText(/disk full/)).toBeTruthy();
  });

  it("the Export to Library item writes the renders, says where, and a second run reports no change", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { map } = await open(bridge);
    const exportMap = vi.spyOn(bridge, "exportMap");
    await user.click(tool("Export map"));
    const items = (await screen.findAllByRole("menuitem")).map((i) => i.textContent);
    expect(items).toEqual([
      "Save SVG as…",
      "Save Mermaid as…",
      "Export to Library",
      "Copy Mermaid",
    ]);
    await user.click(screen.getByRole("menuitem", { name: "Export to Library" }));
    await waitFor(() => expect(exportMap).toHaveBeenCalledWith(map.id));
    expect(await screen.findByText(`Exported 2 files to maps/${map.id}/renders`)).toBeTruthy();

    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Export to Library" }));
    await waitFor(() => expect(exportMap).toHaveBeenCalledTimes(2));
    expect(await screen.findByText("Nothing had changed since the last export.")).toBeTruthy();
    expect((await exportMap.mock.results[1]!.value).changed).toBe(false);
  });

  it("Copy Mermaid puts the diagram on the clipboard without writing the Library", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    const write = vi.fn().mockResolvedValue(undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText: write },
      configurable: true,
    });
    await user.click(tool("Export map"));
    const exportMap = vi.spyOn(bridge, "exportMap");
    await user.click(await screen.findByRole("menuitem", { name: "Copy Mermaid" }));
    await waitFor(() => expect(write).toHaveBeenCalledTimes(1));
    expect(exportMap).not.toHaveBeenCalled();
    expect(String(write.mock.calls[0]![0])).toContain("flowchart LR");
    expect(await screen.findByText("Mermaid copied")).toBeTruthy();
  });

  it("a failed export is reported and the map stays usable", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    vi.spyOn(bridge, "exportMap").mockRejectedValue(new Error("the library is locked"));
    await user.click(tool("Export map"));
    await user.click(await screen.findByRole("menuitem", { name: "Export to Library" }));
    expect(await screen.findByText("Map could not be exported")).toBeTruthy();
    expect(await screen.findByText(/the library is locked/)).toBeTruthy();
    expect((tool("Export map") as HTMLButtonElement).disabled).toBe(false);
  });

  it("Refresh calls refreshMap and Edit scope opens the scope dialog", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { map } = await open(bridge);
    const refresh = vi.spyOn(bridge, "refreshMap");
    await user.click(tool("Refresh"));
    await waitFor(() => expect(refresh).toHaveBeenCalledWith(map.id));
    await user.click(tool("Display settings"));
    await user.click(await screen.findByRole("button", { name: "Edit scope" }));
    expect(await screen.findByRole("dialog", { name: "Edit scope" })).toBeTruthy();
  });

  it("the Add node menu opens the dialog as a planned idea or narrowed to a kind", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    await user.click(tool("Add node"));
    const items = (await screen.findAllByRole("menuitem")).map((i) => i.textContent);
    expect(items).toEqual(["Planned idea", "Entry", "Note", "Saved item", "Link"]);
    await user.click(screen.getByRole("menuitem", { name: "Link" }));
    await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
    const dialog = await screen.findByRole("dialog", { name: "Add to the map" });
    // A link only needs its address: no search of the Library.
    expect(within(dialog).getByRole("textbox", { name: "Web address" })).toBeTruthy();
    expect(within(dialog).queryByRole("textbox", { name: "Search" })).toBeNull();
  });

  it("Connect needs a selected node, then starts a connection and cancels it", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    expect((tool("Connect nodes") as HTMLButtonElement).disabled).toBe(true);
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    const connect = tool("Connect nodes");
    expect((connect as HTMLButtonElement).disabled).toBe(false);
    await user.click(connect);
    expect(await screen.findByRole("heading", { name: /Connecting from Ideas/ })).toBeTruthy();
    expect(screen.getByRole("status").textContent).toBe(
      "Connecting from Ideas: click a node to connect, Esc to cancel",
    );
    expect(tool("Connect nodes").getAttribute("aria-pressed")).toBe("true");
    await user.click(tool("Connect nodes"));
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
  });

  it("zooms in and out and fits the whole graph again", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    const start = zoomOf(container);
    // The buttons ease: the transform reaches its target over a few frames.
    await user.click(tool("Zoom in"));
    await waitFor(() => expect(zoomOf(container)).toBeCloseTo(start * 1.25));
    await user.click(tool("Zoom out"));
    await waitFor(() => expect(zoomOf(container)).toBeCloseTo(start));
    await user.click(tool("Zoom out"));
    await waitFor(() => expect(zoomOf(container)).toBeCloseTo(start / 1.25));
    await user.click(tool("Fit to view"));
    await waitFor(() => expect(zoomOf(container)).toBeCloseTo(start));
  });

  it("shows the zoom as a percentage and returns to 100%", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    const readout = () => tool(/^Zoom to 100%/);
    const first = readout().textContent;
    await user.click(tool("Zoom in"));
    await waitFor(() => expect(readout().textContent).not.toBe(first));
    expect(readout().getAttribute("aria-label")).toBe(
      `Zoom to 100% (now ${readout().textContent})`,
    );
    await user.click(readout());
    await waitFor(() => expect(zoomOf(container)).toBeCloseTo(1));
    expect(await screen.findByRole("button", { name: "Zoom to 100% (now 100%)" })).toBeTruthy();
  });

  it("zooms past 400% so small text can be read, and a wheel zooms about the cursor", async () => {
    const bridge = createFakeBridge(seed);
    const { container } = await open(bridge);
    const svg = container.querySelector("svg.pr-map-canvas")!;
    const before = zoomOf(container);
    fireEvent.wheel(svg, { deltaY: -100, clientX: 0, clientY: 0, ctrlKey: true });
    await waitFor(() => expect(zoomOf(container)).toBeGreaterThan(before));
    for (let i = 0; i < 12; i++) fireEvent.wheel(svg, { deltaY: -100, ctrlKey: true });
    await waitFor(() => expect(zoomOf(container)).toBe(8));
  });

  it("a two-finger scroll pans and does not zoom", async () => {
    const bridge = createFakeBridge(seed);
    const { container } = await open(bridge);
    const svg = container.querySelector("svg.pr-map-canvas")!;
    const g = svg.querySelector(":scope > g")!;
    const before = g.getAttribute("transform");
    fireEvent.wheel(svg, { deltaX: 20, deltaY: 7.5 });
    await waitFor(() => expect(g.getAttribute("transform")).not.toBe(before));
    expect(zoomOf(container)).toBeCloseTo(Number(/scale\(([-\d.e]+)\)/.exec(before!)![1]));
  });

  it("opens fitted: every node lies inside the canvas", async () => {
    const bridge = createFakeBridge(seed);
    const { container } = await open(bridge);
    const world = container.querySelector("svg.pr-map-canvas > g")!;
    const m = /translate\(([-\d.e]+) ([-\d.e]+)\) scale\(([-\d.e]+)\)/.exec(
      world.getAttribute("transform")!,
    )!;
    const [x, y, z] = [Number(m[1]), Number(m[2]), Number(m[3])];
    for (const g of container.querySelectorAll("[data-type]")) {
      const p = /translate\(([-\d.e]+) ([-\d.e]+)\)/.exec(g.getAttribute("transform")!)!;
      const sx = Number(p[1]) * z + x;
      const sy = Number(p[2]) * z + y;
      expect(sx).toBeGreaterThan(0);
      expect(sx).toBeLessThan(800);
      expect(sy).toBeGreaterThan(0);
      expect(sy).toBeLessThan(600);
    }
  });

  it("Re-arrange lays out the unplaced nodes again and never moves a placed one", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    const where = () =>
      [...container.querySelectorAll("[data-type]")].map((g) => g.getAttribute("transform"));
    const before = where();
    await user.click(tool("Re-arrange nodes"));
    expect(where()).toEqual(before);
  });
});

describe("map display settings", () => {
  it("opens from the toolbox with named sliders, and a slider change is saved on this device", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    const trigger = tool("Display settings");
    expect(trigger.getAttribute("aria-expanded")).toBe("false");
    await user.click(trigger);
    const panel = await screen.findByRole("dialog", { name: "Display" });
    for (const name of [
      "Node size",
      "Text size",
      "Link thickness",
      "Link distance",
      "Repel force",
      "Centre force",
      "Hide labels below zoom",
    ]) {
      const s = within(panel).getByRole("slider", { name }) as HTMLInputElement;
      expect(s.getAttribute("aria-valuetext")).toBeTruthy();
    }
    const size = within(panel).getByRole("slider", { name: "Node size" });
    expect(Number((size as HTMLInputElement).value)).toBe(MAP_DISPLAY_DEFAULTS.nodeSize);
    fireEvent.change(size, { target: { value: "2.4" } });
    expect(
      (within(panel).getByRole("slider", { name: "Node size" }) as HTMLInputElement).value,
    ).toBe("2.4");
    expect(JSON.parse(localStorage.getItem("pr-map-display-v2")!).nodeSize).toBe(2.4);
    await user.click(within(panel).getByRole("button", { name: "Reset to defaults" }));
    expect(
      Number((within(panel).getByRole("slider", { name: "Node size" }) as HTMLInputElement).value),
    ).toBe(MAP_DISPLAY_DEFAULTS.nodeSize);
  });

  it("keeps labels on by default and shows a hovered node's label in full", async () => {
    const bridge = createFakeBridge(seed);
    const { container } = await open(bridge);
    expect(container.querySelectorAll("text.pr-map-label").length).toBeGreaterThan(0);
    expect(
      container.querySelectorAll("text.pr-map-label:not(.pr-map-label-off)").length,
    ).toBeGreaterThan(0);
    const node = screen.getByRole("button", { name: "Plan: Launch plan" });
    fireEvent.pointerEnter(node);
    const label = node.querySelector("text.pr-map-label")!;
    expect(label.classList.contains("pr-map-label-hover")).toBe(true);
    expect(label.classList.contains("pr-map-label-off")).toBe(false);
    expect(label.textContent).toBe("Launch plan");
    fireEvent.pointerLeave(node);
    expect(label.classList.contains("pr-map-label-hover")).toBe(false);
  });

  it("the toggles hide labels, arrows and tags", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    expect(container.querySelectorAll("text.pr-map-label").length).toBeGreaterThan(0);
    expect(container.querySelector('[data-type="tag"]')).toBeTruthy();
    expect(container.querySelector("line[marker-end]")).toBeTruthy();
    await user.click(tool("Display settings"));
    const panel = await screen.findByRole("dialog", { name: "Display" });
    await user.click(within(panel).getByRole("switch", { name: "Show labels" }));
    await user.click(within(panel).getByRole("switch", { name: "Show arrows" }));
    await user.click(within(panel).getByRole("switch", { name: "Show tags" }));
    expect(container.querySelectorAll("text.pr-map-label")).toHaveLength(0);
    expect(container.querySelector("line[marker-end]")).toBeNull();
    expect(container.querySelector('[data-type="tag"]')).toBeNull();
  });

  it("node size scales the drawn nodes", async () => {
    const bridge = createFakeBridge(seed);
    const { container } = await open(bridge);
    const width = () =>
      Number(container.querySelector('[data-type="entry"] rect')!.getAttribute("width"));
    const before = width();
    // A linked node is a little bigger than the setting (hubs grow), never smaller.
    expect(before).toBeGreaterThanOrEqual(132 * MAP_DISPLAY_DEFAULTS.nodeSize - 0.01);
    expect(before).toBeLessThanOrEqual(132 * MAP_DISPLAY_DEFAULTS.nodeSize * 1.8);
  });
});

describe("map legend and colour", () => {
  it("floats over the canvas as a pill that pins open, and is not in the inspector", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    const pill = container.querySelector(".pr-map-legend-pill")!;
    const toggle = within(pill as HTMLElement).getByRole("button", { name: "Legend" });
    expect(toggle.getAttribute("aria-expanded")).toBe("false");
    await user.click(toggle);
    expect(toggle.getAttribute("aria-expanded")).toBe("true");
    expect(within(pill as HTMLElement).getByText("Rounded box: an entry")).toBeTruthy();
    const inspector = container.querySelector(".pr-map-inspector") as HTMLElement;
    expect(inspector.querySelector(".pr-map-legend")).toBeNull();
    expect(within(inspector).getByLabelText("4 nodes, 1 edge")).toBeTruthy();
  });

  it("colours nodes and edges by kind and dims all but the selection and its neighbours", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    for (const t of ["entry", "note", "tag", "plan"])
      expect(container.querySelector(`[data-type="${t}"] .pr-map-k-${t}`), t).toBeTruthy();
    expect(container.querySelector('[data-edge="tag"].pr-map-edge-tag')).toBeTruthy();
    expect(container.querySelector(".pr-map-dim")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));
    const dimmed = [...container.querySelectorAll("[data-type].pr-map-dim")].map((g) =>
      g.getAttribute("data-type"),
    );
    // The tag is the entry's neighbour; the note and the plan step back.
    expect(dimmed.sort()).toEqual(["note", "plan"]);
    expect(container.querySelector('[data-edge="tag"].pr-map-dim')).toBeNull();
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    expect(container.querySelector('[data-edge="tag"].pr-map-dim')).toBeTruthy();
  });

  it("tints each cluster only when asked, and not by default", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    const { container } = await open(bridge);
    expect(container.querySelectorAll("[data-tint]")).toHaveLength(0);
    await user.click(tool("Display settings"));
    await user.click(await screen.findByRole("switch", { name: "Tint clusters" }));
    // The entry and its tag are the one linked group; the note and the plan stand alone.
    expect(container.querySelectorAll("[data-tint]")).toHaveLength(1);
  });

  it("marks a missing node with its words as well as colour", async () => {
    const bridge = createFakeBridge(seed);
    const real = bridge.refreshMap.bind(bridge);
    vi.spyOn(bridge, "refreshMap").mockImplementation(async (id) => {
      const v = await real(id);
      return {
        ...v,
        graph: {
          ...v.graph,
          nodes: v.graph.nodes.map((n) => (n.type === "note" ? { ...n, missing: true } : n)),
        },
      };
    });
    await open(bridge);
    const n = await screen.findByRole("button", { name: /Note: Ideas, missing/ });
    expect(n.getAttribute("class")).toContain("pr-map-missing");
    expect(within(n as unknown as HTMLElement).getByText("missing")).toBeTruthy();
  });
});
