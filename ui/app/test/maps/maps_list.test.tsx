import { describe, expect, it, vi } from "vitest";
import { useEffect, useState } from "react";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { Bridge } from "@omasiv/bridge";
import { LibraryWorkspace } from "../../src/library/LibraryWorkspace";
import { MapsScreen } from "../../src/maps";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };

/** The Library's Maps section, as the route draws it: the tabs and the maps list. */
function MapsPage({ bridge, onOpen }: { bridge: Bridge; onOpen(id: string): void }) {
  const [sites, setSites] = useState<Awaited<ReturnType<Bridge["listSites"]>>>([]);
  const [creating, setCreating] = useState(false);
  useEffect(() => {
    void bridge.listSites().then(setSites);
  }, [bridge]);
  return (
    <LibraryWorkspace bridge={bridge} accounts={[]} tab="maps" onNavigate={() => {}}>
      <MapsScreen
        bridge={bridge}
        sites={sites}
        creating={creating}
        onCreating={setCreating}
        onOpen={onOpen}
      />
    </LibraryWorkspace>
  );
}

describe("Library maps", () => {
  it("lists maps and diagnostics", async () => {
    const bridge = createFakeBridge(seed);
    await bridge.createMap({
      title: "Garden notes",
      purpose: "",
      scope: { sites: [], library: { notes: true, saved: false }, tags: [], seeds: [] },
    });
    const real = bridge.listMaps.bind(bridge);
    vi.spyOn(bridge, "listMaps").mockImplementation(async () => ({
      ...(await real()),
      diagnostics: [{ path: "maps/broken", message: "layout.yml is not valid YAML" }],
    }));
    renderScreen(<MapsPage bridge={bridge} onOpen={() => {}} />);
    const list = await screen.findByRole("list", { name: "Maps" });
    expect(within(list).getByText("Garden notes")).toBeTruthy();
    expect(within(list).getByText(/^0 nodes/)).toBeTruthy();
    const problem = screen.getByRole("alert");
    expect(within(problem).getByText("maps/broken")).toBeTruthy();
    expect(problem.textContent).toContain("layout.yml is not valid YAML");
  });

  it("creates a map with a chosen scope and opens it", async () => {
    const bridge = createFakeBridge(seed);
    const [site] = await bridge.listSites();
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<MapsPage bridge={bridge} onOpen={onOpen} />);
    await user.click(await screen.findByRole("button", { name: "New map" }));
    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByRole("textbox", { name: "Title" }), "Garden");
    await user.click(within(dialog).getByRole("checkbox", { name: site!.name }));
    await user.click(within(dialog).getByRole("checkbox", { name: "Notes" }));
    await user.click(within(dialog).getByRole("button", { name: "Create map" }));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith(expect.any(String)));
    const id = onOpen.mock.calls[0]![0] as string;
    expect(await bridge.getMap(id)).toMatchObject({
      title: "Garden",
      scope: {
        sites: [{ siteId: site!.id, collections: [] }],
        library: { notes: true, saved: false },
      },
    });
  });

  it("scopes a map to a picked collection", async () => {
    const bridge = createFakeBridge(seed);
    const [site] = await bridge.listSites();
    const collection = (await bridge.getSchema(site!.id)).collections[0]!;
    const createMap = vi.spyOn(bridge, "createMap");
    const user = userEvent.setup();
    renderScreen(<MapsPage bridge={bridge} onOpen={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "New map" }));
    const dialog = await screen.findByRole("dialog");
    await user.type(within(dialog).getByRole("textbox", { name: "Title" }), "Posts");
    await user.click(within(dialog).getByRole("checkbox", { name: site!.name }));
    await user.click(
      await within(dialog).findByRole("checkbox", { name: collection.label || collection.name }),
    );
    await user.click(within(dialog).getByRole("button", { name: "Create map" }));
    await waitFor(() => expect(createMap).toHaveBeenCalledOnce());
    expect(createMap.mock.calls[0]![0]).toMatchObject({
      scope: { sites: [{ siteId: site!.id, collections: [collection.name] }] },
    });
  });

  it("shows a no-library state", async () => {
    const bridge = createFakeBridge(sampleSeed());
    renderScreen(<MapsPage bridge={bridge} onOpen={() => {}} />);
    expect(await screen.findByRole("heading", { name: "Set up your library" })).toBeTruthy();
    expect(screen.queryByRole("list", { name: "Maps" })).toBeNull();
  });
});
