import { expect, it, vi } from "vitest";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MapsNav } from "../../src/maps/MapsNav";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };
const scope = { sites: [], library: { notes: true, saved: false }, tags: [], seeds: [] };

it("lists the maps, marks the open one, opens one on press and starts a new map", async () => {
  const bridge = createFakeBridge(seed);
  const garden = await bridge.createMap({ title: "Garden", purpose: "", scope });
  await bridge.createMap({ title: "Travel", purpose: "", scope });
  const onGo = vi.fn();
  const user = userEvent.setup();
  renderScreen(<MapsNav bridge={bridge} mapId={garden.id} onGo={onGo} compact={false} />);

  const open = await screen.findByRole("button", { name: "Garden" });
  expect(open.getAttribute("aria-current")).toBe("page");
  expect(screen.getByRole("button", { name: "Travel" }).getAttribute("aria-current")).toBeNull();

  await user.click(screen.getByRole("button", { name: "Travel" }));
  expect(onGo).toHaveBeenCalledWith(
    expect.objectContaining({ kind: "library-map", mapId: expect.any(String) }),
  );
  await user.click(screen.getByRole("button", { name: "New map" }));
  expect(onGo).toHaveBeenLastCalledWith({ kind: "library-maps", create: true });
});

it("says when there are no maps yet", async () => {
  renderScreen(<MapsNav bridge={createFakeBridge(seed)} onGo={() => {}} compact={false} />);
  expect(await screen.findByText("No maps yet")).toBeTruthy();
});
