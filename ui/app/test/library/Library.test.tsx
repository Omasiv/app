import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { setOnline } from "../support/online";
import { LibraryScreen } from "../../src/library/LibraryScreen";
import { librarySource } from "../../src/library/source";
import { EntryScreen } from "../../src/content/EntryScreen";

const withLibrary = (): FakeSeed => ({ ...sampleSeed(), library: { repoUrl: "https://github.com/octocat/library.git", branch: "main", accountId: "acc1" } });
const repos = { repositories: [{ fullName: "octocat/library", cloneUrl: "https://github.com/octocat/library.git", htmlUrl: "", defaultBranch: "main", private: true, archived: false, canPush: true, added: false }], installUrl: "", truncated: false };

function open(seed: FakeSeed, itemId?: string) {
  const b = createFakeBridge(seed);
  const onOpen = vi.fn();
  const user = userEvent.setup();
  const view = render(<LibraryScreen bridge={b} accounts={seed.accounts ?? []} itemId={itemId} onOpen={onOpen} />);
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
    const { b, user } = open({ ...sampleSeed(), repositories: { ...repos, installUrl: "https://github.com/apps/x/installations/new" } });
    const open_ = vi.spyOn(b, "openUrl").mockResolvedValue();
    await user.click(await screen.findByRole("button", { name: "Use a repository I already have" }));
    await user.click(await screen.findByRole("button", { name: /Install the app on more repositories/ }));
    expect(open_).toHaveBeenCalledWith("https://github.com/apps/x/installations/new");
    await user.click(screen.getByRole("button", { name: /Create a new repository/ }));
    expect(open_).toHaveBeenLastCalledWith(expect.stringContaining("https://github.com/new?name=library"));
  });

  it("offline: Save is off and says saving a link needs a connection", async () => {
    setOnline(false);
    try {
      const { user } = open(withLibrary());
      await user.type(await screen.findByLabelText("Link"), "https://example.com/a");
      expect(screen.getByRole("button", { name: "Save" })).toHaveProperty("disabled", true);
      expect(screen.getByRole("note").textContent).toBe("You're offline. Saving a link needs a connection.");
    } finally {
      setOnline(true);
    }
  });

  it("saves a link with a note and shows it first", async () => {
    const { b, user } = open(withLibrary());
    await user.type(await screen.findByLabelText("Link"), "https://example.com/a");
    await user.type(screen.getByLabelText("Note (optional)"), "for a post");
    const release = b.hold("saveItem");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect((screen.getByRole("button", { name: /saving/i }) as HTMLButtonElement).disabled).toBe(true);
    release();
    const list = await screen.findByRole("list", { name: "Saved items" });
    await waitFor(() => expect(within(list).getAllByRole("listitem")[0].textContent).toMatch(/example\.com\/a.*for a post/));
    expect((screen.getByLabelText("Link") as HTMLInputElement).value).toBe("");
  });

  it("shows an item's copy, adds a highlight from the selection, pastes, refetches and deletes", async () => {
    const seed = withLibrary();
    const b0 = createFakeBridge(seed);
    const item = await b0.saveItem({ url: "https://example.com/a" });
    const { b, user, onOpen } = open({ ...seed, saved: [await b0.getSaved(item.id)] }, item.id);
    const copy = (await screen.findByLabelText("Saved copy")) as HTMLTextAreaElement;
    copy.setSelectionRange(0, 11);
    await user.click(screen.getByRole("button", { name: "Add highlight" }));
    expect(await screen.findByText(/“The text of”/)).toBeTruthy();
    expect((await b.getSaved(item.id)).highlights).toBe(1);

    await user.click(screen.getByRole("button", { name: "Paste copy" }));
    const paste = screen.getByLabelText("Pasted copy");
    await user.type(paste, "My own text");
    await user.click(screen.getByRole("button", { name: "Save copy" }));
    await waitFor(async () => expect((await b.getSaved(item.id)).copy).toBe("pasted"));

    await user.click(screen.getByRole("button", { name: "Refetch" }));
    await waitFor(async () => expect((await b.getSaved(item.id)).copy).toBe("fetched"));

    await user.click(screen.getByRole("button", { name: "Delete" }));
    await user.click(within(screen.getByRole("alertdialog")).getByRole("button", { name: "Delete" }));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith(undefined));
    expect(await b.listSaved()).toHaveLength(0);
  });

  it("shows why there is no copy", async () => {
    const seed = withLibrary();
    seed.saved = [{
      id: "x", url: "https://blocked.example/", title: "Blocked", site: "blocked.example", discussion: "", note: "", saved: "2026-11-18T10:00:00Z",
      copy: "none", highlights: 0, copyError: "clip: HTTP 403 Forbidden", copyText: "", highlightList: [],
    }];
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
    await user.type(screen.getByLabelText("Link"), "https://example.com/a");
    await user.click(screen.getByRole("button", { name: "Save" }));
    await screen.findByRole("list", { name: "Saved items" });

    expect(screen.getByRole("status").textContent).toMatch(/Saved on this device only/);
    await user.click(screen.getByRole("button", { name: "Sync with a repository…" }));
    await user.click(await screen.findByRole("button", { name: /octocat\/library/ }));
    await user.click(screen.getByRole("button", { name: "Sync library" }));
    await waitFor(async () => expect((await b.getLibrary()).repoUrl).toBe("https://github.com/octocat/library.git"));
    expect(screen.queryByText(/Saved on this device only/)).toBeNull();
    expect(await b.listSaved()).toHaveLength(1);
  });

  it("says why attaching failed and stays device-only", async () => {
    const { b, user } = open({ ...sampleSeed(), repositories: repos });
    await user.click(await screen.findByRole("button", { name: "Start a library on this device" }));
    vi.spyOn(b, "attachLibrary").mockRejectedValueOnce(new Error("the remote already holds different content at the same paths: saved/a/item.yml"));
    await user.click(await screen.findByRole("button", { name: "Sync with a repository…" }));
    await user.click(await screen.findByRole("button", { name: /octocat\/library/ }));
    await user.click(screen.getByRole("button", { name: "Sync library" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/different content/);
    expect((await b.getLibrary()).repoUrl).toBe("");
  });
});

