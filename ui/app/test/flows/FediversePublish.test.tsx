import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { DraftRef } from "@pressroom/bridge";
import { PublishReview } from "../../src/content/PublishReview";
import { createFakeBridge, sampleSeed, type FakeBridge } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const ref = { collection: "posts", path: "content/posts/hello.md" };

function seed() {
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
  return s;
}
async function draftOf(b: FakeBridge): Promise<DraftRef> {
  const e = await b.getEntry("site1", ref);
  return (await b.saveDraft("site1", { ref, base: e.base, fields: { title: "Hello again" } }))
    .draft;
}
async function open(show = true, checked = true) {
  const b = createFakeBridge(seed());
  const draft = await draftOf(b);
  const user = userEvent.setup();
  const onPublished = vi.fn();
  renderScreen(
    <PublishReview
      bridge={b}
      siteId="site1"
      draft={draft}
      deployInterval={5}
      onClose={vi.fn()}
      onPublished={onPublished}
      onConflict={vi.fn()}
      fediverse={{ show, checked, onChange: () => {} }}
    />,
  );
  await screen.findByRole("dialog");
  return { b, user, onPublished };
}
const publish = async (user: ReturnType<typeof userEvent.setup>) => {
  await user.click(await screen.findByRole("button", { name: /^publish/i }));
};

describe("publishing with a fediverse post", () => {
  it("hides the checkbox when the entry cannot be posted", async () => {
    await open(false, false);
    expect(screen.queryByRole("checkbox", { name: /post to the fediverse/i })).toBeNull();
  });

  it("posts after the publish, with the suggested text", async () => {
    const { b, user, onPublished } = await open();
    expect(screen.getByRole("checkbox", { name: /also post to the fediverse/i })).toBeTruthy();
    await publish(user);
    expect(await screen.findByText(/posted to the fediverse/i)).toBeTruthy();
    expect(onPublished).toHaveBeenCalled();
    const order = b.calls.map((c) => c.method);
    expect(order.indexOf("publish")).toBeLessThan(order.indexOf("postEntryToFediverse"));
    expect(
      (b.calls.find((c) => c.method === "postEntryToFediverse")!.args[2] as { text: string }).text,
    ).toMatch(/blog\.example\.com\/posts\/hello/);
  });

  it("does not post when the box is not ticked", async () => {
    const { b, user } = await open(true, false);
    await publish(user);
    await screen.findByText(/pushed to main/i);
    expect(b.calls.some((c) => c.method === "postEntryToFediverse")).toBe(false);
  });

  it("publishes even when the post fails, and offers Retry", async () => {
    const { b, user, onPublished } = await open();
    b.fail("postEntryToFediverse", new Error("the server is down"), 1);
    await publish(user);
    expect(await screen.findByText(/not posted yet/i)).toBeTruthy();
    expect(screen.getByText(/the server is down/)).toBeTruthy();
    expect(screen.getByText(/pushed to main/i)).toBeTruthy();
    expect(onPublished).toHaveBeenCalledTimes(1);
    await user.click(screen.getByRole("button", { name: /retry/i }));
    expect(await screen.findByText(/posted to the fediverse/i)).toBeTruthy();
    await waitFor(() =>
      expect(b.calls.filter((c) => c.method === "postEntryToFediverse")).toHaveLength(2),
    );
    expect(within(screen.getByRole("dialog")).queryByText(/not posted yet/i)).toBeNull();
  });

  it("says the post was not made when the publish is queued offline", async () => {
    const { b, user } = await open();
    b.setOffline(true); // the connection dropped: the publish is queued
    await publish(user);
    expect(await screen.findByText("Waiting for a connection")).toBeTruthy();
    expect(screen.getByText(/won't be posted to the fediverse yet/i)).toBeTruthy();
    expect(b.calls.some((c) => c.method === "postEntryToFediverse")).toBe(false);
  });

  it("says nothing about the fediverse when the box was not ticked and the publish is queued", async () => {
    const { b, user } = await open(true, false);
    b.setOffline(true);
    await publish(user);
    expect(await screen.findByText("Waiting for a connection")).toBeTruthy();
    expect(screen.queryByText(/fediverse yet/i)).toBeNull();
  });
});
