import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { CrossDest, DraftRef } from "@pressroom/bridge";
import { EntryScreen } from "../../src/content/EntryScreen";
import { PublishReview } from "../../src/content/PublishReview";
import { createFakeBridge, sampleSeed, type FakeBridge } from "../support/fakeBridge";
import { pick } from "../support/menu";
import { renderScreen } from "../support/render";
import { closeReview, publishThroughReview } from "../support/review";

const ref = { collection: "posts", path: "content/posts/hello.md" };

type Mode = "auto" | "explicit" | "off";

function seed(bsky: Mode, fedi: Mode) {
  const s = sampleSeed();
  s.atproto = [
    {
      id: "at1",
      handle: "alice.bsky.social",
      did: "did:plc:alice",
      pds: "https://bsky.social",
      createdAt: "2026-11-17T00:00:00Z",
    },
  ];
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
  s.blueskySites = {
    site1: {
      did: "did:plc:alice",
      url: "https://blog.example.com",
      key: "bluesky",
      collections: {
        posts: { post: bsky, url: "/posts/{slug}/", template: "{title} {url}", linkCard: true },
      },
    },
  };
  s.fediverseSites = {
    site1: {
      acct: "alice@masto.example.com",
      instance: "https://masto.example.com",
      url: "https://blog.example.com",
      key: "fediverse",
      collections: {
        posts: {
          post: fedi,
          url: "/posts/{slug}/",
          template: "{title}\n\n{url}",
          visibility: "public",
        },
      },
    },
  };
  return s;
}

async function draftOf(b: FakeBridge, skipped: string[] = []): Promise<DraftRef> {
  const e = await b.getEntry("site1", ref);
  // A skip is part of the entry's own fields, saved with the draft.
  const crosspost = Object.fromEntries(skipped.map((id) => [id, false]));
  const fields = { title: "Hello again", ...(skipped.length ? { crosspost } : {}) };
  return (await b.saveDraft("site1", { ref, base: e.base, fields })).draft;
}

async function open(bsky: Mode, fedi: Mode, opts: { skipped?: string[]; offline?: boolean } = {}) {
  const b = createFakeBridge(seed(bsky, fedi));
  const draft = await draftOf(b, opts.skipped);
  const found = (await b.getEntryCrosspost("site1", ref)).destinations;
  const destinations: CrossDest[] = found.map((d) => ({
    ...d,
    skipped: !!opts.skipped?.includes(d.id),
  }));
  const user = userEvent.setup();
  const onSkip = vi.fn();
  renderScreen(
    <PublishReview
      bridge={b}
      siteId="site1"
      draft={draft}
      deployInterval={5}
      onClose={vi.fn()}
      onPublished={vi.fn()}
      onConflict={vi.fn()}
      crosspost={{ destinations, onSkip }}
    />,
  );
  await screen.findByRole("dialog");
  if (opts.offline) b.setOffline(true);
  return { b, user, onSkip };
}
const publish = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(await screen.findByRole("button", { name: /^publish/i }));
};

