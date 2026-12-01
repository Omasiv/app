import { describe, expect, it } from "vitest";
import { parseScreen, screenPath, type Screen } from "../../src/shell";

const screens: Screen[] = [
  { kind: "loading" },
  { kind: "home" },
  { kind: "onboarding", step: "sign-in" },
  { kind: "onboarding", step: "add-site", fromSettings: "s 1" },
  { kind: "collection", siteId: "s1", collection: "posts" },
  {
    kind: "collection",
    siteId: "s1",
    collection: "posts",
    term: { field: "tags", value: "a/b & c" },
  },
  { kind: "new-entry", siteId: "s1", collection: "posts" },
  {
    kind: "entry",
    siteId: "s1",
    ref: { collection: "posts", path: "content/posts/héllo world.md" },
  },
  { kind: "overview", siteId: "s1" },
  { kind: "media", siteId: "s1" },
  { kind: "taxonomies", siteId: "s1" },
  { kind: "drafts", siteId: "s1" },
  { kind: "health", siteId: "s1" },
  { kind: "deploys", siteId: "s1" },
  { kind: "file", siteId: "s1", name: "site" },
  { kind: "library" },
  { kind: "library", item: "https://x.test/a?b=1" },
  { kind: "library", filter: "nocopy" },
  { kind: "library", item: "x", filter: "hn" },
  { kind: "library-notes" },
  { kind: "library-notes", noteId: "note id" },
  { kind: "library-scratchpad" },
  { kind: "library-maps" },
  { kind: "library-maps", create: true },
  { kind: "library-map", mapId: "map id" },
  { kind: "reader" },
  { kind: "reader", all: true },
  { kind: "reader", source: "src-1", item: "a b" },
  { kind: "reader", folder: "Dev", all: true, item: "1" },
  { kind: "explore" },
  { kind: "explore", source: "topic-photography" },
  { kind: "settings", siteId: "s/1", tab: "collections" },
  { kind: "settings", siteId: "s1", tab: "appearance" },
  { kind: "settings", siteId: "", tab: "library" },
  { kind: "settings", siteId: "", tab: "git" },
  { kind: "settings", siteId: "s1", tab: "storage" },
  { kind: "settings", siteId: "s1", tab: "atproto" },
  { kind: "settings", siteId: "s1", tab: "fediverse" },
  { kind: "settings", siteId: "s1", tab: "micropub" },
  { kind: "settings", siteId: "s1", tab: "devto" },
  { kind: "settings", siteId: "s1", tab: "deploy-hosts" },
];

describe("routes", () => {
  for (const s of screens) {
    it(`round-trips ${JSON.stringify(s)}`, () => {
      const url = new URL(screenPath(s), "http://x");
      expect(parseScreen(url.pathname, url.search)).toEqual(s);
    });
  }
  it("keeps Home and sites apart", () => {
    expect(screenPath({ kind: "home" })).toBe("/home");
    expect(screenPath({ kind: "drafts", siteId: "s1" })).toMatch(/^\/sites\/s1\//);
  });
  it("treats unknown addresses as loading", () => {
    for (const p of [
      "/",
      "/nope",
      "/sites",
      "/sites/s1",
      "/sites/s1/settings/bogus",
      "/sites/s1/settings/services",
      "/sites/s1/entry",
      "/library/maps/x/y",
    ]) {
      expect(parseScreen(p)).toEqual({ kind: "loading" });
    }
  });
});