describe("LibraryScreen list and item", () => {
  const mk = (id: string, over: Partial<NonNullable<FakeSeed["saved"]>[number]>) => ({
    id, url: `https://${id}.example/`, title: `Title ${id}`, site: `${id}.example`, discussion: "", note: "", saved: "2026-11-18T10:00:00Z",
    copy: "fetched" as const, highlights: 0, copyError: "", copyText: "text", highlightList: [], ...over,
  });
  const seeded = (): FakeSeed => ({
    ...withLibrary(),
    saved: [
      mk("a", { highlights: 1, highlightList: [{ text: "x", added: "" }] }),
      mk("b", { discussion: "https://news.ycombinator.com/item?id=1" }),
      mk("c", { copy: "none", copyError: "HTTP 403 Forbidden", copyText: "" }),
    ],
  });

  it("filters by highlights, discussion and missing copy, with counts", async () => {
    const { user } = open(seeded());
    const list = async () => within(await screen.findByRole("list", { name: "Saved items" })).getAllByRole("listitem");
    expect(await list()).toHaveLength(3);
    await user.click(screen.getByRole("button", { name: /With highlights/ }));
    expect((await list())[0].textContent).toMatch(/Title a/);
    await user.click(screen.getByRole("button", { name: /Has a discussion/ }));
    expect((await list())[0].textContent).toMatch(/Title b.*HN/);
    await user.click(screen.getByRole("button", { name: /No saved copy/ }));
    expect((await list())[0].textContent).toMatch(/Title c.*No copy/);
  });

  it("sorts oldest first", async () => {
    const { user } = open(seeded());
    const first = async () => within(await screen.findByRole("list", { name: "Saved items" })).getAllByRole("listitem")[0].textContent;
    const before = await first();
    await user.selectOptions(screen.getByLabelText("Sort"), "old");
    expect(await first()).not.toBe(before);
  });

  it("rejects text that is not a link without calling the core", async () => {
    const { b, user } = open(withLibrary());
    await user.type(await screen.findByLabelText("Link"), "not a link");
    await user.click(screen.getByRole("button", { name: "Save" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/doesn't look like a link/);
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
    seed.saved![1] = mk("b", { url: "https://news.ycombinator.com/item?id=1", discussion: "https://news.ycombinator.com/item?id=1" });
    open(seed, "b");
    expect(await screen.findByRole("button", { name: /Open HN discussion/ })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Open article/ })).toBeNull();
  });

  it("a failed refetch says why and offers to try again", async () => {
    const { b, user } = open(seeded(), "a");
    vi.spyOn(b, "refetchCopy").mockRejectedValueOnce(new Error("the site timed out"));
    await user.click(await screen.findByRole("button", { name: "Refetch" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/Refetch failed.*timed out.*earlier copy is kept/);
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
    await expect(librarySource(createFakeBridge(sampleSeed())).list()).rejects.toThrow("Set up a library to reference saved items");
  });
});

describe("EntryScreen references", () => {
  it("offers saved items in the body editor", async () => {
    const b = createFakeBridge(withLibrary());
    await b.saveItem({ url: "https://example.com/a" });
    const user = userEvent.setup();
    const posts = sampleSeed().schemas!.site1.collections[0];
    renderScreen(<EntryScreen bridge={b} siteId="site1" collection={posts} entryRef={{ collection: "posts", path: "content/posts/hello.md" }} onDirty={() => {}} onSaved={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Reference" }));
    expect(await screen.findByText("Saved https://example.com/a")).toBeTruthy();
  });
});
