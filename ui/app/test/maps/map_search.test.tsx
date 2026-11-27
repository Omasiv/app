import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge, MapEdge, MapNode } from "@pressroom/bridge";
import { MapScreen } from "../../src/maps/MapScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const nodes: MapNode[] = [
  { key: "note:n1", type: "note", title: "Ideas", note: "", color: "", url: "" },
  { key: "note:n2", type: "note", title: "Ideal garden", note: "", color: "", url: "" },
  { key: "note:n3", type: "note", title: "Shopping", note: "", color: "", url: "" },
];
const edges: MapEdge[] = [];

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
  return utils;
}

beforeEach(() => localStorage.clear());

describe("map search", () => {
  it("highlights matches, dims the rest, selects on Enter and clears on Escape", async () => {
    const user = userEvent.setup();
    const { container } = await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "Search map" }));
    const box = screen.getByRole("searchbox", { name: "Search nodes" });
    await user.type(box, "ide");
    expect(container.querySelectorAll("[data-type].pr-map-match")).toHaveLength(2);
    expect(screen.getByRole("button", { name: "Note: Shopping" }).getAttribute("class")).toContain(
      "pr-map-dim",
    );
    await user.keyboard("{Enter}");
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Note: Ideas" }).getAttribute("aria-pressed")).toBe(
        "true",
      ),
    );
    fireEvent.keyDown(box, { key: "Escape" });
    await waitFor(() => expect(container.querySelector(".pr-map-match")).toBeNull());
    expect(screen.queryByRole("searchbox")).toBeNull();
  });

  it("clicking a result selects it", async () => {
    const user = userEvent.setup();
    await open(createFakeBridge(seed));
    await user.click(screen.getByRole("button", { name: "Search map" }));
    await user.type(screen.getByRole("searchbox", { name: "Search nodes" }), "shop");
    const list = screen.getByRole("list", { name: "Matching nodes" });
    await user.click(list.querySelector("button")!);
    expect(
      screen.getByRole("button", { name: "Note: Shopping" }).getAttribute("aria-pressed"),
    ).toBe("true");
  });

  it("opens from the slash key", async () => {
    await open(createFakeBridge(seed));
    fireEvent.keyDown(document.body, { key: "/", code: "Slash" });
    expect(await screen.findByRole("searchbox", { name: "Search nodes" })).toBeTruthy();
  });
});
