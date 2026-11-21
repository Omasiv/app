import { describe, expect, it } from "vitest";
import { pick } from "../support/menu";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { AtprotoSettings } from "@pressroom/bridge";
import { EntryScreen } from "../../src/content/EntryScreen";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { closeReview, publishThroughReview } from "../support/review";

const posts = sampleSeed().schemas!.site1.collections[0];
const ref = { collection: "posts", path: "content/posts/hello.md" };
const settings = (publish: "all" | "explicit"): AtprotoSettings => ({
  did: "did:plc:alice",
  publication: "at://did:plc:alice/site.standard.publication/3p",
  url: "https://blog.example.com",
  key: "atproto",
  wellKnown: "static/.well-known/site.standard.publication",
  collections: { posts: { publish, url: "/posts/{slug}/" } },
});

async function openDraft(
  publish: "all" | "explicit",
  failNext = 0,
  on: { atproto?: boolean; bluesky?: boolean } = {},
) {
  const seed = sampleSeed();
  seed.atproto = [
    {
      id: "at1",
      handle: "alice.bsky.social",
      did: "did:plc:alice",
      pds: "https://bsky.social",
      createdAt: "2026-11-17T00:00:00Z",
    },
  ];
  if (on.atproto !== false) seed.atprotoSites = { site1: settings(publish) };
  if (on.bluesky)
    seed.blueskySites = {
      site1: {
        did: "did:plc:alice",
        url: "https://blog.example.com",
        key: "bluesky",
        collections: {
          posts: {
            post: "explicit",
            url: "/posts/{slug}/",
            template: "{title} {url}",
            linkCard: true,
          },
        },
      },
    };
  seed.atprotoFailNext = failNext;
  const b = createFakeBridge(seed);
  const e = await b.getEntry("site1", ref);
  await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Hello draft" } });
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

describe("Atproto in the entry screen", () => {
  it("publishes the record with the entry and hides the app's key", async () => {
    const { user } = await openDraft("all");
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    expect(await screen.findByText("Draft published and on atproto")).toBeTruthy();
    expect(await screen.findByText("On atproto")).toBeTruthy();
    expect(screen.queryByText("atproto")).toBeNull(); // not under "Other fields"
  });

  it("offers Retry when the record write failed", async () => {
    const { user } = await openDraft("all", 1);
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    expect(await screen.findByText(/atproto record is waiting/)).toBeTruthy();
    await closeReview(user);
    await user.click(await screen.findByRole("button", { name: "Retry" }));
    expect(await screen.findByText("Published on atproto")).toBeTruthy();
    expect(await screen.findByText("On atproto")).toBeTruthy();
  });

  it("asks before publishing an entry of an explicit collection", async () => {
    const { b, user } = await openDraft("explicit");
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await user.click(await screen.findByLabelText(/also publish to atproto/i));
    await publishThroughReview(user);
    expect(await screen.findByText("Draft published and on atproto")).toBeTruthy();
    expect(b.calls.find((c) => c.method === "publish")?.args[2]).toEqual({ atproto: true });
  });

  it("posts to Bluesky with Standard.site off, and hides Bluesky's key", async () => {
    const { b, user } = await openDraft("all", 0, { atproto: false, bluesky: true });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    await closeReview(user);
    await pick(user, "More actions", /cross-post/i);
    await user.click(await screen.findByRole("button", { name: "Post to Bluesky" }));
    await user.click(await screen.findByRole("button", { name: "Post" }));
    expect(await screen.findByText(/Posted to Bluesky: https:\/\/bsky.app\//)).toBeTruthy();
    expect(await screen.findByText("On Bluesky")).toBeTruthy();
    expect(screen.queryByText("On atproto")).toBeNull();
    expect(screen.queryByText("bluesky")).toBeNull(); // not under "Other fields"
    expect(b.calls.some((c) => c.method === "getEntryAtproto")).toBe(true);
  });

  it("posts a published entry to Bluesky once", async () => {
    const { b, user } = await openDraft("all", 0, { bluesky: true });
    await user.click(screen.getByRole("button", { name: "Publish" }));
    await publishThroughReview(user);
    await closeReview(user);
    await pick(user, "More actions", /cross-post/i);
    await user.click(await screen.findByRole("button", { name: "Post to Bluesky" }));
    const box = (await screen.findByLabelText(/^post text/i)) as HTMLTextAreaElement;
    expect(screen.getByText(/whole entry fits/i)).toBeTruthy();
    expect(box.value).not.toMatch(/https:/);
    expect(box.value.length).toBeGreaterThan(0);
    await user.click(screen.getByLabelText(/attach a link card/i));
    await user.clear(box);
    await user.type(box, "x".repeat(301));
    expect(screen.getByText("301 / 300")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Post" })).toHaveProperty("disabled", true);
    await user.clear(box);
    await user.type(box, "New post 👍🏽");
    expect(screen.getByText("10 / 300")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Post" }));
    expect(await screen.findByText(/Posted to Bluesky: https:\/\/bsky.app\//)).toBeTruthy();
    expect(b.calls.find((c) => c.method === "postToBluesky")?.args[2]).toEqual({
      text: "New post 👍🏽",
      linkCard: false,
    });
    expect(await screen.findByText("On Bluesky")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "More actions" }));
    expect(screen.queryByRole("menuitem", { name: /cross-post/i })).toBeNull();
  });
});
