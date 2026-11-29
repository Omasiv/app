import { describe, expect, it, vi } from "vitest";
import { pickSite, pickCollection, toDestination } from "./steps";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SiteCopyDialog } from "../../src/sitecopy";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

describe("site copy navigation", () => {
  it("keeps the final review reachable and preserves field edits between steps", async () => {
    const seed = sampleSeed();
    seed.sites = [
      ...(seed.sites ?? []),
      { ...seed.sites![0], id: "site2", name: "Other site" },
      { ...seed.sites![0], id: "site3", name: "Third site" },
    ];
    seed.schemas = {
      ...seed.schemas,
      site2: structuredClone(seed.schemas!.site1),
      site3: structuredClone(seed.schemas!.site1),
    };
    const bridge = createFakeBridge(seed);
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
        onClose={() => {}}
        onCreated={() => {}}
        onConfigureMedia={() => {}}
        onAddSite={() => {}}
      />,
    );
    const user = userEvent.setup();
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    expect(
      within(dialog).getByRole("heading", { name: "Where should this copy go?" }),
    ).toBeTruthy();
    expect(within(dialog).queryByLabelText("Destination slug")).toBeNull();
    expect(within(dialog).getByRole("button", { name: "Next" })).toHaveProperty("disabled", true);

    await pickSite(user, dialog, "site2");
    await pickCollection(user, dialog, "posts");
    await waitFor(() =>
      expect(within(dialog).getByRole("button", { name: "Next" })).toHaveProperty(
        "disabled",
        false,
      ),
    );
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
    expect(within(dialog).getByRole("heading", { name: "Review the fields" })).toBeTruthy();

    const slug = within(dialog).getByLabelText("Destination slug");
    await user.clear(slug);
    await user.type(slug, "preserved-copy");
    const title = within(dialog).getByRole("textbox", { name: "Title" });
    await user.clear(title);
    await user.type(title, "Preserved title");
    await waitFor(() =>
      expect(within(dialog).getByRole("button", { name: "Next" })).toHaveProperty(
        "disabled",
        false,
      ),
    );
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
    expect(within(dialog).getByRole("heading", { name: "Media and final review" })).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: "Create draft" })).toHaveProperty(
      "disabled",
      false,
    );

    await user.click(within(dialog).getByRole("button", { name: "Back" }));
    expect(within(dialog).getByLabelText("Destination slug")).toHaveProperty(
      "value",
      "preserved-copy",
    );
    expect(within(dialog).getByRole("textbox", { name: "Title" })).toHaveProperty(
      "value",
      "Preserved title",
    );
    await toDestination(user, dialog);
    await pickSite(user, dialog, "site3");
    await pickCollection(user, dialog, "posts");
    await waitFor(() =>
      expect(within(dialog).getByRole("button", { name: "Next" })).toHaveProperty(
        "disabled",
        false,
      ),
    );
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
    expect(within(dialog).getByLabelText("Destination slug")).toHaveProperty("value", "hello");
  });

  it("allows review with a media blocker while keeping Create draft disabled", async () => {
    const seed = sampleSeed();
    seed.sites = [...(seed.sites ?? []), { ...seed.sites![0], id: "site2", name: "Other site" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
    const review = bridge.reviewSiteCopy.bind(bridge);
    vi.spyOn(bridge, "reviewSiteCopy").mockImplementation(async (request) => ({
      ...(await review(request)),
      canCreate: false,
      diagnostics: [
        {
          id: "media-target",
          code: "media-target",
          severity: "blocker",
          message: "Configure a destination media target.",
        },
      ],
    }));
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
        onClose={() => {}}
        onCreated={() => {}}
        onConfigureMedia={() => {}}
        onAddSite={() => {}}
      />,
    );
    const user = userEvent.setup();
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    await pickSite(user, dialog, "site2");
    await pickCollection(user, dialog, "posts");
    await waitFor(() =>
      expect(within(dialog).getByRole("button", { name: "Next" })).toHaveProperty(
        "disabled",
        false,
      ),
    );
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
    await user.click(within(dialog).getByRole("button", { name: "Next" }));
    expect(within(dialog).getByRole("heading", { name: "Media and final review" })).toBeTruthy();
    expect(within(dialog).getByText("Configure a destination media target.")).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: "Create draft" })).toHaveProperty(
      "disabled",
      true,
    );
  });

  it("returns a settings flow to Media & review after re-preparing", async () => {
    const seed = sampleSeed();
    seed.sites = [...(seed.sites ?? []), { ...seed.sites![0], id: "site2", name: "Other site" }];
    seed.schemas = { ...seed.schemas, site2: structuredClone(seed.schemas!.site1) };
    const bridge = createFakeBridge(seed);
    const source = await bridge.getEntry("site1", {
      collection: "posts",
      path: "content/posts/hello.md",
    });
    const onPrepared = vi.fn();
    renderScreen(
      <SiteCopyDialog
        bridge={bridge}
        sourceSiteId="site1"
        sourceEntry={source}
        collections={[]}
        sites={seed.sites!}
        initialDestination={{ siteId: "site2", collection: "posts" }}
        onPrepared={onPrepared}
        onClose={() => {}}
        onCreated={() => {}}
        onConfigureMedia={() => {}}
        onAddSite={() => {}}
      />,
    );
    const dialog = await screen.findByRole("dialog", { name: "Copy to another site" });
    expect(
      await within(dialog).findByRole("heading", { name: "Media and final review" }),
    ).toBeTruthy();
    expect(onPrepared).toHaveBeenCalledOnce();
    await waitFor(() =>
      expect(within(dialog).getByRole("button", { name: "Create draft" })).toHaveProperty(
        "disabled",
        false,
      ),
    );
    expect(within(dialog).getByRole("button", { name: "Create draft" })).toHaveProperty(
      "disabled",
      false,
    );
    const preparations = bridge.calls.filter((call) => call.method === "prepareSiteCopy");
    expect(preparations.length).toBeGreaterThan(0);
    expect(
      preparations.map(
        (call) =>
          (call.args[0] as { destination: { siteId: string; collection: string } }).destination,
      ),
    ).toEqual(preparations.map(() => ({ siteId: "site2", collection: "posts" })));
  });
});
