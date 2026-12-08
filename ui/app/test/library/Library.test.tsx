import { describe, expect, it, vi } from "vitest";
import { act, screen, waitFor, within, fireEvent } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { setOnline } from "../support/online";
import { QuickSave } from "../../src/library/QuickSave";
import { LibraryScreen } from "../../src/library/LibraryScreen";
import { librarySource } from "../../src/library/source";
import type { LibraryFilter } from "../../src/shell/nav";
import { EntryScreen } from "../../src/content/EntryScreen";

const withLibrary = (): FakeSeed => ({
  ...sampleSeed(),
  library: { repoUrl: "https://github.com/octocat/library.git", branch: "main", accountId: "acc1" },
});
const repos = {
  repositories: [
    {
      fullName: "octocat/library",
      cloneUrl: "https://github.com/octocat/library.git",
      htmlUrl: "",
      defaultBranch: "main",
      private: true,
      archived: false,
      canPush: true,
      added: false,
    },
  ],
  installUrl: "",
  truncated: false,
};

/** Selects the first occurrence of text inside el, as dragging over it would, and lets the screen see it. */
function selectIn(el: HTMLElement, text: string) {
  const w = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    const i = (n as Text).data.indexOf(text);
    if (i < 0) continue;
    const r = document.createRange();
    r.setStart(n, i);
    r.setEnd(n, i + text.length);
    const sel = window.getSelection()!;
    sel.removeAllRanges();
    sel.addRange(r);
    act(() => {
      fireEvent.mouseUp(el);
    });
    return;
  }
  throw new Error(`"${text}" is not in the copy`);
}

function open(seed: FakeSeed, itemId?: string, filter?: LibraryFilter) {
  const b = createFakeBridge(seed);
  const onOpen = vi.fn();
  const user = userEvent.setup();
  const view = renderScreen(
    <>
      <QuickSave bridge={b} />
      <LibraryScreen
        bridge={b}
        accounts={seed.accounts ?? []}
        itemId={itemId}
        filter={filter}
        onOpen={onOpen}
      />
    </>,
  );
  return { b, onOpen, user, view };
}

describe("LibraryScreen", () => {
  it("asks to set up a library first, then shows the list", async () => {
    const { b, user } = open({ ...sampleSeed(), repositories: repos });
    expect(await screen.findByRole("heading", { name: /set up your library/i })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Use a repository I already have" }));
    await user.click(await screen.findByRole("button", { name: /octocat\/library/ }));
    await user.click(screen.getByRole("button", { name: "Use as library" }));
    expect(await screen.findByRole("heading", { name: "Library" })).toBeTruthy();
    expect((await b.getLibrary()).repoUrl).toBe("https://github.com/octocat/library.git");
  });

  it("offers to install the app on more repositories and to create a new one", async () => {
    const { b, user } = open({
      ...sampleSeed(),
      repositories: { ...repos, installUrl: "https://github.com/apps/x/installations/new" },
    });
    const open_ = vi.spyOn(b, "openUrl").mockResolvedValue();
    await user.click(
      await screen.findByRole("button", { name: "Use a repository I already have" }),
    );
    await user.click(
      await screen.findByRole("button", { name: /Install the app on more repositories/ }),
    );
    expect(open_).toHaveBeenCalledWith("https://github.com/apps/x/installations/new");
    await user.click(screen.getByRole("button", { name: /Create a new repository/ }));
    expect(open_).toHaveBeenLastCalledWith(
      expect.stringContaining("https://github.com/new?name=library"),
    );
  });

  it("offline: Save is off and says saving a link needs a connection", async () => {
    setOnline(false);
    try {
      open(withLibrary());
      await screen.findByRole("heading", { name: "Nothing saved yet" });
      expect(screen.getByRole("button", { name: "Save a link to the Library" })).toHaveProperty(
        "disabled",
        true,
      );
      expect(screen.getByRole("note").textContent).toBe(
        "You're offline. Saving a link needs a connection.",
      );
    } finally {
      setOnline(true);
    }
  });

  it("saves a link with a note and shows it first", async () => {
    const { b, user } = open(withLibrary());
    await user.click(await screen.findByRole("button", { name: "Save a link to the Library" }));
    await user.type(await screen.findByLabelText("Link"), "https://example.com/a");
    await user.type(screen.getByLabelText("Note"), "for a post");
    const release = b.hold("saveItem");
    await user.click(screen.getByRole("button", { name: /^Save ↵$/ }));
    expect((screen.getByRole("button", { name: /^Save ↵$/ }) as HTMLButtonElement).disabled).toBe(
      true,
    );
    release();
    const list = await screen.findByRole("list", { name: "Saved items" });
    await waitFor(() =>
      expect(within(list).getAllByRole("listitem")[0].textContent).toMatch(
        /example\.com\/a.*for a post/,
      ),
    );
    expect(screen.getByRole("button", { name: "Save another" })).toBeTruthy();
  });

  it("shows an item's copy, adds a highlight from the selection, pastes, refetches and deletes", async () => {
    const seed = withLibrary();
    const b0 = createFakeBridge(seed);
    const item = await b0.saveItem({ url: "https://example.com/a" });
    const { b, user, onOpen } = open({ ...seed, saved: [await b0.getSaved(item.id)] }, item.id);
    const copy = await screen.findByRole("region", { name: "Saved copy" });
    selectIn(copy, "The text of");
    await user.click(await screen.findByRole("button", { name: /Add highlight/ }));
    expect(await screen.findByText(/“The text of”/)).toBeTruthy();
    await waitFor(() =>
      expect(copy.querySelector("mark.lib-mark")?.textContent).toBe("The text of"),
    );
    expect((await b.getSaved(item.id)).highlights).toBe(1);

    await user.click(screen.getByRole("button", { name: "Paste the copy yourself" }));
    // The label wraps the editor's toolbar, so its name lands on the first button, not the text box.
    const paste = within(document.querySelector(".lib-paste") as HTMLElement).getByRole("textbox");
    await user.type(paste, "My own text");
    await user.click(screen.getByRole("button", { name: "Save copy" }));
    await waitFor(async () => expect((await b.getSaved(item.id)).copy).toBe("pasted"));

    await user.click(screen.getByRole("button", { name: "Fetch a fresh copy from the site" }));
    await waitFor(async () => expect((await b.getSaved(item.id)).copy).toBe("fetched"));

    await user.click(screen.getByRole("button", { name: "Delete this saved item" }));
    await user.click(
      within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" }),
    );
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith(undefined));
    expect(await b.listSaved()).toHaveLength(0);
  });

  it("shows why there is no copy", async () => {
    const seed = withLibrary();
    seed.saved = [
      {
        id: "x",
        url: "https://blocked.example/",
        title: "Blocked",
        site: "blocked.example",
        discussion: "",
        note: "",
        saved: "2026-11-18T10:00:00Z",
        copy: "none",
        highlights: 0,
        copyError: "clip: HTTP 403 Forbidden",
        copyText: "",
        highlightList: [],
      },
    ];
    open(seed, "x");
    expect(await screen.findByText(/HTTP 403/)).toBeTruthy();
  });
});

