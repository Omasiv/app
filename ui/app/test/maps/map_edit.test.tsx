import { describe, expect, it, vi } from "vitest";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapNode, MapOp, MapView, SavedItem } from "@pressroom/bridge";
import { DirtyProvider, useDirty } from "../../src/shell/dirty";
import { MapScreen } from "../../src/maps/MapScreen";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed: FakeSeed = {
  ...sampleSeed(),
  library: { repoUrl: "", branch: "main" },
  saved: [
    {
      id: "s1",
      url: "https://a.example/post",
      title: "A post",
      site: "a.example",
      discussion: "",
      note: "",
      saved: "2026-11-19T00:00:00Z",
      copy: "none",
      highlights: 0,
      copyError: "",
      copyText: "",
      highlightList: [],
    } as SavedItem,
  ],
};
const entryKey = "entry:site1:content/posts/hello.md";
const olderKey = "entry:site1:content/posts/older.md";

const nodes: MapNode[] = [
  { key: entryKey, type: "entry", title: "Hello world", note: "", color: "", url: "" },
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
];
const tagEdge: MapEdge = {
  from: entryKey,
  to: "tag:go",
  kind: "tag",
  reason: "Both tagged go",
  label: "",
};
const tagNode: MapNode = { key: "tag:go", type: "tag", title: "go", note: "", color: "", url: "" };

/** An edge as the bridge takes it: every field a MapEdge carries. */
const edgeOf = (from: string, to: string, kind: MapEdge["kind"]): MapEdge => ({
  from,
  to,
  kind,
  reason: "",
  label: "",
});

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

function DirtyStatus() {
  const { anyDirty } = useDirty();
  return <output aria-label="dirty status">{anyDirty ? "dirty" : "clean"}</output>;
}

function Leave({ go }: { go(): void }) {
  const { confirmIfDirty } = useDirty();
  return (
    <button type="button" onClick={() => confirmIfDirty(go, "Leave this map")}>
      Leave
    </button>
  );
}

/** The map screen inside the app's dirty guard, as App mounts it. */
function renderEditor(bridge: Bridge, mapId: string, go = vi.fn()) {
  const utils = renderScreen(
    <DirtyProvider>
      <DirtyStatus />
      <Leave go={go} />
      <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={mapId} onNavigate={vi.fn()} />
    </DirtyProvider>,
  );
  return { ...utils, go };
}

/** The canvas position of a node, as drawn. */
const placed = (el: Element) => {
  const m = /translate\(([-\d.e]+) ([-\d.e]+)\)/.exec(el.getAttribute("transform") ?? "");
  return { x: Number(m![1]), y: Number(m![2]) };
};
/** The canvas zoom, from the world group's transform. */
const zoomOf = (container: HTMLElement) => {
  const world = container.querySelector("svg.pr-map-canvas > g")!;
  return Number(/scale\(([-\d.e]+)\)/.exec(world.getAttribute("transform") ?? "")![1]);
};

/** Drags a node by a screen offset with the pointer, as a person does. */
function dragNode(node: Element, dx: number, dy: number) {
  fireEvent.pointerDown(node, { clientX: 100, clientY: 100, pointerId: 1 });
  fireEvent.pointerMove(node, { clientX: 100 + dx / 2, clientY: 100 + dy / 2, pointerId: 1 });
  fireEvent.pointerMove(node, { clientX: 100 + dx, clientY: 100 + dy, pointerId: 1 });
  fireEvent.pointerUp(node, { clientX: 100 + dx, clientY: 100 + dy, pointerId: 1 });
}

/** Opens the toolbox's Add node menu and picks an item: a planned idea unless another is named. */
async function openAdd(user: ReturnType<typeof userEvent.setup>, item = "Planned idea") {
  await user.click(await screen.findByRole("button", { name: "Add node" }));
  await user.click(await screen.findByRole("menuitem", { name: item }));
  await waitFor(() => expect(screen.queryByRole("menu")).toBeNull());
  // The menu hands focus back to its button a moment after it closes; let that settle.
  await new Promise((r) => setTimeout(r, 150));
}