describe("the Publish review's cross-post line", () => {
  it("says nothing when no destination posts automatically", async () => {
    await open("explicit", "off");
    expect(screen.queryByText(/also goes to/i)).toBeNull();
    expect(screen.queryByRole("checkbox", { name: /post to/i })).toBeNull();
  });

  it("names the automatic destinations and lets you change them", async () => {
    const { user } = await open("auto", "auto");
    expect(await screen.findByText("Also goes to Bluesky and the fediverse")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Change" }));
    const group = within(screen.getByRole("group", { name: "Cross-post this entry" }));
    expect(group.getByRole("switch", { name: "Bluesky" }).getAttribute("aria-checked")).toBe(
      "true",
    );
    expect(group.getByRole("switch", { name: "Fediverse" }).getAttribute("aria-checked")).toBe(
      "true",
    );
  });

  it("only lists the automatic ones, not those posted by hand", async () => {
    await open("explicit", "auto");
    expect(await screen.findByText("Also goes to the fediverse")).toBeTruthy();
  });

  it("turning a switch off asks for a skip, and on removes it", async () => {
    const { user, onSkip } = await open("auto", "auto", { skipped: ["bluesky"] });
    expect(await screen.findByText("Also goes to the fediverse")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Change" }));
    await user.click(screen.getByRole("switch", { name: "Fediverse" }));
    expect(onSkip).toHaveBeenLastCalledWith("fediverse", true);
    await user.click(screen.getByRole("switch", { name: "Bluesky" }));
    expect(onSkip).toHaveBeenLastCalledWith("bluesky", false);
  });

  it("says so when every automatic destination is skipped", async () => {
    await open("auto", "auto", { skipped: ["bluesky", "fediverse"] });
    expect(await screen.findByText("Not cross-posting this entry")).toBeTruthy();
  });
});

describe("publishing with automatic destinations", () => {
  it("shows where it was posted, after the publish", async () => {
    const { b, user } = await open("auto", "auto");
    await publish(user);
    expect(await screen.findByText("Posted to Bluesky.")).toBeTruthy();
    expect(screen.getByText("Posted to the fediverse.")).toBeTruthy();
    const order = b.calls.map((c) => c.method);
    expect(order.indexOf("publish")).toBeLessThan(order.indexOf("postToBluesky"));
  });

  it("publishes even when a post fails, and says where to retry", async () => {
    const { b, user } = await open("auto", "auto");
    b.fail("postEntryToFediverse", new Error("the server is down"), 1);
    await publish(user);
    expect(await screen.findByText("Not posted to the fediverse yet.")).toBeTruthy();
    expect(screen.getByText(/the server is down/)).toBeTruthy();
    expect(screen.getByText(/Cross-post…/)).toBeTruthy();
    expect(screen.getByText("Posted to Bluesky.")).toBeTruthy();
    expect(screen.getByText(/pushed to main/i)).toBeTruthy();
  });

  it("skips a skipped destination", async () => {
    const { b, user } = await open("auto", "auto", { skipped: ["bluesky"] });
    await publish(user);
    expect(await screen.findByText("Posted to the fediverse.")).toBeTruthy();
    expect(screen.queryByText("Posted to Bluesky.")).toBeNull();
    expect(b.calls.some((c) => c.method === "postToBluesky")).toBe(false);
  });

  it("says the posts wait when the publish is queued offline", async () => {
    const { b, user } = await open("auto", "auto", { offline: true });
    await publish(user);
    expect(await screen.findByText("Waiting for a connection")).toBeTruthy();
    expect(
      screen.getByText(/will be posted to Bluesky and the fediverse once it is published/i),
    ).toBeTruthy();
    expect(b.calls.some((c) => c.method === "postToBluesky")).toBe(false);
  });
});

const posts = sampleSeed().schemas!.site1.collections[0];

async function openEntry(bsky: Mode, fedi: Mode, skipped: string[] = []) {
  const b = createFakeBridge(seed(bsky, fedi));
  await draftOf(b, skipped);
  const user = userEvent.setup();
  renderScreen(
    <EntryScreen
      bridge={b}
      siteId="site1"
      collection={posts}
      entryRef={ref}
      onDirty={() => {}}
      onSaved={() => {}}
    />,
  );
  await screen.findByText("Draft");
  return { b, user };
}
const savedSkip = (b: FakeBridge) =>
  b.calls
    .filter((c) => c.method === "saveDraft")
    .map((c) => c.args[1] as { fields: Record<string, unknown>; delete: string[] });

describe("cross-posting from the entry screen", () => {
  it("a switch in the review writes a lasting skip into the entry", async () => {
    const { b, user } = await openEntry("auto", "auto");
    await user.click(screen.getByRole("button", { name: "Publish" }));
    expect(await screen.findByText("Also goes to Bluesky and the fediverse")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Change" }));
    await user.click(screen.getByRole("switch", { name: "Bluesky" }));
    expect(await screen.findByText("Also goes to the fediverse")).toBeTruthy();
    expect(savedSkip(b).at(-1)?.fields).toEqual({ crosspost: { bluesky: false } });
    await publishThroughReview(user);
    expect(await screen.findByText("Posted to the fediverse.")).toBeTruthy();
    expect(b.calls.some((c) => c.method === "postToBluesky")).toBe(false);
    expect((await b.getEntry("site1", ref)).fields.crosspost).toEqual({ bluesky: false });
  });

  it("turning it back on clears the skip", async () => {
    const { b, user } = await openEntry("auto", "auto", ["bluesky"]);
    await user.click(screen.getByRole("button", { name: "Publish" }));
    expect(await screen.findByText("Also goes to the fediverse")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Change" }));
    await user.click(screen.getByRole("switch", { name: "Bluesky" }));
    expect(await screen.findByText("Also goes to Bluesky and the fediverse")).toBeTruthy();
    expect(savedSkip(b).at(-1)?.delete).toEqual(["crosspost"]);
  });

  it("never shows the skip key as a field", async () => {
    await openEntry("auto", "auto", ["bluesky"]);
    expect(screen.queryByText("crosspost")).toBeNull();
    expect(screen.queryByDisplayValue(/bluesky/)).toBeNull();
  });

  it("posts by hand from Cross-post…, with the text you write", async () => {
    const { b, user } = await openEntry("explicit", "off");
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    await closeReview(user);
    await pick(user, "More actions", /cross-post/i);
    const list = within(screen.getByRole("dialog", { name: /cross-post/i }));
    expect(list.getByText("Not posted yet")).toBeTruthy();
    await user.click(list.getByRole("button", { name: "Post to Bluesky" }));
    const box = (await screen.findByLabelText(/^post text/i)) as HTMLTextAreaElement;
    await user.clear(box);
    await user.type(box, "By hand");
    await user.click(screen.getByRole("button", { name: "Post" }));
    expect(await screen.findByText(/Posted to Bluesky: https:\/\/bsky.app\//)).toBeTruthy();
    expect(b.calls.find((c) => c.method === "postToBluesky")?.args[2]).toMatchObject({
      text: "By hand",
    });
    await user.click(screen.getByRole("button", { name: "More actions" }));
    expect(screen.queryByRole("menuitem", { name: /cross-post/i })).toBeNull();
  });

  it("retries a failed automatic post from Cross-post…", async () => {
    const { b, user } = await openEntry("off", "auto");
    b.fail("postEntryToFediverse", new Error("the server is down"), 1);
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    expect(await screen.findByText("Not posted to the fediverse yet.")).toBeTruthy();
    await closeReview(user);
    await pick(user, "More actions", /cross-post/i);
    const list = within(screen.getByRole("dialog", { name: /cross-post/i }));
    expect(list.getByText("Not posted yet")).toBeTruthy();
    await user.click(list.getByRole("button", { name: "Post to Fediverse" }));
    await user.click(await screen.findByRole("button", { name: "Post" }));
    await waitFor(() =>
      expect(b.calls.filter((c) => c.method === "postEntryToFediverse")).toHaveLength(2),
    );
  });
});
