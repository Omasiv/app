import { describe, expect, it } from "vitest";
import type { Bridge } from "@omasiv/bridge";
import { pageOfNode } from "../../src/maps/nodePage";
import { MAP_WORDS as W } from "../../src/maps/words";

const bridge = (schema: () => Promise<unknown>) =>
  ({
    getSchema: schema,
  }) as unknown as Bridge;

const posts = { name: "posts", path: "content/posts" };
const ok = bridge(async () => ({ collections: [posts] }));

describe("pageOfNode", () => {
  it("opens a note and a saved item without reading the site", async () => {
    const never = bridge(async () => {
      throw new Error("should not be read");
    });
    expect(await pageOfNode(never, "note:n1")).toEqual({ kind: "library-notes", noteId: "n1" });
    expect(await pageOfNode(never, "saved:s1")).toEqual({ kind: "library", item: "s1" });
  });

  it("opens an entry in the collection that holds its folder", async () => {
    expect(await pageOfNode(ok, "entry:site1:content/posts/hello.md")).toEqual({
      kind: "entry",
      siteId: "site1",
      ref: { collection: "posts", path: "content/posts/hello.md" },
    });
  });

  it("has no screen for a link or any other kind of node", async () => {
    expect(await pageOfNode(ok, "url:https://example.com")).toBeNull();
    expect(await pageOfNode(ok, "tag:go")).toBeNull();
    expect(await pageOfNode(ok, "plan:p1")).toBeNull();
  });

  it("says the key is bad when an entry key has no site", async () => {
    await expect(pageOfNode(ok, "entry:nosite")).rejects.toThrow(W.openFailed);
  });

  it("says there is no collection when the entry sits outside every one", async () => {
    await expect(pageOfNode(ok, "entry:site1:elsewhere/x.md")).rejects.toThrow(W.openNoCollection);
  });

  it("lets a failed schema read through as it is", async () => {
    const down = bridge(async () => {
      throw new Error("site unreachable");
    });
    await expect(pageOfNode(down, "entry:site1:content/posts/hello.md")).rejects.toThrow(
      "site unreachable",
    );
  });
});
