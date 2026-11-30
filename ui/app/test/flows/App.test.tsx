import { renderApp } from "../support/renderApp";
import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("App", () => {
  it("starts onboarding with no sites, on the intro", async () => {
    render(<App bridge={createFakeBridge({})} />);
    expect(await screen.findByRole("heading", { name: "omasiv" })).toBeTruthy();
  });

  it("runs first-time setup: sign in, add a site, land in it", async () => {
    const seed = sampleSeed();
    const sites = seed.sites!;
    seed.sites = [];
    seed.accounts = [];
    seed.repositories = {
      repositories: [
        {
          fullName: "octocat/site",
          cloneUrl: sites[0].repoUrl,
          htmlUrl: "",
          defaultBranch: "main",
          private: false,
          archived: false,
          canPush: true,
          added: false,
        },
      ],
      installUrl: "",
      truncated: false,
    };
    const b = createFakeBridge(seed);
    const user = userEvent.setup();
    render(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /get started/i }));
    await user.click(await screen.findByRole("button", { name: /continue with github/i }));
    await screen.findByText("WDJB-MJHT");
    b.resolveSignIn("signin1");
    await user.click((await screen.findAllByRole("button", { name: /octocat\/site/ }))[0]);
    await user.click(await screen.findByRole("button", { name: /^add site/i }));
    expect(await screen.findByRole("heading", { name: /here's what we found/i })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /^open site/i }));
    expect(await screen.findByRole("heading", { name: "Posts", level: 1 })).toBeTruthy();
  });

  it("shows the site, its collections and drafts", async () => {
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    const nav = await screen.findByRole("navigation", { name: "Site" });
    expect(await within(nav).findByRole("button", { name: "Posts" })).toBeTruthy();
    expect(within(nav).getByRole("button", { name: "pages" })).toBeTruthy(); // no label: the name
    expect(within(nav).getByRole("button", { name: /^drafts$/i })).toBeTruthy();
    expect(within(nav).getByText("octocat/site")).toBeTruthy();
  });

  it("opens a collection", async () => {
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await userEvent.click(await screen.findByRole("button", { name: "pages" }));
    expect(await screen.findByRole("heading", { name: "pages", level: 1 })).toBeTruthy();
  });

  it("dirty guard", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: "pages" }));
    expect(await screen.findByText(/you have unsaved changes/i)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /cancel/i }));
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello!");
    await user.click(screen.getByRole("button", { name: "pages" }));
    await user.click(await screen.findByRole("button", { name: /discard/i }));
    expect(await screen.findByRole("heading", { name: "pages", level: 1 })).toBeTruthy();
  });

  it("Save draft in the dialog saves, then goes where you were going", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: "pages" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Save draft" }),
    );
    expect(await screen.findByRole("heading", { name: "pages", level: 1 })).toBeTruthy();
    expect(b.calls.filter((c) => c.method === "saveDraft")).toHaveLength(1);
    expect(
      (await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" })).fields
        .title,
    ).toBe("Hello!");
  });

  it("a save that fails keeps you where you are and says so", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    b.fail("saveDraft", new Error("the host is down"));
    await user.click(screen.getByRole("button", { name: "pages" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Save draft" }),
    );
    const dialog = await screen.findByRole("alertdialog");
    expect(await within(dialog).findByText(/could not be saved/i)).toBeTruthy();
    expect(screen.queryByRole("heading", { name: "pages", level: 1 })).toBeNull();
    await user.click(within(dialog).getByRole("button", { name: /cancel/i }));
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello!");
  });

  it("a new entry with a title is saved from the dialog too, and with no title it can only be discarded", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await screen.findByRole("button", { name: /Hello/ });
    await user.click(screen.getByRole("button", { name: "New entry" }));
    await user.click(await screen.findByRole("textbox", { name: /body/i }));
    await user.keyboard("some words");
    await user.click(screen.getByRole("button", { name: "pages" }));
    const dialog = await screen.findByRole("alertdialog");
    expect(within(dialog).queryByRole("button", { name: "Save draft" })).toBeNull();
    expect(within(dialog).getByRole("button", { name: "Discard" })).toBeTruthy();
    await user.click(within(dialog).getByRole("button", { name: /cancel/i }));
    // Closing the dialog hands focus back to the "pages" button a moment later; typing before
    // that would send the keys to the button.
    await vi.waitFor(() =>
      expect(document.activeElement).toBe(screen.getByRole("button", { name: "pages" })),
    );
    await user.type(screen.getByRole("textbox", { name: /^Title$/ }), "Fresh");
    await user.click(screen.getByRole("button", { name: "pages" }));
    await user.click(
      within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Save draft" }),
    );
    await vi.waitFor(async () =>
      expect(
        (await b.listDrafts("site1")).some((d) => d.draft.entry.path.endsWith("fresh.md")),
      ).toBe(true),
    );
  });

  it("saving updates the drafts count and the drafts screen opens entries", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await user.click(await screen.findByRole("button", { name: /^drafts$/i }));
    await user.click(await screen.findByRole("button", { name: /Hello!/ }));
    expect(((await screen.findByLabelText(/^Title/)) as HTMLInputElement).value).toBe("Hello!");
  });

  it("dirty guard covers new entries, drafts and site switch", async () => {
    const seed = sampleSeed();
    seed.sites!.push({
      ...seed.sites![0],
      id: "site2",
      name: "octocat/other",
      repoUrl: "https://github.com/octocat/other.git",
    });
    seed.schemas!.site2 = seed.schemas!.site1;
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(seed)} />);
    await user.click(await screen.findByRole("button", { name: /^new entry$/i }));
    await user.type(await screen.findByRole("textbox", { name: /^Title$/ }), "Draft title");
    for (const leave of [
      () => user.click(screen.getByRole("button", { name: /^drafts$/i })),
      // The collapsed rail keeps one site switcher; the other sites open from it.
      async () => {
        await user.click(
          within(screen.getByRole("navigation", { name: "Sidebar, collapsed" })).getByRole(
            "button",
            { name: /^switch site/i },
          ),
        );
        await user.click(await screen.findByRole("menuitem", { name: /octocat\/other/ }));
      },
    ]) {
      await leave();
      expect(await screen.findByText(/you have unsaved changes/i)).toBeTruthy();
      await user.click(screen.getByRole("button", { name: /cancel/i }));
      expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Draft title");
    }
  });

  it("Add site opens as a sheet over the app, leaving unsaved work alone, and Esc closes it", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "Keep");
    // The editor collapses the sidebar: Add site is in the rail's site switcher.
    await user.click(screen.getByRole("button", { name: /^switch site/i }));
    await user.click(await screen.findByRole("menuitem", { name: /add site/i }));
    const sheet = await screen.findByRole("dialog", { name: "Add site" });
    expect(within(sheet).getByRole("heading", { name: /which repository/i })).toBeTruthy();
    expect(within(sheet).getByRole("button", { name: "Cancel" })).toBeTruthy();
    expect(document.activeElement?.closest(".as-flow")).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog", { name: "Add site" })).toBeNull();
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("HelloKeep");
  });

  it("the sheet's way out is a Cancel at the bottom", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} />);
    await screen.findByRole("button", { name: /Hello/ });
    await user.click(screen.getByRole("button", { name: "Home" }));
    await screen.findByRole("heading", { name: "Sites", level: 1 });
    await user.click(screen.getAllByRole("button", { name: /add site/i })[0]);
    const sheet = await screen.findByRole("dialog", { name: "Add site" });
    expect(within(sheet).getByRole("button", { name: "Cancel" })).toBeTruthy();
  });

  it("Developer Tools First run starts at the intro, then Welcome, even with a saved account", async () => {
    const user = userEvent.setup();
    await renderApp(<App bridge={createFakeBridge(sampleSeed())} dev />);
    await user.keyboard("{Control>}{Shift>}d{/Shift}{/Control}");
    await screen.findByRole("heading", { name: "Developer tools" });
    await user.click(screen.getAllByRole("button", { name: /^Open$/ })[0]!);
    expect(await screen.findByRole("heading", { name: "omasiv" })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: /get started/i }));
    expect(
      await screen.findByRole("heading", {
        name: /write for your site, straight into its repository/i,
      }),
    ).toBeTruthy();
  });

  it("a copy keeps running after the sheet is closed: capsule, then Open", async () => {
    const seed = sampleSeed();
    seed.repositories = {
      repositories: [
        {
          fullName: "octocat/other",
          cloneUrl: "https://github.com/octocat/other.git",
          htmlUrl: "",
          defaultBranch: "main",
          private: false,
          archived: false,
          canPush: true,
          added: false,
        },
      ],
      installUrl: "",
      truncated: false,
    };
    const b = createFakeBridge(seed);
    const release = b.hold("addSite");
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await screen.findByRole("button", { name: /Hello/ });
    await user.click(screen.getByRole("button", { name: /add site/i }));
    await user.click(await screen.findByRole("button", { name: /octocat\/other/ }));
    const sheet = await screen.findByRole("dialog", { name: "Add site" });
    await user.click(await within(sheet).findByRole("button", { name: /^add site/i }));
    await user.click(await screen.findByRole("button", { name: /keep using the app/i }));
    const capsule = await screen.findByText(/^Adding/, { selector: ".as-capsule-text" });
    expect(capsule.textContent).toMatch(/Adding other/);
    expect(await screen.findByTitle(/other · downloading a copy/)).toBeTruthy();
    release();
    const open = await screen.findByRole("button", { name: "Open" });
    await user.click(open);
    expect(screen.queryByText(/is ready/)).toBeNull();
  });

  it("a slow schema for the previous site does not replace the current one", async () => {
    const seed = sampleSeed();
    seed.sites!.push({
      ...seed.sites![0],
      id: "site2",
      name: "octocat/other",
      repoUrl: "https://github.com/octocat/other.git",
    });
    seed.schemas!.site2 = {
      source: "inferred",
      files: [],
      collections: [
        {
          name: "notes",
          path: "notes",
          filename: "{slug}.md",
          format: "yaml-frontmatter",
          fields: [],
        },
      ],
    };
    const b = createFakeBridge(seed);
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    // Back on Home, open the first site with its schema held, then move on to the other one.
    await user.click(screen.getByRole("button", { name: "Home" }));
    await screen.findByRole("heading", { name: "Sites", level: 1 });
    const release = b.hold("getSchema");
    await user.click((await screen.findAllByRole("button", { name: /octocat\/site/ }))[0]);
    await user.click(
      await within(await screen.findByRole("navigation", { name: "Site" })).findByRole("button", {
        name: /octocat\/other/,
      }),
    );
    expect(await screen.findByRole("button", { name: "notes" })).toBeTruthy();
    release();
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByRole("button", { name: "Posts" })).toBeNull();
    expect(screen.getByRole("button", { name: "notes" })).toBeTruthy();
  });

  it("sync refreshes the list on screen", async () => {
    const b = createFakeBridge(sampleSeed());
    await renderApp(<App bridge={b} />);
    await screen.findByRole("button", { name: /Hello/ });
    // The sidebar's per-collection counts load once; wait for them so only the sync is counted.
    const nav = screen.getByRole("navigation", { name: "Site" });
    await vi.waitFor(() => expect(within(nav).getAllByText(/^\d+$/).length).toBeGreaterThan(1));
    const before = b.calls.filter((c) => c.method === "listEntries").length;
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    await screen.findByRole("status");
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "listEntries").length).toBe(before + 1),
    );
  });

  it("syncs and reports the result", async () => {
    const b = createFakeBridge(sampleSeed());
    await renderApp(<App bridge={b} />);
    await screen.findByRole("banner");
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    expect(await screen.findByRole("status")).toHaveProperty(
      "textContent",
      expect.stringMatching(/synced/i),
    );
    expect(b.calls.some((c) => c.method === "sync" && c.args[0] === "site1")).toBe(true);
    b.fail("sync", new Error("could not reach github.com"));
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      expect.stringMatching(/could not reach github.com/),
    );
  });

  it("a broken config shows one clear error and still counts drafts", async () => {
    const b = createFakeBridge(sampleSeed());
    const e = await b.getEntry("site1", { collection: "posts", path: "content/posts/hello.md" });
    await b.saveDraft("site1", { ref: e.ref, base: e.base, fields: { title: "x" } });
    b.fail("getSchema", new Error(".pages.yml: line 41: bad"), 5);
    await renderApp(<App bridge={b} />);
    expect(await screen.findByRole("button", { name: /^drafts$/i })).toBeTruthy();
    const alerts = await screen.findAllByRole("alert");
    expect(alerts).toHaveLength(1);
    expect(alerts[0].textContent).toMatch(/config.*can.t be read/i);
    expect(alerts[0].textContent).toMatch(/line 41/);
  });

  it("shows a schema error instead of a blank screen", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("getSchema", new Error("omasiv.yml: line 3: bad indentation"), 10);
    await renderApp(<App bridge={b} />);
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      expect.stringMatching(/bad indentation/),
    );
  });

  it("after a background sync the entry list re-fetches", async () => {
    const b = createFakeBridge(sampleSeed());
    await renderApp(<App bridge={b} />);
    await screen.findByRole("button", { name: /Hello/ });
    await vi.waitFor(() => expect(b.calls.filter((c) => c.method === "sync")).toHaveLength(1));
    const before = b.calls.filter((c) => c.method === "listEntries").length;
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true }); // a focus this soon after the first sync is skipped (15 s minimum gap)
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "listEntries").length).toBeGreaterThan(before),
    );
    expect(await screen.findByText(/^Synced /)).toBeTruthy();
  });

  it("background sync keeps edits", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    const title = (await screen.findByLabelText(/^Title/)) as HTMLInputElement;
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "sync").length).toBeGreaterThan(0),
    );
    await user.type(title, " mine");
    b.editMainElsewhere("site1", "content/posts/hello.md", { title: "Changed elsewhere" });
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    expect(await screen.findByText(/updated from another device/i)).toBeTruthy();
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello mine");
  });

  it("a clean entry reloads quietly after a background sync", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await screen.findByLabelText(/^Title/);
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "sync").length).toBeGreaterThan(0),
    );
    b.editMainElsewhere("site1", "content/posts/hello.md", { title: "Changed elsewhere" });
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    await vi.waitFor(() =>
      expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Changed elsewhere"),
    );
    expect(screen.queryByText(/updated from another device/i)).toBeNull();
  });

  it("another file changing on the publish branch does not flag the open entry", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup();
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    const title = (await screen.findByLabelText(/^Title/)) as HTMLInputElement;
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "sync").length).toBeGreaterThan(0),
    );
    await user.type(title, " mine");
    b.editMainElsewhere("site1", "content/posts/older.md", { title: "Other" });
    const before = b.calls.filter((c) => c.method === "getEntry").length;
    fireEvent.keyDown(document.body, { key: "s", code: "KeyS", ctrlKey: true, shiftKey: true });
    await vi.waitFor(() =>
      expect(b.calls.filter((c) => c.method === "getEntry").length).toBeGreaterThan(before),
    );
    await new Promise((r) => setTimeout(r, 20));
    expect(screen.queryByText(/updated from another device/i)).toBeNull();
    expect((screen.getByLabelText(/^Title/) as HTMLInputElement).value).toBe("Hello mine");
  });
});
