import { useState } from "react";
import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed, type FakeSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { ReaderScreen } from "../../src/reader/ReaderScreen";

const me = {
  id: "id1",
  handle: "alice.example.com",
  did: "did:plc:alice",
  pds: "https://pds.example.com",
  createdAt: "2026-11-01T00:00:00Z",
};
const feeds: NonNullable<FakeSeed["feeds"]> = {
  "at://jo.example": {
    kind: "bluesky",
    title: "Jo",
    items: [
      {
        id: "at://did:plc:jo/app.bsky.feed.post/1",
        title: "New darkroom",
        published: "2026-11-19T10:00:00Z",
        content: "New darkroom!",
      },
    ],
  },
  "at://did:plc:leaf/site.standard.publication/1": {
    kind: "standard-site",
    title: "Leaf Journal",
    items: [
      {
        id: "at://did:plc:leaf/site.standard.document/d1",
        title: "Unlinked essay",
        published: "2026-11-18T10:00:00Z",
        content: "Words.",
      },
    ],
  },
  "https://fn.example/feed": {
    title: "Field Notes",
    items: [
      { id: "g1", title: "An RSS post", published: "2026-11-17T10:00:00Z", content: "Plain." },
    ],
  },
};
const seed = (over: Partial<FakeSeed> = {}): FakeSeed => ({
  ...sampleSeed(),
  feeds,
  atproto: [me],
  unlinkedPosts: ["at://did:plc:leaf/site.standard.document/d1"],
  library: { repoUrl: "https://github.com/octocat/library.git", branch: "main", accountId: "acc1" },
  subscriptions: [
    { url: "at://jo.example" },
    { url: "at://did:plc:leaf/site.standard.publication/1" },
    { url: "https://fn.example/feed" },
  ],
  ...over,
});

function Harness({
  b,
  source,
  onSettings,
}: {
  b: ReturnType<typeof createFakeBridge>;
  source?: string;
  onSettings?: () => void;
}) {
  const [item, setItem] = useState<string | undefined>();
  return (
    <ReaderScreen
      bridge={b}
      source={source}
      itemId={item}
      all
      onOpen={setItem}
      onView={() => {}}
      onOpenSettings={onSettings}
    />
  );
}
const show = async (s: FakeSeed, title: string, onSettings?: () => void) => {
  const b = createFakeBridge(s);
  const src = (await b.listFeedSources()).find((x) => x.title === title)!;
  renderScreen(<Harness b={b} source={src.id} onSettings={onSettings} />);
  await screen.findByRole("heading", {
    name: new RegExp(
      title === "Jo" ? "New darkroom" : title === "Leaf Journal" ? "Unlinked essay" : "An RSS post",
    ),
  });
  return { b, user: userEvent.setup() };
};