describe("a library on this device", () => {
  it("starts with no repository, saves, then syncs with one later", async () => {
    const { b, user } = open({ ...sampleSeed(), repositories: repos });
    await user.click(await screen.findByRole("button", { name: "Start a library on this device" }));
    expect(await screen.findByRole("heading", { name: "Library" })).toBeTruthy();
    expect((await b.getLibrary()).repoUrl).toBe("");
    await user.click(screen.getByRole("button", { name: "Save a link to the Library" }));
    await user.type(await screen.findByLabelText("Link"), "https://example.com/a");
    await user.click(screen.getByRole("button", { name: /^Save ↵$/ }));
    await screen.findByRole("list", { name: "Saved items" });

    await user.click(await screen.findByRole("button", { name: "Done" }));
    expect(screen.getByText(/Saved on this device only/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Sync with a repository…" }));
    await user.click(await screen.findByRole("button", { name: /octocat\/library/ }));
    await user.click(screen.getByRole("button", { name: "Sync library" }));
    await waitFor(async () =>
      expect((await b.getLibrary()).repoUrl).toBe("https://github.com/octocat/library.git"),
    );
    expect(screen.queryByText(/Saved on this device only/)).toBeNull();
    expect(await b.listSaved()).toHaveLength(1);
  });

  it("opens the repository picker as a modal that Escape closes", async () => {
    const { user } = open({ ...sampleSeed(), repositories: repos });
    await user.click(await screen.findByRole("button", { name: "Start a library on this device" }));
    await user.click(await screen.findByRole("button", { name: "Sync with a repository…" }));
    expect(await screen.findByRole("dialog", { name: "Pick a repository" })).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByRole("button", { name: "Sync with a repository…" })).toBeTruthy();
  });

  it("says why attaching failed and stays device-only", async () => {
    const { b, user } = open({ ...sampleSeed(), repositories: repos });
    await user.click(await screen.findByRole("button", { name: "Start a library on this device" }));
    vi.spyOn(b, "attachLibrary").mockRejectedValueOnce(
      new Error("the remote already holds different content at the same paths: saved/a/item.yml"),
    );
    await user.click(await screen.findByRole("button", { name: "Sync with a repository…" }));
    await user.click(await screen.findByRole("button", { name: /octocat\/library/ }));
    await user.click(screen.getByRole("button", { name: "Sync library" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/different content/);
    expect((await b.getLibrary()).repoUrl).toBe("");
  });
});

describe("LibraryScreen list and item", () => {
  const mk = (id: string, over: Partial<NonNullable<FakeSeed["saved"]>[number]>) => ({
    id,
    url: `https://${id}.example/`,
    title: `Title ${id}`,
    site: `${id}.example`,
    discussion: "",
    note: "",
    saved: "2026-11-18T10:00:00Z",
    copy: "fetched" as const,
    highlights: 0,
    copyError: "",
    copyText: "text",
    highlightList: [],
    ...over,
  });
  const seeded = (): FakeSeed => ({
    ...withLibrary(),
    saved: [
      mk("a", { highlights: 1, highlightList: [{ text: "x", added: "" }] }),
      mk("b", { discussion: "https://news.ycombinator.com/item?id=1" }),
      mk("c", { copy: "none", copyError: "HTTP 403 Forbidden", copyText: "" }),
    ],
  });

  const titles = async () =>
    within(await screen.findByRole("list", { name: "Saved items" }))
      .getAllByRole("listitem")
      .map((li) => li.textContent ?? "");

  it("lists everything with no filter, and says it saved a link", async () => {
    open(seeded());
    expect(await titles()).toHaveLength(3);
  });

  it.each([
    ["highlights", /Title a/],
    ["discussion", /Title b.*HN/],
    ["nocopy", /Title c.*No copy/],
    ["hn", /Title b/],
  ] as const)("filter %s", async (filter, want) => {
    open(seeded(), undefined, filter);
    const rows = await titles();
    expect(rows).toHaveLength(1);
    expect(rows[0]).toMatch(want);
  });

  it("'other sites' leaves out Hacker News items", async () => {
    open(seeded(), undefined, "other");
    expect((await titles()).join("|")).not.toMatch(/Title b/);
  });

  it("searches titles and notes", async () => {
    const { user } = open(seeded());
    await titles();
    await user.type(screen.getByRole("searchbox"), "title c");
    expect(await titles()).toHaveLength(1);
  });

  it("sorts oldest first", async () => {
    const { user } = open(seeded());
    const before = (await titles())[0];
    await user.click(screen.getByRole("radio", { name: "Oldest" }));
    expect((await titles())[0]).not.toBe(before);
  });

  it("rejects text that is not a link without calling the core", async () => {
    const { b, user } = open(withLibrary());
    await user.click(await screen.findByRole("button", { name: "Save a link to the Library" }));
    await user.type(await screen.findByLabelText("Link"), "not a link");
    await user.click(screen.getByRole("button", { name: /^Save ↵$/ }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/isn't a link/);
    expect(await b.listSaved()).toHaveLength(0);
  });

  it("keeps the note when it is edited", async () => {
    const { b, user } = open(seeded(), "a");
    const box = await screen.findByRole("textbox", { name: "Note" });
    await user.type(box, "for the indieweb post");
    await user.tab();
    await waitFor(async () => expect((await b.getSaved("a")).note).toBe("for the indieweb post"));
  });

  it("offers no article link for an Ask HN post", async () => {
    const seed = seeded();
    seed.saved![1] = mk("b", {
      url: "https://news.ycombinator.com/item?id=1",
      discussion: "https://news.ycombinator.com/item?id=1",
    });
    open(seed, "b");
    expect(
      await screen.findByRole("button", { name: "Open the Hacker News discussion" }),
    ).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Open article/ })).toBeNull();
  });

  it("a failed refetch says why and offers to try again", async () => {
    const { b, user } = open(seeded(), "a");
    vi.spyOn(b, "refetchCopy").mockRejectedValueOnce(new Error("the site timed out"));
    await user.click(
      await screen.findByRole("button", { name: "Fetch a fresh copy from the site" }),
    );
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /Refetch failed.*timed out.*earlier copy is kept/,
    );
    expect(screen.getByRole("button", { name: "Try again" })).toBeTruthy();
  });
});

describe("librarySource", () => {
  it("lists saved items as references", async () => {
    const b = createFakeBridge(withLibrary());
    await b.saveItem({ url: "https://news.ycombinator.com/item?id=7", highlights: ["hi"] });
    const refs = await librarySource(b).list();
    expect(refs[0].discussion).toBe("https://news.ycombinator.com/item?id=7");
    expect((await librarySource(b).copy(refs[0].id)).highlights).toEqual(["hi"]);
  });

  it("explains a missing library", async () => {
    await expect(librarySource(createFakeBridge(sampleSeed())).list()).rejects.toThrow(
      "Set up a library to reference saved items",
    );
  });
});

describe("EntryScreen references", () => {
  it("offers saved items in the body editor", async () => {
    const b = createFakeBridge(withLibrary());
    await b.saveItem({ url: "https://example.com/a" });
    const user = userEvent.setup();
    const posts = sampleSeed().schemas!.site1.collections[0];
    renderScreen(
      <EntryScreen
        bridge={b}
        siteId="site1"
        collection={posts}
        entryRef={{ collection: "posts", path: "content/posts/hello.md" }}
        onDirty={() => {}}
        onSaved={() => {}}
      />,
    );
    await user.click(await screen.findByRole("button", { name: "Add" }));
    await user.click(screen.getByRole("menuitem", { name: "Reference" }));
    expect(await screen.findByText("Saved https://example.com/a")).toBeTruthy();
  });
});
