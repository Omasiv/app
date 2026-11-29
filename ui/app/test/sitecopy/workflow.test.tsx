import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SiteCopyDialog } from "../../src/sitecopy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { toReview, pickSite, pickCollection } from "./steps";

describe("site copy review", () => {
  beforeEach(() => vi.restoreAllMocks());

  it("prepares and reviews without saving or uploading media", async () => {
    const seed = sampleSeed();
    seed.sites = [...(seed.sites ?? []), { ...seed.sites![0], id: "site2", name: "Other site" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
    const saves = vi.spyOn(bridge, "saveDraft");
    const adds = vi.spyOn(bridge, "addMedia");
    const uploads = vi.spyOn(bridge, "uploadMedia");
    const source = await bridge.getEntry("site1", {
      collection: "posts",
      path: "content/posts/hello.md",
    });
    renderScreen(
      <SiteCopyDialog
        bridge={bridge}
        sourceSiteId="site1"
        sourceEntry={source}
        collections={[]}
        sites={seed.sites!}
        onClose={vi.fn()}
        onCreated={vi.fn()}
        onConfigureMedia={vi.fn()}
        onAddSite={vi.fn()}
      />,
    );
    const user = userEvent.setup();
    const dlg = screen.getByRole("dialog", { name: "Copy to another site" });
    await pickSite(user, dlg, "site2");
    await pickCollection(user, dlg, "posts");
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    await toReview(user, dialog);
    await screen.findByText("Draft path:");
    await waitFor(() => expect(screen.getByRole("button", { name: "Create draft" })).toBeTruthy());
    expect(saves).not.toHaveBeenCalled();
    expect(adds).not.toHaveBeenCalled();
    expect(uploads).not.toHaveBeenCalled();
  });
});
