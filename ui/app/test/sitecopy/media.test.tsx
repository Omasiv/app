import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import type { SiteCopyPlan } from "@pressroom/bridge";
import { SiteCopyDialog } from "../../src/sitecopy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("site copy media review", () => {
  it("keeps explicit field values when opening destination media settings", async () => {
    const seed = sampleSeed();
    seed.sites = [...seed.sites!, { ...seed.sites![0], id: "site2", name: "Other" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
    const originalPrepare = bridge.prepareSiteCopy.bind(bridge);
    vi.spyOn(bridge, "prepareSiteCopy").mockImplementation(async (request) => {
      const plan = await originalPrepare(request);
      return {
        ...plan,
        mediaGroups: [{ id: "hero", sourceStorage: "repo", eligibleTargets: [] }],
      } as SiteCopyPlan;
    });
    const onConfigureMedia = vi.fn();
    const sourceEntry = await bridge.getEntry("site1", {
      collection: "posts",
      path: "content/posts/hello.md",
    });
    renderScreen(
      <SiteCopyDialog
        bridge={bridge}
        sourceSiteId="site1"
        sourceEntry={sourceEntry}
        collections={[]}
        sites={seed.sites!}
        onClose={() => {}}
        onCreated={() => {}}
        onConfigureMedia={onConfigureMedia}
        onAddSite={() => {}}
      />,
    );
    const user = userEvent.setup();
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Site" }), "site2");
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Collection" }), "posts");
    const title = await within(dialog).findByRole("textbox", { name: "Title" });
    await user.clear(title);
    await user.type(title, "An explicit title");
    await within(dialog).findByDisplayValue("An explicit title");
    await user.click(await within(dialog).findByRole("button", { name: /configure media/i }));
    expect(onConfigureMedia).toHaveBeenCalledWith(
      "site2",
      "posts",
      expect.objectContaining({ fields: expect.objectContaining({ title: "An explicit title" }) }),
    );
  });

  it("retains field overrides when binding storage refreshes the plan", async () => {
    const seed = sampleSeed();
    seed.sites = [...seed.sites!, { ...seed.sites![0], id: "site2", name: "Other" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    seed.schemas!.site2.media = [
      {
        name: "objects",
        input: "",
        output: "https://cdn.example",
        storage: "s3",
        s3: {
          bucket: "pressroom",
          publicUrl: "https://cdn.example",
          endpoint: "https://objects.example",
        },
      },
    ];
    seed.storage = [
      {
        id: "storage1",
        label: "Images",
        kind: "s3",
        endpoint: "https://objects.example",
        accessKeyHint: "1234",
        createdAt: "2026-11-29T00:00:00Z",
      },
    ];
    const bridge = createFakeBridge(seed);
    const originalPrepare = bridge.prepareSiteCopy.bind(bridge);
    vi.spyOn(bridge, "prepareSiteCopy").mockImplementation(async (request) => {
      const plan = await originalPrepare(request);
      const targets = await bridge.mediaStatus("site2");
      return {
        ...plan,
        mediaGroups: [
          {
            id: "hero",
            sourceStorage: "s3",
            sourceTarget: "source objects",
            eligibleTargets: targets,
          },
        ],
      } as SiteCopyPlan;
    });
    const sourceEntry = await bridge.getEntry("site1", {
      collection: "posts",
      path: "content/posts/hello.md",
    });
    renderScreen(
      <SiteCopyDialog
        bridge={bridge}
        sourceSiteId="site1"
        sourceEntry={sourceEntry}
        collections={[]}
        sites={seed.sites!}
        onClose={() => {}}
        onCreated={() => {}}
        onConfigureMedia={() => {}}
        onAddSite={() => {}}
      />,
    );
    const user = userEvent.setup();
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Site" }), "site2");
    await user.selectOptions(within(dialog).getByRole("combobox", { name: "Collection" }), "posts");
    const title = await within(dialog).findByRole("textbox", { name: "Title" });
    await user.clear(title);
    await user.type(title, "Bound title");
    await within(dialog).findByDisplayValue("Bound title");
    await user.selectOptions(
      within(dialog).getByRole("combobox", { name: "hero handling" }),
      "copy",
    );
    await user.selectOptions(
      within(dialog).getByRole("combobox", { name: "hero destination" }),
      "objects",
    );
    await user.click(
      await within(dialog).findByRole("button", { name: /choose storage account/i }),
    );
    const binding = await screen.findByRole("dialog", { name: /Which object storage account/ });
    await user.selectOptions(
      within(binding).getByRole("combobox", { name: "Storage" }),
      "storage1",
    );
    await user.click(within(binding).getByRole("button", { name: "Use this storage" }));
    expect(await within(dialog).findByDisplayValue("Bound title")).toBeTruthy();
  });
});