describe("Reader reactions", () => {
  it("labels a post with where its feed comes from", async () => {
    await show(seed(), "Jo");
    expect(
      within(await screen.findByRole("article")).getByRole("img", { name: "Source: Bluesky" }),
    ).toBeTruthy();
  });

  it("has no Like or Comment on an RSS post", async () => {
    await show(seed(), "Field Notes");
    expect(screen.queryByRole("group", { name: "Reactions" })).toBeNull();
    expect(screen.queryByRole("button", { name: /Like/ })).toBeNull();
  });

  it("likes and unlikes a Bluesky post", async () => {
    const { b, user } = await show(seed(), "Jo");
    const like = await screen.findByRole("button", { name: "Like" });
    expect(like.getAttribute("aria-pressed")).toBe("false");
    await user.click(like);
    expect(
      (await screen.findByRole("button", { name: "Liked" })).getAttribute("aria-pressed"),
    ).toBe("true");
    const [src] = await b.listFeedSources();
    expect((await b.getReactions(src!.id, "at://did:plc:jo/app.bsky.feed.post/1")).liked).toBe(
      true,
    );
    await user.click(screen.getByRole("button", { name: "Liked" }));
    expect(await screen.findByRole("button", { name: "Like" })).toBeTruthy();
  });

  it("comments: counts characters, refuses too long, posts and links to it", async () => {
    const { b, user } = await show(seed(), "Jo");
    await user.click(await screen.findByRole("button", { name: "Comment" }));
    const box = screen.getByLabelText("Reply as @alice.example.com");
    const send = screen.getByRole("button", { name: "Reply" });
    expect((send as HTMLButtonElement).disabled).toBe(true);
    await user.click(box);
    await user.paste("x".repeat(301));
    expect(screen.getByText("301/300").className).toMatch(/over/);
    expect((send as HTMLButtonElement).disabled).toBe(true);
    await user.clear(box);
    await user.type(box, "Lovely light");
    expect(screen.getByText("12/300")).toBeTruthy();
    const reply = vi.spyOn(b, "replyToFeedItem");
    const open = vi.spyOn(b, "openUrl").mockResolvedValue();
    await user.click(send);
    expect((await screen.findByRole("status")).textContent).toMatch(/Reply posted/);
    expect(reply.mock.calls[0]![2]).toBe("id1");
    expect(reply.mock.calls[0]![3]).toBe("Lovely light");
    expect(screen.queryByLabelText("Reply as @alice.example.com")).toBeNull();
    await user.click(screen.getByRole("button", { name: /View on Bluesky/ }));
    expect(open).toHaveBeenCalledWith(expect.stringContaining("https://bsky.app/profile/"));
  });

  it("says why a Standard.site post with no Bluesky post cannot be reacted to", async () => {
    await show(seed(), "Leaf Journal");
    expect(await screen.findByText(/no Bluesky post to like or reply to/)).toBeTruthy();
    expect((screen.getByRole("button", { name: "Like" }) as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByRole("button", { name: "Comment" }) as HTMLButtonElement).disabled).toBe(
      true,
    );
  });

  it("asks to sign in when there is no atproto account, and opens Settings", async () => {
    const onSettings = vi.fn();
    const { user } = await show(seed({ atproto: [] }), "Jo", onSettings);
    expect(await screen.findByText(/Sign in with an atproto account/)).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Open Settings" }));
    expect(onSettings).toHaveBeenCalled();
  });

  it("asks an older sign-in to allow likes and replies, then reloads", async () => {
    const { b, user } = await show(seed({ atproto: [{ ...me, canReact: false }] }), "Jo");
    const start = vi
      .spyOn(b, "startAtprotoSignIn")
      .mockResolvedValue({ id: "s1", authUrl: "https://pds.example.com/auth" });
    const open = vi.spyOn(b, "openUrl").mockResolvedValue();
    const wait = vi.spyOn(b, "waitAtprotoSignIn").mockResolvedValue({ ...me, canReact: true });
    expect(
      ((await screen.findByRole("button", { name: "Like" })) as HTMLButtonElement).disabled,
    ).toBe(true);
    await user.click(await screen.findByRole("button", { name: "Allow likes and replies" }));
    await waitFor(() => expect(wait).toHaveBeenCalledWith("s1"));
    expect(start).toHaveBeenCalledWith("alice.example.com");
    expect(open).toHaveBeenCalledWith("https://pds.example.com/auth");
  });

  it("lets you choose the account when several can react, and remembers it", async () => {
    const two = { ...me, id: "id2", handle: "bob.example.com", did: "did:plc:bob" };
    const { b, user } = await show(seed({ atproto: [me, two] }), "Jo");
    const pick = await screen.findByRole("combobox");
    await user.selectOptions(pick, "id2");
    const like = vi.spyOn(b, "likeFeedItem");
    await user.click(screen.getByRole("button", { name: "Like" }));
    await waitFor(() => expect(like).toHaveBeenCalled());
    expect(like.mock.calls[0]![2]).toBe("id2");
    expect(
      within(screen.getByRole("group", { name: "Reactions" })).getByRole("combobox"),
    ).toBeTruthy();
  });
});
