import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const entryKey = "entry:site1:content/posts/2024-01-05-hello-world.md";
const node = (key: string, type: MapNode["type"], title: string): MapNode => ({
  key,
  type,
  title,
  note: "",
  color: "",
  url: "",
});
const nodes: MapNode[] = [
  node(entryKey, "entry", "Hello world"),
  node("note:n1", "note", "Ideas"),
  node("tag:go", "tag", "go"),
];
const edges: MapEdge[] = [
  { from: entryKey, to: "tag:go", kind: "tag", reason: "Both tagged go", label: "" },
  { from: entryKey, to: "note:n1", kind: "link", reason: "Links to Ideas", label: "" },
];

async function open(bridge: Bridge, extra: MapNode[] = []) {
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
    nodes: [...nodes, ...extra],
    edges,
  });
  renderScreen(
    <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={map.id} onNavigate={vi.fn()} />,
  );
  await screen.findByRole("button", { name: "Entry: Hello world" });
  return map;
}

beforeEach(() => localStorage.clear());

describe("connecting from the panel", () => {
  it("filters targets by what is typed and Enter connects to the first match", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    const edit = vi.spyOn(bridge, "editMap");
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    const targets = screen.getByRole("list", { name: "Find a node to connect to" });
    expect(within(targets).getAllByRole("button")).toHaveLength(2);
    await user.type(screen.getByRole("textbox", { name: "Label (optional)" }), "see also");
    await user.type(
      screen.getByRole("textbox", { name: "Find a node to connect to" }),
      "hel{Enter}",
    );
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toMatchObject([
      { op: "addEdge", edge: { from: "note:n1", to: entryKey, kind: "manual" } },
      { op: "annotateEdge", text: "see also" },
    ]);
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
  });

  it("clicking a target in the list connects to it", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    const edit = vi.spyOn(bridge, "editMap");
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    await user.click(screen.getByRole("button", { name: "Connect to go" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toMatchObject([
      { op: "addEdge", edge: { from: "note:n1", to: "tag:go" } },
    ]);
  });

  it("Escape cancels, even from the filter field, and the canvas marks the targets", async () => {
    const user = userEvent.setup();
    const { container } = await (async () => {
      await open(createFakeBridge(seed));
      return { container: document.body };
    })();
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    expect(container.querySelectorAll(".pr-map-connect-target")).toHaveLength(2);
    expect(container.querySelectorAll(".pr-map-connect-from")).toHaveLength(1);
    await user.click(screen.getByRole("textbox", { name: "Find a node to connect to" }));
    await user.keyboard("{Escape}");
    await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
    expect(screen.queryByRole("heading", { name: /Connecting from/ })).toBeNull();
  });
});

describe("ending a connection", () => {
  it("Cancel and Escape both clear the label, so the next connection starts empty", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "Note: Ideas" }));
    for (const end of ["button", "escape"] as const) {
      await user.click(screen.getByRole("button", { name: "Connect to…" }));
      await user.type(screen.getByRole("textbox", { name: "Label (optional)" }), "stale text");
      if (end === "button")
        await user.click(screen.getByRole("button", { name: "Cancel connecting" }));
      else await user.keyboard("{Escape}");
      await waitFor(() => expect(screen.queryByRole("status")).toBeNull());
      await user.click(screen.getByRole("button", { name: "Connect to…" }));
      expect(
        (screen.getByRole("textbox", { name: "Label (optional)" }) as HTMLInputElement).value,
      ).toBe("");
      await user.click(screen.getByRole("button", { name: "Cancel connecting" }));
    }
  });

  it("names the source by its readable label, not a raw title", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed), [
      node("entry:site1:content/posts/2024-02-01-slow-garden.md", "entry", "2024-02-01"),
    ]);
    await user.click(screen.getByRole("button", { name: "Entry: 2024-02-01" }));
    await user.click(screen.getByRole("button", { name: "Connect to…" }));
    expect(
      await screen.findByRole("heading", { name: "Connecting from slow garden" }),
    ).toBeTruthy();
  });
});

describe("map node inspector", () => {
  it("shows the node's source, a status line, actions and its connections by kind", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));
    const panel = screen.getByRole("complementary", { name: "Selected" });
    expect(within(panel).getByRole("heading", { name: "Hello world" })).toBeTruthy();
    expect(within(panel).getByText("site1")).toBeTruthy();
    expect(within(panel).getByText("content/posts/2024-01-05-hello-world.md")).toBeTruthy();
    expect(within(panel).getByText("Found by discovery")).toBeTruthy();
    for (const name of ["Connect to…", "Focus"]) {
      expect(within(panel).getByRole("button", { name })).toBeTruthy();
    }
    expect(within(panel).queryByRole("button", { name: "Edit" })).toBeNull();
    expect(within(panel).getByRole("button", { name: "Edit scope" })).toBeTruthy();
    const link = within(panel).getByRole("region", { name: "Link" });
    expect(within(link).getByRole("button", { name: "To Ideas" })).toBeTruthy();
    expect(within(link).getByText("Links to Ideas")).toBeTruthy();
    const tag = within(panel).getByRole("region", { name: "Shared tag" });
    expect(within(tag).getByText("Both tagged go")).toBeTruthy();
  });

  it("a connection row selects the node at the other end", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));
    await user.click(await screen.findByRole("button", { name: "To Ideas" }));
    expect(await screen.findByRole("heading", { name: "Ideas" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "From Hello world" })).toBeTruthy();
  });

  it("a connection's menu hides it, or opens it to add a note", async () => {
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    await open(bridge);
    const edit = vi.spyOn(bridge, "editMap");
    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));
    await user.click(screen.getByRole("button", { name: "Actions for the connection to Ideas" }));
    await user.click(await screen.findByRole("menuitem", { name: "Add note" }));
    expect(await screen.findByRole("textbox", { name: "Connection note" })).toBeTruthy();
    expect(screen.getByText("Why this connection exists")).toBeTruthy();
    expect(screen.getByText("Links to Ideas")).toBeTruthy();

    await user.click(screen.getByRole("button", { name: "Entry: Hello world" }));
    await user.click(screen.getByRole("button", { name: "Actions for the connection to go" }));
    await user.click(await screen.findByRole("menuitem", { name: "Hide this connection" }));
    await waitFor(() => expect(edit).toHaveBeenCalledTimes(1));
    expect(edit.mock.calls[0]![2]).toMatchObject([{ op: "excludeEdge", edge: { to: "tag:go" } }]);
  });
});
