import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { ReaderScreen } from "../../src/reader/ReaderScreen";

const feeds: NonNullable<FakeSeed["feeds"]> = {
  "https://fn.example/feed": {
    title: "Field Notes",
    items: [
      {
        id: "a",
        title: "On owning your words",
        url: "https://fn.example/a",
        author: "Maya",
        published: "2026-11-19T10:00:00Z",
        content: "For a decade I **posted** where the people were.",
      },
      {
        id: "b",
        title: "Weeknotes 46",
        url: "https://fn.example/b",
        published: "2026-11-18T10:00:00Z",
        summary: "Plain summary",
      },
    ],
  },
  "https://hugo.example/index.xml": {
    title: "Hugo blog",
    items: [
      {
        id: "c",
        title: "Hugo 0.140 released",
        published: "2026-11-17T10:00:00Z",
        content: "New release.",
      },
    ],
  },
};
const seed = (subs = true): FakeSeed => ({
  ...sampleSeed(),
  feeds,
  library: { repoUrl: "https://github.com/octocat/library.git", branch: "main", accountId: "acc1" },
  subscriptions: subs
    ? [
        { url: "https://fn.example/feed", folder: "Friends" },
        { url: "https://hugo.example/index.xml", folder: "Dev" },
      ]
    : [],
});

function Harness({
  b,
  source,
  folder,
}: {
  b: ReturnType<typeof createFakeBridge>;
  source?: string;
  folder?: string;
}) {
  const [item, setItem] = useState<string | undefined>();
  const [all, setAll] = useState(false);
  return (
    <ReaderScreen
      bridge={b}
      source={source}
      folder={folder}
      itemId={item}
      all={all}
      onOpen={setItem}
      onView={setAll}
    />
  );
}
const show = (s = seed(), props: { source?: string; folder?: string } = {}) => {
  const b = createFakeBridge(s);
  renderScreen(<Harness b={b} {...props} />);
  return { b, user: userEvent.setup() };
};

