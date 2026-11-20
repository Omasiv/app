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
    await user.click(await screen.findByRole("button", { name: /octocat\/library/ }));
    await user.click(screen.getByRole("button", { name: "Use as library" }));
    expect(await screen.findByRole("heading", { name: "Library" })).toBeTruthy();
    expect((await b.getLibrary()).repoUrl).toBe("https://github.com/octocat/library.git");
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
