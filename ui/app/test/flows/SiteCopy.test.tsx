import { describe, expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { EntryScreen } from "../../src/content/EntryScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { pick } from "../support/menu";

describe("independent site copy entry action", () => {
  it("saves dirty work and prepares from the exact returned draft revision", async () => {
    const seed = sampleSeed();
    seed.sites = [...seed.sites!, { ...seed.sites![0], id: "site2", name: "Other" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
    const user = userEvent.setup();
    renderScreen(
      <EntryScreen
        bridge={bridge}
        siteId="site1"
        collection={seed.schemas!.site1.collections[0]}
        entryRef={{ collection: "posts", path: "content/posts/hello.md" }}
        onDirty={vi.fn()}
        onSaved={vi.fn()}
        sites={seed.sites}
        onAddSite={vi.fn()}
        onConfigureMedia={vi.fn()}
        onOpenSiteEntry={vi.fn()}
      />,
    );
    await user.type(await screen.findByLabelText(/^Title/), " updated");
    await pick(user, "More actions", /copy to another site/i);
    await user.click(await screen.findByRole("button", { name: "Save and continue" }));
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Site" }), "site2");
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Collection" }), "posts");
    await screen.findByText("Draft path:");
    const save = bridge.calls.find((c) => c.method === "saveDraft");
    const prepare = bridge.calls.find((c) => c.method === "prepareSiteCopy");
    expect(save).toBeTruthy();
    expect(prepare?.args[0]).toMatchObject({
      source: { entry: { path: "content/posts/hello.md" } },
    });
    const savedEntry = await bridge.getEntry("site1", {
      collection: "posts",
      path: "content/posts/hello.md",
    });
    const prepareRequest = prepare?.args[0] as { source: { base: string } };
    expect(prepareRequest.source.base).not.toBe("rev1");
    expect(prepareRequest.source.base).toBe(savedEntry.base);
    expect(
      bridge.calls.some(
        (c) =>
          c.method === "publish" ||
          c.method === "createCrosspost" ||
          c.method === "enqueueCrosspost",
      ),
    ).toBe(false);
  });
});
