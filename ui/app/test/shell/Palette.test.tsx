import { renderApp } from "../support/renderApp";
import { describe, expect, it } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const openKeys = () => fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
const input = () => screen.getByRole("combobox", { name: "Search or run a command" });
const groups = () =>
  within(screen.getByRole("listbox", { name: "Results" }))
    .getAllByRole("group")
    .map((g) => g.getAttribute("aria-label"));

async function start() {
  const user = userEvent.setup();
  await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
  await screen.findByRole("button", { name: /Hello/ });
  return user;
}
async function openPalette() {
  openKeys();
  const d = await screen.findByRole("dialog", { name: "Command palette" });
  await waitFor(() => expect(document.activeElement).toBe(input()));
  return d;
}

describe("command palette in the app", () => {
  it("finds an entry by title and opens it", async () => {
    const user = await start();
    await openPalette();
    expect(input().parentElement?.textContent).toContain("octocat/site"); // scope chip
    await user.type(input(), "hel");
    const entries = await screen.findByRole("group", { name: "Entries" });
    const row = within(entries).getByRole("option", { name: /Hello/ });
    expect(within(row).getByText("Published")).toBeTruthy();
    await user.keyboard("{Enter}");
    expect(await screen.findByLabelText(/^Title/)).toBeTruthy();
  });

  it("goes to Drafts, lists sites with @ and actions with >", async () => {
    const user = await start();
    await openPalette();
    await user.type(input(), "drafts");
    await screen.findByRole("option", { name: /Drafts/ });
    await user.keyboard("{Enter}");
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(
      await within(screen.getByRole("banner")).findByRole("heading", { level: 1, name: /Drafts/ }),
    ).toBeTruthy();
    await openPalette();
    await user.type(input(), "@");
    await waitFor(() => expect(groups()).toEqual(["Sites"]));
    expect(screen.getByRole("option", { name: /octocat\/site/ })).toBeTruthy();
    await user.clear(input());
    await user.type(input(), ">");
    await waitFor(() => expect(groups()).toEqual(["Actions"]));
    expect(screen.getByRole("option", { name: /Back/ })).toBeTruthy();
  });
});

it("opens a global result using the destination site's schema", async () => {
  const seed = sampleSeed();
  const original = seed.sites![0];
  seed.sites!.push({
    ...original,
    id: "site2",
    name: "second/site",
    repoUrl: "https://github.com/second/site.git",
  });
  seed.schemas!.site2 = {
    ...seed.schemas!.site1,
    collections: [
      {
        name: "notes",
        label: "Notes",
        path: "content/notes",
        filename: "{slug}.md",
        format: "yaml-frontmatter",
        fields: [{ name: "title", label: "Title", type: "string" }],
      },
    ],
  };
  seed.entries!.site2 = {
    "content/notes/far.md": {
      ref: { collection: "notes", path: "content/notes/far.md" },
      slug: "far",
      fields: { title: "Faraway" },
      keys: ["title"],
      body: "Elsewhere",
      format: "yaml-frontmatter",
      source: "main",
      base: "rev1",
      readOnly: false,
    },
  };
  const user = userEvent.setup();
  await renderApp(<App bridge={createFakeBridge(seed)} />);
  await screen.findByRole("button", { name: /Hello/ });
  await openPalette();
  await user.type(input(), "Faraway");
  await screen.findByRole("option", { name: /Faraway/ });
  await user.keyboard("{Enter}");
  const title = await screen.findByLabelText(/^Title/);
  expect((title as HTMLInputElement).value).toBe("Faraway");
  expect(screen.getAllByRole("button", { name: /second\/site/ })[0]).toBeTruthy();
});

it("asks before leaving a dirty entry for a result on another site", async () => {
  const seed = sampleSeed();
  seed.sites!.push({
    ...seed.sites![0],
    id: "site2",
    name: "second/site",
    repoUrl: "https://github.com/second/site.git",
  });
  seed.schemas!.site2 = {
    ...seed.schemas!.site1,
    collections: [
      {
        name: "notes",
        path: "content/notes",
        filename: "{slug}.md",
        format: "yaml-frontmatter",
        fields: [{ name: "title", label: "Title", type: "string" }],
      },
    ],
  };
  seed.entries!.site2 = {
    "content/notes/far.md": {
      ref: { collection: "notes", path: "content/notes/far.md" },
      slug: "far",
      fields: { title: "Faraway" },
      keys: ["title"],
      body: "Other",
      format: "yaml-frontmatter",
      source: "main",
      base: "rev1",
      readOnly: false,
    },
  };
  const user = userEvent.setup();
  await renderApp(<App bridge={createFakeBridge(seed)} />);
  await user.click(await screen.findByRole("button", { name: /Hello/ }));
  const title = await screen.findByLabelText(/^Title/);
  await user.clear(title);
  await user.type(title, "Unsaved");
  await openPalette();
  await user.type(input(), "Faraway");
  await screen.findByRole("option", { name: /Faraway/ });
  await user.keyboard("{Enter}");
  const prompt = await screen.findByRole("alertdialog");
  await user.click(within(prompt).getByRole("button", { name: "Stay here" }));
  expect(((await screen.findByLabelText(/^Title/)) as HTMLInputElement).value).toBe("Unsaved");
  await openPalette();
  await user.type(input(), "Faraway");
  await screen.findByRole("option", { name: /Faraway/ });
  await user.keyboard("{Enter}");
  await user.click(
    within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Discard" }),
  );
  await waitFor(() =>
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Faraway"),
  );
});