describe("map editing", () => {
  it("adds a planned node and persists layout", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const edit = vi.spyOn(bridge, "editMap");
    const save = vi.spyOn(bridge, "saveMapLayout");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await openAdd(user);
    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByRole("textbox", { name: "Title" }), "Launch plan");
    await user.click(within(dialog).getByRole("button", { name: "Add planned idea" }));

    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]).toEqual([
      map.id,
      map.revision,
      [
        {
          op: "addNode",
          node: { key: "", type: "plan", title: "Launch plan", note: "", color: "", url: "" },
        },
      ],
    ]);
    const added = await screen.findByRole("button", { name: "Plan: Launch plan" });
    expect(added.getAttribute("data-type")).toBe("plan");
    // The new node is pinned where it was placed, so the layout keeps it there.
    await waitFor(() => expect(save).toHaveBeenCalled(), { timeout: 3000 });
    const planKey = (await bridge.getMap(map.id)).graph.nodes.find((n) => n.type === "plan")!.key;
    expect(save.mock.calls.at(-1)![2].positions[planKey]).toBeDefined();
  });

  it("drags a node and saves layout after a pause (debounced)", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const save = vi.spyOn(bridge, "saveMapLayout");
    const { container } = renderEditor(bridge, map.id);
    const node = await screen.findByRole("button", { name: "Note: Ideas" });
    const before = placed(node);
    const zoom = zoomOf(container);
    vi.useFakeTimers();
    try {
      dragNode(node, 60, 30);
      await act(() => vi.advanceTimersByTimeAsync(500));
      expect(save).not.toHaveBeenCalled();
      await act(() => vi.advanceTimersByTimeAsync(300));
    } finally {
      vi.useRealTimers();
    }
    expect(save).toHaveBeenCalledTimes(1);
    const [id, rev, layout] = save.mock.calls[0]!;
    expect(id).toBe(map.id);
    expect(rev).toBe(map.revision);
    expect(layout.positions["note:n1"]!.x).toBeCloseTo(before.x + 60 / zoom);
    expect(layout.positions["note:n1"]!.y).toBeCloseTo(before.y + 30 / zoom);
    expect(placed(screen.getByRole("button", { name: "Note: Ideas" })).x).toBeCloseTo(
      before.x + 60 / zoom,
    );
  });

  it("connects two nodes with a labelled manual edge", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Entry: Hello world" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    await user.type(screen.getByRole("textbox", { name: "Label (optional)" }), "Inspired by");
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));

    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    const ops: MapOp[] = [
      { op: "addEdge", edge: edgeOf(entryKey, "note:n1", "manual") },
      {
        op: "annotateEdge",
        edge: edgeOf(entryKey, "note:n1", "manual"),
        text: "Inspired by",
      },
    ];
    expect(edit.mock.calls[0]).toEqual([map.id, map.revision, ops]);
    expect(
      await screen.findByRole("button", { name: "Drawn by you: Hello world to Ideas" }),
    ).toBeTruthy();
    expect(screen.getByText("Inspired by")).toBeTruthy();
  });

  it("removes a manual connection", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    await bridge.editMap(map.id, map.revision, [
      { op: "addEdge", edge: edgeOf(entryKey, "note:n1", "manual") },
    ]);
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(
      await screen.findByRole("button", { name: "Drawn by you: Hello world to Ideas" }),
    );
    await user.click(screen.getByRole("button", { name: "Remove connection" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toEqual([
      { op: "removeEdge", edge: edgeOf(entryKey, "note:n1", "manual") },
    ]);
    await waitFor(() =>
      expect(
        screen.queryByRole("button", { name: "Drawn by you: Hello world to Ideas" }),
      ).toBeNull(),
    );
  });

  it("excludes a discovered edge and restores it from the hidden list", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, {
      nodes: [...nodes, tagNode],
      edges: [tagEdge],
    });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Shared tag: Hello world to go" }));
    await user.click(screen.getByRole("button", { name: "Hide this connection" }));

    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toEqual([{ op: "excludeEdge", edge: tagEdge }]);
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: "Shared tag: Hello world to go" })).toBeNull(),
    );
    const hidden = screen.getByRole("list", { name: "Hidden connections" });
    expect(within(hidden).getByText("Hello world to go")).toBeTruthy();

    await user.click(within(hidden).getByRole("button", { name: "Restore" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(2));
    expect(edit.mock.calls[1]![2]).toEqual([{ op: "restoreEdge", edge: tagEdge }]);
    expect(
      await screen.findByRole("button", { name: "Shared tag: Hello world to go" }),
    ).toBeTruthy();
  });

  it("annotates an edge", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes: [...nodes, tagNode], edges: [tagEdge] });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Shared tag: Hello world to go" }));
    await user.type(screen.getByRole("textbox", { name: "Connection note" }), "Keep this");
    await user.click(screen.getByRole("button", { name: "Save note" }));

    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toEqual([
      { op: "annotateEdge", edge: tagEdge, text: "Keep this" },
    ]);
    expect(await screen.findByText("Keep this")).toBeTruthy();
  });

  it("dismisses a no-longer-found edge", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes: [...nodes, tagNode], edges: [tagEdge] });
    await bridge.editMap(map.id, map.revision, [
      { op: "annotateEdge", edge: tagEdge, text: "Keep this link" },
    ]);
    (bridge as ReturnType<typeof createFakeBridge>).maps.seedDiscovered(map.id, {
      nodes: [...nodes, tagNode],
      edges: [],
    });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Shared tag: Hello world to go" }));
    await user.click(screen.getByRole("button", { name: "Dismiss" }));

    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    // The vanished edge still carries its note; dismissing names the edge and drops the note.
    expect(edit.mock.calls[0]![2]).toEqual([
      {
        op: "dismissEdge",
        edge: { from: entryKey, to: "tag:go", kind: "tag", reason: "", label: "Keep this link" },
      },
    ]);
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: "Shared tag: Hello world to go" })).toBeNull(),
    );
  });

  it("adds a saved, note, entry and url node by search", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const note = await bridge.createNote({ title: "Research notes" });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    const openLibrary = async () => {
      await openAdd(user);
      const dialog = await screen.findByRole("dialog");
      await user.click(within(dialog).getByRole("radio", { name: "From Library or site" }));
      return dialog;
    };

    await user.click(within(await openLibrary()).getByRole("button", { name: /Research notes/ }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toEqual([
      {
        op: "addNode",
        node: {
          key: `note:${note.id}`,
          type: "note",
          title: "Research notes",
          note: "",
          color: "",
          url: "",
        },
      },
    ]);

    await user.click(within(await openLibrary()).getByRole("button", { name: /A post/ }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(2));
    expect(edit.mock.calls[1]![2]).toEqual([
      {
        op: "addNode",
        node: {
          key: "saved:s1",
          type: "saved",
          title: "A post",
          note: "",
          color: "",
          url: "https://a.example/post",
        },
      },
    ]);

    await user.click(within(await openLibrary()).getByRole("button", { name: /Older/ }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(3));
    expect(edit.mock.calls[2]![2]).toEqual([
      {
        op: "addNode",
        node: {
          key: olderKey,
          type: "entry",
          title: "Older",
          note: "",
          color: "",
          url: "",
        },
      },
    ]);

    const dialog = await openLibrary();
    await user.type(
      within(dialog).getByRole("textbox", { name: "Web address" }),
      "HTTPS://Example.com/post/#top",
    );
    await user.click(within(dialog).getByRole("button", { name: "Add link" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(4));
    expect(edit.mock.calls[3]![2]).toEqual([
      {
        op: "addNode",
        node: {
          key: "url:https://example.com/post",
          type: "url",
          title: "https://example.com/post",
          note: "",
          color: "",
          url: "https://example.com/post",
        },
      },
    ]);
  });

  it("refuses a web address that is not http or https, without an edit", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await openAdd(user);
    const dialog = await screen.findByRole("dialog");
    await user.click(within(dialog).getByRole("radio", { name: "From Library or site" }));
    await user.type(
      within(dialog).getByRole("textbox", { name: "Web address" }),
      "javascript:alert(1)",
    );
    await user.click(within(dialog).getByRole("button", { name: "Add link" }));
    expect(await within(dialog).findByText(/starts with http/)).toBeTruthy();
    expect(edit).not.toHaveBeenCalled();
  });

  it("re-links a missing entry node", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const gone = "entry:site1:content/posts/gone.md";
    await bridge.editMap(map.id, map.revision, [
      {
        op: "addNode",
        node: { key: gone, type: "entry", title: "Gone", note: "", color: "", url: "" },
      },
    ]);
    const real = bridge.refreshMap.bind(bridge);
    vi.spyOn(bridge, "refreshMap").mockImplementation(async (id) => {
      const v: MapView = await real(id);
      return {
        ...v,
        graph: {
          ...v.graph,
          nodes: v.graph.nodes.map((n) => (n.key === gone ? { ...n, missing: true } : n)),
        },
      };
    });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Entry: Gone, missing" }));
    await user.click(screen.getByRole("button", { name: "Re-link…" }));
    const dialog = await screen.findByRole("dialog");
    await user.click(within(dialog).getByRole("button", { name: /Older/ }));

    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    // The node takes the new entry's title in the same edit, so it does not keep the old one.
    expect(edit.mock.calls[0]![2]).toEqual([
      { op: "relinkNode", key: gone, newKey: olderKey },
      {
        op: "updateNode",
        key: olderKey,
        node: { key: olderKey, type: "entry", title: "Older", note: "", color: "", url: "" },
      },
    ]);
    expect(await screen.findByRole("button", { name: "Entry: Older" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Gone/ })).toBeNull();
  });

  it("edits and removes a manual node; a discovered node has no remove", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const edit = vi.spyOn(bridge, "editMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Note: Ideas" }));
    expect(screen.queryByRole("button", { name: "Remove node" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Edit" })).toBeNull();
    expect(screen.getByText(/change the scope to remove it/)).toBeTruthy();

    await openAdd(user);
    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByRole("textbox", { name: "Title" }), "Draft");
    await user.click(within(dialog).getByRole("button", { name: "Add planned idea" }));
    await user.click(await screen.findByRole("button", { name: "Plan: Draft" }, { timeout: 4000 }));

    await user.click(screen.getByRole("button", { name: "Edit" }));
    await user.clear(screen.getByRole("textbox", { name: "Title" }));
    await user.type(screen.getByRole("textbox", { name: "Title" }), "Final");
    await user.type(screen.getByRole("textbox", { name: "Colour" }), "#2f6fdd");
    await user.click(screen.getByRole("button", { name: "Save changes" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(2));
    const plan = (await bridge.getMap(map.id)).graph.nodes.find((n) => n.type === "plan")!;
    expect(edit.mock.calls[1]![2]).toEqual([
      {
        op: "updateNode",
        key: plan.key,
        node: { key: plan.key, type: "plan", title: "Final", note: "", color: "#2f6fdd", url: "" },
      },
    ]);

    await user.click(await screen.findByRole("button", { name: "Plan: Final" }));
    await user.click(screen.getByRole("button", { name: "Remove node" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(3));
    expect(edit.mock.calls[2]![2]).toEqual([{ op: "removeNode", key: plan.key }]);
    await waitFor(() => expect(screen.queryByRole("button", { name: "Plan: Final" })).toBeNull());
  });

  it("stale revision shows a reload notice and keeps the buffer; reload re-applies the layout", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const { container } = renderEditor(bridge, map.id);
    const node = await screen.findByRole("button", { name: "Note: Ideas" });
    const before = placed(node);
    const zoom = zoomOf(container);
    // Another writer changes the map after it was opened.
    const external = await bridge.saveMapLayout(map.id, map.revision, {
      version: 1,
      positions: {},
      view: { x: 5, y: 5, zoom: 1 },
    });
    const save = vi.spyOn(bridge, "saveMapLayout");

    vi.useFakeTimers();
    try {
      dragNode(node, 60, 30);
      await act(() => vi.advanceTimersByTimeAsync(800));
    } finally {
      vi.useRealTimers();
    }
    expect(await screen.findByText(/changed elsewhere/)).toBeTruthy();
    expect(placed(screen.getByRole("button", { name: "Note: Ideas" })).x).toBeCloseTo(
      before.x + 60 / zoom,
    );

    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Reload" }));
    await waitFor(() => expect(save).toHaveBeenCalledTimes(2));
    // The retry carries the revision the other writer left, which reload fetched.
    expect(save.mock.calls[1]![1]).toBe(external.revision);
    expect(save.mock.calls[1]![2].positions["note:n1"]!.x).toBeCloseTo(before.x + 60 / zoom);
    await waitFor(() => expect(screen.queryByText(/changed elsewhere/)).toBeNull());
  });

  it("unsaved layout buffer reports dirty to the guard and clears after save", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    renderEditor(bridge, map.id);
    const node = await screen.findByRole("button", { name: "Note: Ideas" });
    expect(screen.getByLabelText("dirty status").textContent).toBe("clean");
    vi.useFakeTimers();
    try {
      dragNode(node, 40, 0);
      expect(screen.getByLabelText("dirty status").textContent).toBe("dirty");
      await act(() => vi.advanceTimersByTimeAsync(800));
    } finally {
      vi.useRealTimers();
    }
    await waitFor(() => expect(screen.getByLabelText("dirty status").textContent).toBe("clean"));
  });

  it("leaving with an unsaved layout offers Save draft, which saves it before going on", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const save = vi.spyOn(bridge, "saveMapLayout");
    const user = userEvent.setup();
    const { go } = renderEditor(bridge, map.id);
    dragNode(await screen.findByRole("button", { name: "Note: Ideas" }), 40, 0);
    await user.click(screen.getByRole("button", { name: "Leave" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(dialog.textContent).toContain("Garden");
    await user.click(within(dialog).getByRole("button", { name: "Save draft" }));
    await waitFor(() => expect(go).toHaveBeenCalledTimes(1));
    expect(save).toHaveBeenCalledTimes(1);
    expect(save.mock.calls[0]![1]).toBe(map.revision);
  });

  it("keeps a stored position for a node the graph does not show when another node is dragged", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    // A node out of scope keeps its place in the stored layout.
    await bridge.saveMapLayout(map.id, map.revision, {
      version: 1,
      positions: { "plan:gone": { x: 5, y: 6 } },
      view: { x: 0, y: 0, zoom: 0 },
    });
    const { container } = renderEditor(bridge, map.id);
    const node = await screen.findByRole("button", { name: "Note: Ideas" });
    const zoom = zoomOf(container);
    const before = placed(node);
    vi.useFakeTimers();
    try {
      dragNode(node, 60, 30);
      await act(() => vi.advanceTimersByTimeAsync(800));
    } finally {
      vi.useRealTimers();
    }
    await waitFor(() =>
      expect(
        (bridge as ReturnType<typeof createFakeBridge>).maps.storedLayout(map.id).positions[
          "note:n1"
        ],
      ).toBeDefined(),
    );
    const stored = (bridge as ReturnType<typeof createFakeBridge>).maps.storedLayout(map.id);
    expect(stored.positions["plan:gone"]).toEqual({ x: 5, y: 6 });
    expect(stored.positions["note:n1"]!.x).toBeCloseTo(before.x + 60 / zoom);
  });

  it("adding a node pins only the new node, not the other unplaced nodes", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const save = vi.spyOn(bridge, "saveMapLayout");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await openAdd(user);
    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByRole("textbox", { name: "Title" }), "Launch");
    await user.click(within(dialog).getByRole("button", { name: "Add planned idea" }));
    await screen.findByRole("button", { name: "Plan: Launch" }, { timeout: 4000 });
    await waitFor(() => expect(save).toHaveBeenCalled(), { timeout: 3000 });
    const planKey = (await bridge.getMap(map.id)).graph.nodes.find((n) => n.type === "plan")!.key;
    expect(Object.keys(save.mock.calls.at(-1)![2].positions)).toEqual([planKey]);
  });

  it("selecting an edge or the background ends a connection in progress", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes: [...nodes, tagNode], edges: [tagEdge] });
    const user = userEvent.setup();
    const { container } = renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Entry: Hello world" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    expect(screen.getByText("Connecting from Hello world")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Shared tag: Hello world to go" }));
    expect(screen.queryByText("Connecting from Hello world")).toBeNull();

    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    fireEvent.click(container.querySelector("[data-bg]")!);
    expect(screen.queryByText("Connecting from Hello world")).toBeNull();
  });

  it("shows the core's refusal of a duplicate connection in the banner", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    const connect = async () => {
      await user.click(await screen.findByRole("button", { name: "Entry: Hello world" }));
      await user.click(screen.getByRole("button", { name: "Connect to…" }));
      await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    };
    await connect();
    await screen.findByRole("button", { name: "Drawn by you: Hello world to Ideas" });
    await connect();
    expect(await screen.findByText(/already on the map/)).toBeTruthy();
  });

  it("shows the core's refusal of a connection to a node that is not on the map", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    vi.spyOn(bridge, "editMap").mockRejectedValueOnce(
      new Error('map edit is invalid: node "plan:gone" is not on the map'),
    );
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    await user.click(await screen.findByRole("button", { name: "Entry: Hello world" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    expect(await screen.findByText(/is not on the map/)).toBeTruthy();
    // The connection is still being picked: the author can choose another node.
    expect(screen.getByText("Connecting from Hello world")).toBeTruthy();
  });

  it("retry after a failed layout save saves the layout again, without refreshing the map", async () => {
    const bridge = createFakeBridge(seed);
    const map = await makeMap(bridge, { nodes, edges: [] });
    const save = vi.spyOn(bridge, "saveMapLayout").mockRejectedValueOnce(new Error("disk full"));
    const refresh = vi.spyOn(bridge, "refreshMap");
    const user = userEvent.setup();
    renderEditor(bridge, map.id);
    const node = await screen.findByRole("button", { name: "Note: Ideas" });
    const refreshesBefore = refresh.mock.calls.length;
    dragNode(node, 40, 0);
    expect(await screen.findByText("disk full", undefined, { timeout: 3000 })).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Retry" }));
    await waitFor(() => expect(save).toHaveBeenCalledTimes(2), { timeout: 3000 });
    expect(refresh.mock.calls.length).toBe(refreshesBefore);
    expect(save.mock.calls[1]![2].positions["note:n1"]).toBeDefined();
    await waitFor(() => expect(screen.queryByText("disk full")).toBeNull());
  });
});
