import { describe, expect, it, vi } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { SiteSummary } from "@omasiv/bridge";
import { Collections } from "../../src/settings/Collections";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

async function open() {
  const b = createFakeBridge(sampleSeed());
  const site: SiteSummary = (await b.listSites())[0];
  const user = userEvent.setup();
  renderScreen(<Collections bridge={b} site={site} onChanged={() => {}} />);
  await user.click(await screen.findByRole("button", { name: /^edit posts/i }));
  return { user, b };
}

describe("collection page", () => {
  it("replaces the list with a page of three sections", async () => {
    await open();
    expect(await screen.findByRole("heading", { name: /^edit posts$/i })).toBeTruthy();
    for (const name of ["Details", "List page", "Fields"]) {
      expect(screen.getByRole("region", { name })).toBeTruthy();
    }
    expect(screen.queryByRole("button", { name: /^edit posts/i })).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("has a Collections back control that returns to the list", async () => {
    const { user } = await open();
    await user.click(
      within(screen.getByRole("banner")).getByRole("button", { name: "Collections" }),
    );
    expect(await screen.findByRole("button", { name: /^edit posts/i })).toBeTruthy();
  });

  it("reports a duplicate name, trimmed, and does not save", async () => {
    const { user } = await open();
    const name = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Name",
    });
    await user.clear(name);
    await user.type(name, "pages ");
    await user.click(within(screen.getByRole("banner")).getByRole("button", { name: "Done" }));
    expect(
      await screen.findByText("Another collection is already called pages. Names must be unique."),
    ).toBeTruthy();
    expect(screen.getByRole("heading", { name: /^edit/i })).toBeTruthy();
    expect(screen.queryByText("Collections saved on this device")).toBeNull();
  });

  it("saves on Done and returns to the list", async () => {
    const { user } = await open();
    const label = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Label",
    });
    await user.clear(label);
    await user.type(label, "Writing");
    await user.click(within(screen.getByRole("banner")).getByRole("button", { name: "Done" }));
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
    expect(await screen.findByRole("button", { name: /^edit posts/i })).toBeTruthy();
  });

  it("confirms Cancel with edits, focusing Keep editing", async () => {
    const { user } = await open();
    const label = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Label",
    });
    await user.clear(label);
    await user.type(label, "Writing");
    await user.click(within(screen.getByRole("banner")).getByRole("button", { name: "Cancel" }));
    const dlg = await screen.findByRole("alertdialog", { name: "Discard changes to Writing?" });
    const keep = within(dlg).getByRole("button", { name: "Keep editing" });
    expect(document.activeElement).toBe(keep);
    await user.click(within(dlg).getByRole("button", { name: "Discard" }));
    expect(await screen.findByRole("button", { name: /^edit posts/i })).toBeTruthy();
  });

  it("leaves the page and its edits alone on Escape", async () => {
    const { user } = await open();
    const label = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Label",
    });
    await user.clear(label);
    await user.type(label, "Writing");
    await user.keyboard("{Escape}");
    expect(screen.getByRole("heading", { name: /^edit/i })).toBeTruthy();
    expect(
      (
        within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
          name: "Label",
        }) as HTMLInputElement
      ).value,
    ).toBe("Writing");
  });

  it("ignores Cmd+S while the discard dialog is open", async () => {
    const { user, b } = await open();
    const save = vi.spyOn(b, "saveCollections");
    const label = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Label",
    });
    await user.clear(label);
    await user.type(label, "Writing");
    await user.click(within(screen.getByRole("banner")).getByRole("button", { name: "Cancel" }));
    await screen.findByRole("alertdialog", { name: "Discard changes to Writing?" });
    await user.keyboard("{Control>}s{/Control}");
    expect(save).not.toHaveBeenCalled();
  });

  it("runs Done on Cmd+S", async () => {
    const { user } = await open();
    const label = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Label",
    });
    await user.clear(label);
    await user.type(label, "Writing");
    await user.keyboard("{Control>}s{/Control}");
    expect(await screen.findByText("Collections saved on this device")).toBeTruthy();
  });
});

describe("links to a collection", () => {
  async function openLinked() {
    const seed = sampleSeed();
    const s = seed.schemas!.site1!;
    s.collections = [
      {
        name: "writing",
        label: "Writing",
        path: "content/writing",
        filename: "{slug}.md",
        format: "yaml-frontmatter",
        fields: [{ name: "title", type: "string" }],
      },
      {
        name: "projects",
        label: "Projects",
        path: "content/projects",
        filename: "{slug}.md",
        format: "yaml-frontmatter",
        fields: [{ name: "series", label: "Series", type: "relation", to: "writing" }],
      },
    ];
    const b = createFakeBridge(seed);
    const site: SiteSummary = (await b.listSites())[0];
    const user = userEvent.setup();
    renderScreen(<Collections bridge={b} site={site} onChanged={() => {}} />);
    return { user };
  }

  it("warns on rename and names the links", async () => {
    const { user } = await openLinked();
    await user.click(await screen.findByRole("button", { name: /^edit writing/i }));
    const name = within(screen.getByRole("region", { name: "Details" })).getByRole("textbox", {
      name: "Name",
    });
    await user.clear(name);
    await user.type(name, "articles");
    expect(await screen.findByText(/Projects → Series/)).toBeTruthy();
  });

  it("asks before removing and names the links", async () => {
    const { user } = await openLinked();
    await user.click(await screen.findByRole("button", { name: "Remove collection writing" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).getByText(/Projects → Series/)).toBeTruthy();
    const keep = within(dialog).getByRole("button", { name: "Keep it" });
    expect(document.activeElement).toBe(keep);
    expect(screen.getByRole("button", { name: "Remove collection writing" })).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: "Remove" }));
    expect(screen.queryByRole("button", { name: "Remove collection writing" })).toBeNull();
  });

  it("keeps the collection when Keep it is pressed", async () => {
    const { user } = await openLinked();
    await user.click(await screen.findByRole("button", { name: "Remove collection writing" }));
    const dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Keep it" }));
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(screen.getByRole("button", { name: "Remove collection writing" })).toBeTruthy();
    expect(screen.getByRole("button", { name: /^edit writing/i })).toBeTruthy();
  });

  it("keeps the collection when Escape closes the removal dialog", async () => {
    const { user } = await openLinked();
    await user.click(await screen.findByRole("button", { name: "Remove collection writing" }));
    await screen.findByRole("alertdialog");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("alertdialog")).toBeNull();
    expect(screen.getByRole("button", { name: "Remove collection writing" })).toBeTruthy();
    expect(screen.getByRole("button", { name: /^edit writing/i })).toBeTruthy();
  });
});
