import { describe, expect, it } from "vitest";
import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { FediversePanel } from "../../src/content/FediversePanel";
import { htmlToText } from "../../src/content/fediverseText";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const ref = { collection: "posts", path: "content/posts/hello.md" };

function seed(extra: Partial<FakeSeed> = {}): FakeSeed {
  const s = sampleSeed();
  s.fediverse = [
    {
      id: "fed1",
      instance: "https://masto.example.com",
      acct: "alice@masto.example.com",
      accountId: "1001",
      displayName: "Alice",
      avatar: "",
      createdAt: "2026-11-21T10:00:00Z",
    },
  ];
  s.fediverseSites = {
    site1: {
      acct: "alice@masto.example.com",
      instance: "https://masto.example.com",
      url: "https://blog.example.com",
      key: "fediverse",
      collections: {
        posts: {
          post: "explicit",
          url: "/posts/{slug}/",
          template: "{title}\n\n{url}",
          visibility: "public",
        },
      },
    },
  };
  return { ...s, ...extra };
}
const reply = (html: string, id = "r1") => ({
  id,
  url: `https://other.example/${id}`,
  authorAcct: "bob@other.example",
  authorName: "Bob",
  avatar: "",
  html,
  at: "2026-11-21T11:00:00Z",
});

describe("FediversePanel", () => {
  it("renders nothing when the collection does not post", async () => {
    const s = seed();
    s.fediverseSites!.site1.collections.posts.post = "off";
    const b = createFakeBridge(s);
    const { container } = renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    await new Promise((r) => setTimeout(r, 20));
    expect(container.querySelector("[aria-label='Fediverse']")).toBeNull();
  });

  it("posts an entry from the panel with the text edited first", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    await screen.findByText(/not posted yet/i);
    await user.click(screen.getByRole("button", { name: /post to the fediverse/i }));
    const dialog = within(await screen.findByRole("dialog", { name: /post to the fediverse/i }));
    const text = (await dialog.findByLabelText(/post text/i)) as HTMLTextAreaElement;
    expect(text.value).toMatch(/https:\/\/blog\.example\.com\/posts\/hello/);
    expect(dialog.getByText(/\d+ \/ 500/)).toBeTruthy();
    await user.type(text, " #edited");
    await user.selectOptions(dialog.getByLabelText(/visibility/i), "unlisted");
    await user.click(dialog.getByRole("button", { name: /^post$/i }));
    expect(await screen.findByRole("link", { name: /view the post/i })).toBeTruthy();
    const call = b.calls.find((c) => c.method === "postEntryToFediverse")!;
    expect(call.args[2]).toMatchObject({ visibility: "unlisted" });
    expect((call.args[2] as { text: string }).text).toMatch(/#edited$/);
  });

  it("saves the link of a post the server already has, without writing a new one", async () => {
    const b = createFakeBridge(seed());
    b.setFediverseUnlinked("site1", ref);
    const user = userEvent.setup();
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    await screen.findByText(/link is not saved on the entry yet/i);
    await user.click(screen.getByRole("button", { name: /save the link/i }));
    expect(await screen.findByRole("link", { name: /view the post/i })).toBeTruthy();
    expect(screen.queryByText(/link is not saved/i)).toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
    const calls = b.calls.filter((c) => c.method === "postEntryToFediverse");
    expect(calls).toHaveLength(1);
    expect(calls[0].args[2]).toEqual({ text: "", visibility: "" });
  });

  it("says when the post is on another server and shows no counts", async () => {
    const b = createFakeBridge(seed());
    b.getEntryFediverse = async () => ({
      state: "posted",
      post: {
        url: "https://old.example.org/@alice/9",
        id: "9",
        instance: "https://old.example.org",
      },
      counts: { replies: 0, favourites: 0, boosts: 0 },
      replies: [],
      elsewhere: true,
    });
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    expect(await screen.findByText(/on another server than this site's account/i)).toBeTruthy();
    expect(screen.getByRole("link", { name: /view the post/i })).toBeTruthy();
    expect(screen.queryByText(/favourite/i)).toBeNull();
    expect(screen.queryByRole("button", { name: /refresh/i })).toBeNull();
  });

  it("blocks a post over the limit", async () => {
    const b = createFakeBridge(seed());
    const user = userEvent.setup();
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    await user.click(await screen.findByRole("button", { name: /post to the fediverse/i }));
    const text = await screen.findByLabelText(/post text/i);
    await user.clear(text);
    await user.click(text);
    await user.paste("x".repeat(501));
    expect(screen.getByRole("button", { name: /^post$/i }).hasAttribute("disabled")).toBe(true);
    expect(screen.getByText(/501 \/ 500/)).toBeTruthy();
  });

  it("lists replies and counts", async () => {
    const b = createFakeBridge(seed());
    await b.postEntryToFediverse("site1", ref, {
      text: "hi https://blog.example.com/posts/hello/",
      visibility: "public",
    });
    b.setFediverseReplies("site1", ref, [reply("<p>nice <strong>post</strong></p>")], {
      favourites: 4,
      boosts: 2,
    });
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    expect(await screen.findByText("nice post")).toBeTruthy();
    expect(screen.getByText("Bob")).toBeTruthy();
    expect(screen.getByText(/1 reply/)).toBeTruthy();
    expect(screen.getByText(/4 favourites/)).toBeTruthy();
    expect(screen.getByText(/2 boosts/)).toBeTruthy();
    expect(screen.getByText(/replies from other servers may be missing/i)).toBeTruthy();
  });

  it("says the post is no longer available", async () => {
    const b = createFakeBridge(seed());
    await b.postEntryToFediverse("site1", ref, {
      text: "hi https://blog.example.com/posts/hello/",
      visibility: "public",
    });
    b.deleteFediversePost("site1", ref);
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    expect(await screen.findByText(/no longer available/i)).toBeTruthy();
  });

  it("asks to sign in again when this device has no working sign-in", async () => {
    const b = createFakeBridge(seed());
    await b.postEntryToFediverse("site1", ref, {
      text: "hi https://blog.example.com/posts/hello/",
      visibility: "public",
    });
    b.revokeFediverse("fed1");
    renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    expect(await screen.findByText(/sign in again/i)).toBeTruthy();
    expect(screen.getByRole("link", { name: /view the post/i })).toBeTruthy();
  });

  it("shows replies as plain text, never as markup", async () => {
    const b = createFakeBridge(seed());
    await b.postEntryToFediverse("site1", ref, {
      text: "hi https://blog.example.com/posts/hello/",
      visibility: "public",
    });
    b.setFediverseReplies("site1", ref, [
      reply(
        '<p>hello</p><script>window.__pwned = 1</script><img src="x" onerror="window.__pwned = 2"><a href="javascript:window.__pwned = 3">click</a>',
      ),
    ]);
    const { container } = renderScreen(<FediversePanel bridge={b} siteId="site1" entryRef={ref} />);
    await screen.findByText(/hello/);
    expect(container.querySelector("script, img, a[href^='javascript']")).toBeNull();
    expect((window as unknown as { __pwned?: number }).__pwned).toBeUndefined();
    expect(container.textContent).not.toMatch(/__pwned/);
  });
});

describe("htmlToText", () => {
  it("keeps paragraphs and line breaks and drops everything else", () => {
    expect(htmlToText("<p>one</p><p>two<br>three</p>")).toBe("one\n\ntwo\nthree");
    expect(htmlToText('<p>a <a href="https://x.example">link</a> &amp; more</p>')).toBe(
      "a link & more",
    );
    expect(htmlToText("<style>p{}</style><p>kept</p>")).toBe("kept");
    expect(htmlToText("")).toBe("");
  });
});
