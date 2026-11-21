import { describe, expect, it } from "vitest";
import { createFakeBridge, sampleSeed } from "./fakeBridge";

describe("the fake bridge's Reader", () => {
  it("follows a feed, lists, reads and unfollows", async () => {
    const b = createFakeBridge({
      ...sampleSeed(),
      feeds: {
        "https://a.example/feed": {
          title: "A",
          items: [
            { id: "1", title: "One", published: "2026-11-19T00:00:00Z" },
            { id: "2", title: "Two", published: "2026-11-18T00:00:00Z" },
          ],
        },
      },
    });
    await expect(b.discoverFeeds("https://nope.example")).rejects.toThrow(/no feed/);
    const s = await b.subscribe({ kind: "feed", url: "https://a.example/feed", folder: "Dev" });
    expect(s.unread).toBe(2);
    expect((await b.getReaderRepo()).set).toBe(true);
    expect((await b.listFeedItems()).map((i) => i.title)).toEqual(["One", "Two"]);
    await b.markFeedItem(s.id, "1", true);
    expect((await b.listFeedSources())[0]!.unread).toBe(1);
    await b.markFeedsRead("", "Dev");
    expect(await b.listFeedItems({ unreadOnly: true })).toHaveLength(0);
    await b.unsubscribe(s.id);
    expect(await b.listFeedSources()).toHaveLength(0);
  });
});
