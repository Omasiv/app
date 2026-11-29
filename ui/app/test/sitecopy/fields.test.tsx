import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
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

  it("retains an earlier field edit when a different field is edited next", async () => {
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
    const title = await within(dialog).findByRole("textbox", { name: "Title" });
    await user.clear(title);
    await user.type(title, "First edit");
    await screen.findByDisplayValue("First edit");
    const date = within(dialog).getByLabelText("date");
    await user.clear(date);
    await user.type(date, "2025-02-03");
    await screen.findByDisplayValue("2025-02-03");
    expect(title).toHaveProperty("value", "First edit");
    expect(within(dialog).getByDisplayValue("First edit")).toBeTruthy();
  });

  it("refreshes stale source preparation from the latest saved entry revision", async () => {
    const seed = sampleSeed();
    seed.sites = [...seed.sites!, { ...seed.sites![0], id: "site2", name: "Other" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
    const originalReview = bridge.reviewSiteCopy.bind(bridge);
    let reviewCalls = 0;
    vi.spyOn(bridge, "reviewSiteCopy").mockImplementation((request) => {
      reviewCalls++;
      if (reviewCalls === 2)
        return Promise.reject(new Error("source entry changed [conflict:stale]"));
      return originalReview(request);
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
    await within(dialog).findByText("Draft path:");
    const updated = await bridge.saveDraft("site1", {
      ref: sourceEntry.ref,
      base: sourceEntry.base,
      fields: { title: "Latest saved title" },
      body: "Latest saved body",
    });
    fireEvent.change(within(dialog).getByLabelText("Destination slug"), {
      target: { value: "stale-plan" },
    });
    await within(dialog).findByText(/source entry changed/i);
    await user.click(within(dialog).getByRole("button", { name: "Refresh from saved source" }));
    await within(dialog).findByDisplayValue("Latest saved title");
    await within(dialog).findByDisplayValue("Latest saved body");
    const requests = bridge.calls.filter((call) => call.method === "prepareSiteCopy");
    expect((requests.at(-1)!.args[0] as { source: { base: string } }).source.base).toBe(
      updated.draft.rev,
    );
  });
});
