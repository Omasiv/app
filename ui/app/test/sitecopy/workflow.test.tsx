import { beforeEach, describe, expect, it, vi } from "vitest";
import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SiteCopyDialog } from "../../src/sitecopy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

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
    await user.selectOptions(screen.getByLabelText("Site"), "site2");
    await user.selectOptions(screen.getByLabelText("Collection"), "posts");
    await screen.findByText("Draft path:");
    await waitFor(() => expect(screen.getByRole("button", { name: "Create draft" })).toBeTruthy());
    expect(saves).not.toHaveBeenCalled();
    expect(adds).not.toHaveBeenCalled();
    expect(uploads).not.toHaveBeenCalled();
  });
});