describe("Reader", () => {
  it("opens the newest unread post and marks it read", async () => {
    const { b } = show();
    expect(await screen.findByRole("heading", { name: "On owning your words" })).toBeTruthy();
    expect(screen.getByText(/posted/).tagName).toBe("STRONG");
    await waitFor(async () =>
      expect((await b.listFeedSources()).map((s) => s.unread)).toEqual([1, 1]),
    );
    expect(
      within(screen.getByRole("list", { name: "Posts" })).getByText("On owning your words"),
    ).toBeTruthy();
  });

  it("opens another post, and can mark it unread again", async () => {
    const { b, user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await user.click(screen.getByRole("button", { name: /Hugo 0.140 released/ }));
    expect(await screen.findByRole("heading", { name: "Hugo 0.140 released" })).toBeTruthy();
    await user.click(await screen.findByRole("button", { name: "Mark unread" }));
    await waitFor(async () => expect((await b.listFeedSources())[1]!.unread).toBe(1));
  });

  it("falls back to the summary when a post has no body", async () => {
    const { user } = show();
    await user.click(await screen.findByRole("button", { name: /Weeknotes 46/ }));
    expect((await screen.findAllByText("Plain summary")).length).toBeGreaterThan(0);
    expect(await screen.findByText(/sends a summary, not the full post/)).toBeTruthy();
  });

  it("narrows to a folder", async () => {
    show(seed(), { folder: "Dev" });
    expect(await screen.findByRole("heading", { name: "Hugo 0.140 released" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Weeknotes/ })).toBeNull();
  });

  it("ticks posts and acts on them from a floating bar, like the site's list", async () => {
    const { b, user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    expect(screen.queryByRole("button", { name: "Mark all read" })).toBeNull();
    // One Unread/All choice (the post filter), not a second one.
    expect(screen.getAllByRole("radio", { name: "All" })).toHaveLength(1);
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    // No checkboxes until you choose to select.
    expect(screen.queryByRole("checkbox")).toBeNull();
    await user.click(screen.getByRole("button", { name: "Select" }));
    // Ticking picks without opening.
    await user.click(screen.getByRole("checkbox", { name: "Select Hugo 0.140 released" }));
    expect(screen.getByRole("heading", { name: "On owning your words" })).toBeTruthy();
    const bar = () => within(screen.getByRole("toolbar", { name: "Selection" }));
    expect(bar().getByText("1 selected")).toBeTruthy();
    await user.click(bar().getByRole("button", { name: "Select all" }));
    expect(bar().getByText("3 selected")).toBeTruthy();
    await user.click(bar().getByRole("button", { name: "Mark read" }));
    await waitFor(async () =>
      expect((await b.listFeedSources()).map((x) => x.unread)).toEqual([0, 0]),
    );
    expect(await screen.findByText(/Marked 3 posts read/)).toBeTruthy();
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    // Nothing unread is left; show everything and mark one unread again.
    await user.click(await screen.findByRole("button", { name: "Show all items" }));
    await user.click(await screen.findByRole("button", { name: "Select" }));
    await user.click(await screen.findByRole("checkbox", { name: "Select Weeknotes 46" }));
    await user.click(bar().getByRole("button", { name: "Mark unread" }));
    await waitFor(async () =>
      expect((await b.listFeedSources()).map((x) => x.unread)).toEqual([1, 0]),
    );
  });

  it("saves ticked posts to the Library, and Escape clears the ticks", async () => {
    const { b, user } = show();
    const save = vi.spyOn(b, "saveItem");
    await user.click(await screen.findByRole("button", { name: "Select" }));
    await user.click(await screen.findByRole("checkbox", { name: "Select On owning your words" }));
    await user.click(screen.getByRole("checkbox", { name: "Select Weeknotes 46" }));
    await user.click(
      within(screen.getByRole("toolbar", { name: "Selection" })).getByRole("button", {
        name: "Save to Library",
      }),
    );
    await waitFor(() => expect(save).toHaveBeenCalledTimes(2));
    expect(save).toHaveBeenCalledWith({ url: "https://fn.example/a" });
    expect(await screen.findByText(/Saved 2 posts to the Library/)).toBeTruthy();
    await user.click(screen.getByRole("checkbox", { name: "Select Weeknotes 46" }));
    expect(screen.getByRole("toolbar", { name: "Selection" })).toBeTruthy();
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("toolbar", { name: "Selection" })).toBeNull();
    // A second Escape leaves selecting.
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("checkbox")).toBeNull();
  });

  it("saves the open post to the Library and opens the original", async () => {
    const { b, user } = show();
    const open = vi.spyOn(b, "openUrl").mockResolvedValue();
    const save = vi.spyOn(b, "saveItem");
    await user.click(await screen.findByRole("button", { name: "Save to Library" }));
    expect(save).toHaveBeenCalledWith({ url: "https://fn.example/a" });
    await user.click(screen.getByRole("button", { name: "Open in browser" }));
    expect(open).toHaveBeenCalledWith("https://fn.example/a");
  });

  it("closes the open post until another is picked", async () => {
    const { user } = show();
    await user.click(await screen.findByRole("button", { name: "Close post" }));
    expect(screen.queryByRole("toolbar", { name: "Post actions" })).toBeNull();
    expect(screen.getByRole("heading", { name: "Choose a post" })).toBeTruthy();
  });

  it("says what a refresh did", async () => {
    const { user } = show();
    await user.click(await screen.findByRole("button", { name: "Refresh" }));
    expect(await screen.findByText("Up to date.")).toBeTruthy();
  });

  it("starts empty with a way to follow a first feed, and finds feeds by address", async () => {
    const { b, user } = show(seed(false));
    expect(await screen.findByRole("heading", { name: "Follow your first feed" })).toBeTruthy();
    await user.type(screen.getByLabelText("Feed address"), "https://nope.example");
    await user.click(screen.getByRole("button", { name: "Follow" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/no feed found/);
    await user.clear(screen.getByLabelText("Feed address"));
    await user.type(screen.getByLabelText("Feed address"), "https://fn.example/feed");
    await user.click(screen.getByRole("button", { name: "Follow" }));
    expect(await screen.findByRole("heading", { name: "On owning your words" })).toBeTruthy();
    expect(await b.listFeedSources()).toHaveLength(1);
  });
});

describe("Manage feeds", () => {
  const manage = async () => {
    const r = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await r.user.click(screen.getByRole("button", { name: "Manage" }));
    return r;
  };

  it("renames a feed and moves it to a folder", async () => {
    const { b, user } = await manage();
    const name = screen.getByLabelText("Name of Hugo blog");
    await user.clear(name);
    await user.type(name, "Hugo news");
    await user.clear(screen.getByLabelText("Folder of Hugo blog"));
    await user.click(screen.getByRole("button", { name: "Save Hugo blog" }));
    await waitFor(async () =>
      expect((await b.listFeedSources()).find((s) => s.url.includes("hugo"))).toMatchObject({
        title: "Hugo news",
        folder: "",
      }),
    );
    expect(await screen.findByLabelText("Name of Hugo news")).toBeTruthy();
  });

  it("unfollows only after asking", async () => {
    const { b, user } = await manage();
    await user.click(screen.getByRole("button", { name: "Unfollow Hugo blog" }));
    await user.click(screen.getByRole("button", { name: "Keep" }));
    expect(await b.listFeedSources()).toHaveLength(2);
    await user.click(screen.getByRole("button", { name: "Unfollow Hugo blog" }));
    await user.click(screen.getByRole("button", { name: "Confirm unfollow Hugo blog" }));
    await waitFor(async () => expect(await b.listFeedSources()).toHaveLength(1));
    expect(screen.queryByLabelText("Name of Hugo blog")).toBeNull();
  });

  it("imports pasted OPML and exports the subscriptions", async () => {
    const { b, user } = await manage();
    await user.click(screen.getByRole("button", { name: "Export" }));
    expect((await screen.findByLabelText("Exported OPML")).textContent).toContain(
      "fn.example/feed",
    );
    await user.click(screen.getByRole("button", { name: "Paste OPML" }));
    await user.click(screen.getByLabelText("Paste OPML", { selector: "textarea" }));
    await user.paste('<opml><outline xmlUrl="https://fn.example/feed"/></opml>');
    await user.click(screen.getByRole("button", { name: "Import" }));
    expect(await screen.findByText(/already follow these/)).toBeTruthy();
    expect(await b.listFeedSources()).toHaveLength(2);
  });
});

describe("Reader shortcuts", () => {
  it("J and K move through the posts, M toggles read, S saves to the Library", async () => {
    const { b, user } = show();
    expect(await screen.findByRole("heading", { name: "On owning your words" })).toBeTruthy();
    await user.keyboard("j");
    expect(await screen.findByRole("heading", { name: "Weeknotes 46" })).toBeTruthy();
    await user.keyboard("j");
    expect(await screen.findByRole("heading", { name: "Hugo 0.140 released" })).toBeTruthy();
    await user.keyboard("j"); // the last post: nothing further
    expect(screen.getByRole("heading", { name: "Hugo 0.140 released" })).toBeTruthy();
    await user.keyboard("k");
    expect(await screen.findByRole("heading", { name: "Weeknotes 46" })).toBeTruthy();

    await user.click(await screen.findByRole("button", { name: "Mark unread" }));
    await user.keyboard("m");
    expect(await screen.findByRole("button", { name: "Mark unread" })).toBeTruthy();
    await waitFor(async () => expect((await b.listFeedSources())[0]!.unread).toBe(0));

    const save = vi.spyOn(b, "saveItem");
    await user.keyboard("s");
    await waitFor(() => expect(save).toHaveBeenCalledWith({ url: "https://fn.example/b" }));
  });

  it("adding a feed shows what was found and follows it only on confirm", async () => {
    const { b, user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await user.click(screen.getByRole("button", { name: "Add feed" }));
    const box = await screen.findByLabelText("Feed address");
    await user.type(box, "not an address");
    expect(screen.getByText("Not an address")).toBeTruthy();
    await user.clear(box);
    await user.type(box, "https://fn.example/feed");
    expect(screen.getByText("Feed")).toBeTruthy();
    const subscribe = vi.spyOn(b, "subscribe");
    await user.click(screen.getByRole("button", { name: /Find feed/ }));
    await screen.findByRole("list", { name: "1 feeds found" });
    expect(subscribe).not.toHaveBeenCalled();
    expect(screen.getAllByRole("button", { name: /^Follow/ })).toHaveLength(2); // the card's, and the footer's
    await user.click(screen.getByRole("button", { name: "Follow ↵" }));
    await waitFor(() => expect(subscribe).toHaveBeenCalled());
  });

  it("ignores the keys while typing in a field", async () => {
    const { user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await user.click(screen.getByRole("button", { name: "Add feed" }));
    await user.type(await screen.findByLabelText("Feed address"), "jjk");
    expect(screen.getByRole("heading", { name: "On owning your words" })).toBeTruthy();
  });
});

describe("Reader quality of life", () => {
  it("searches the list", async () => {
    const { user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await user.type(screen.getByRole("searchbox", { name: "Search posts" }), "hugo");
    const posts = screen.getByRole("list", { name: "Posts" });
    expect(within(posts).queryByText("Weeknotes 46")).toBeNull();
    expect(within(posts).getByText("Hugo 0.140 released")).toBeTruthy();
    await user.clear(screen.getByRole("searchbox", { name: "Search posts" }));
    await user.type(screen.getByRole("searchbox", { name: "Search posts" }), "zzz");
    expect(screen.getByText(/No posts match/)).toBeTruthy();
  });

  it("marks older posts read", async () => {
    const { b, user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    const before = vi.spyOn(b, "markFeedsReadBefore");
    await user.click(screen.getByRole("button", { name: "Mark read" }));
    await user.click(screen.getByRole("menuitem", { name: "Older than this post" }));
    expect(before).toHaveBeenCalledWith("", "", "2026-11-19T10:00:00.000Z");
    // Weeknotes (Nov 18) and Hugo (Nov 17) are older than the open post.
    await waitFor(async () =>
      expect((await b.listFeedSources()).map((s) => s.unread)).toEqual([0, 0]),
    );
  });

  it("keeps a post unread until its end when set to", async () => {
    localStorage.setItem("pr-reader-reading", JSON.stringify({ markRead: "end" }));
    try {
      const { b } = show();
      await screen.findByRole("heading", { name: "On owning your words" });
      await new Promise((r) => setTimeout(r, 50));
      expect((await b.listFeedSources()).map((s) => s.unread)).toEqual([2, 1]);
    } finally {
      localStorage.removeItem("pr-reader-reading");
    }
  });

  it("changes the text size and remembers it", async () => {
    const { user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await user.click(screen.getByRole("button", { name: "Reading settings" }));
    await user.click(screen.getByRole("button", { name: "Larger text" }));
    expect(
      screen.getByRole("article", { name: "Article" }).style.getPropertyValue("--rd-size"),
    ).toBe("18px");
    expect(JSON.parse(localStorage.getItem("pr-reader-reading") ?? "{}").size).toBe(18);
    localStorage.removeItem("pr-reader-reading");
  });

  it("offers the next unread post at the end", async () => {
    show();
    await screen.findByRole("heading", { name: "On owning your words" });
    expect(screen.getByRole("button", { name: /Next unread\s*Weeknotes 46/ })).toBeTruthy();
  });

  it("lists the page's saved quotes and removes one", async () => {
    const s = seed();
    const { b, user } = show({
      ...s,
      saved: [
        {
          id: "s1",
          url: "https://fn.example/a",
          title: "On owning your words",
          site: "fn.example",
          discussion: "",
          note: "",
          saved: "2026-11-20T10:00:00Z",
          copy: "none",
          highlights: 2,
          copyError: "",
          copyText: "",
          highlightList: [
            { text: "For a decade", added: "2026-11-20T10:00:00Z", note: "So true" },
            { text: "where the people were", added: "2026-11-20T10:01:00Z" },
          ],
        },
      ],
    });
    await user.click(await screen.findByRole("button", { name: "Your quotes (2)" }));
    const drawer = screen.getByRole("complementary", { name: "Your quotes" });
    expect(within(drawer).getByText("So true")).toBeTruthy();
    await user.click(
      within(drawer).getByRole("button", { name: /Remove quote: where the people/ }),
    );
    await waitFor(async () => expect((await b.getSaved("s1")).highlightList).toHaveLength(1));
  });

  it("sets a feed's options and saves filters in Manage", async () => {
    const { b, user } = show();
    await screen.findByRole("heading", { name: "On owning your words" });
    await user.click(screen.getByRole("button", { name: "Manage" }));
    const opts = screen.getByRole("group", { name: "Options for Field Notes" });
    await user.click(within(opts).getByRole("checkbox", { name: "Pause" }));
    await waitFor(async () => expect((await b.listFeedSources())[0]!.options.paused).toBe(true));
    const filters = screen.getByRole("region", { name: "Filters" });
    await user.type(
      within(filters).getByLabelText("Hide posts with these words"),
      "hugo, weeknotes",
    );
    await user.click(within(filters).getByRole("button", { name: "Save filters" }));
    await waitFor(async () =>
      expect((await b.getReaderFilters()).words).toEqual(["hugo", "weeknotes"]),
    );
    expect((await b.listFeedItems({})).map((i) => i.title)).toEqual(["On owning your words"]);
  });
});
