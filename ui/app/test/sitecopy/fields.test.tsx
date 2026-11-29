import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { SiteCopyDialog } from "../../src/sitecopy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("site copy field review", () => {
  it("shows reviewed mapped values and recalculates the destination path from the chosen slug", async () => {
    const seed = sampleSeed();
    seed.sites = [...seed.sites!, { ...seed.sites![0], id: "site2", name: "Other" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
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
    expect(await within(dialog).findByText("Draft path:")).toBeTruthy();
    expect(within(dialog).getByRole("textbox", { name: "Title" })).toBeTruthy();
    const slug = within(dialog).getByLabelText("Destination slug");
    await user.clear(slug);
    await user.type(slug, "independent-copy");
    expect(await within(dialog).findByText("content/posts/independent-copy.md")).toBeTruthy();
  });
});
