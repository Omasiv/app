import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };

const many = (n: number): MapNode[] =>
  Array.from({ length: n }, (_, i) => ({
    key: `note:n${i}`,
    type: i % 5 === 0 ? "plan" : "note",
    title: `Note ${i}`,
    note: "",
    color: "",
    url: "",
  })) as MapNode[];

async function open(bridge: Bridge, count: number) {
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
    nodes: many(count),
    edges: [],
  });
  const utils = renderScreen(
    <MapScreen bridge={bridge} sites={seed.sites ?? []} mapId={map.id} onNavigate={vi.fn()} />,
  );
  await screen.findByRole("button", { name: "Note: Note 1" });
  return utils;
}

beforeEach(() => localStorage.clear());

describe("map minimap", () => {
  it("shows by default only for a big map, with a dot per node coloured by kind", async () => {
    const { container, unmount } = await open(createFakeBridge(seed), 65);
    expect(screen.getByRole("group", { name: "Minimap" })).toBeTruthy();
    expect(container.querySelectorAll("[data-mini-dot]")).toHaveLength(65);
    expect(container.querySelectorAll('[data-mini-dot="plan"]')).toHaveLength(13);
    unmount();
    await open(createFakeBridge(seed), 8);
    expect(screen.queryByRole("group", { name: "Minimap" })).toBeNull();
  });

  it("hides from its button and the choice is kept; the display setting brings it back", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed), 65);
    await user.click(screen.getByRole("button", { name: "Hide minimap" }));
    expect(screen.queryByRole("group", { name: "Minimap" })).toBeNull();
    expect(JSON.parse(localStorage.getItem("pr-map-display-v2")!).minimap).toBe("off");
    await user.click(screen.getByRole("button", { name: "Display settings" }));
    await user.click(await screen.findByRole("switch", { name: "Show minimap" }));
    expect(screen.getByRole("group", { name: "Minimap" })).toBeTruthy();
  });

  it("pans the canvas when clicked", async () => {
    const { container } = await open(createFakeBridge(seed), 65);
    const g = () => container.querySelector("svg.pr-map-canvas > g")!.getAttribute("transform");
    const before = g();
    const mini = screen.getByRole("group", { name: "Minimap" }).querySelector("svg")!;
    fireEvent.pointerDown(mini, { clientX: 20, clientY: 10, pointerId: 1 });
    await waitFor(() => expect(g()).not.toBe(before));
  });
});
