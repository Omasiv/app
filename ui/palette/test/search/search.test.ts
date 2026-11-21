import { describe, expect, it } from "vitest";
import {
  parseQuery,
  rank,
  visibleWhenEmpty,
  wanted,
  type PaletteItem,
  type PaletteSource,
} from "../../src";

const item = (title: string): PaletteItem => ({ id: title, title, run: () => {} });
const src = (id: string, extra: Partial<PaletteSource> = {}): PaletteSource => ({
  id,
  title: id,
  items: [],
  ...extra,
});

describe("parseQuery", () => {
  it("takes a prefix only as the first character", () => {
    expect(parseQuery(">  new")).toEqual({ prefix: ">", text: "new" });
    expect(parseQuery("@dark")).toEqual({ prefix: "@", text: "dark" });
    expect(parseQuery("a>b")).toEqual({ prefix: null, text: "a>b" });
    expect(parseQuery("  plain ")).toEqual({ prefix: null, text: "plain" });
  });
});

describe("rank", () => {
  const items = [item("Notes, explained"), item("Writing in plain text"), item("Darkroom")];
  it("ranks fuzzy matches and drops non-matches", () => {
    // "explained" contains "plain" too, but a whole word ranks first.
    expect(rank(items, "plain", 5).map((r) => r.item.title)).toEqual([
      "Writing in plain text",
      "Notes, explained",
    ]);
  });
  it("marks the matched letters as ranges", () => {
    expect(rank(items, "plain", 5)[0].highlight).toEqual([[11, 16]]);
  });
  it("caps at the limit", () => {
    const many = Array.from({ length: 9 }, (_, i) => item(`Post ${i}`));
    expect(rank(many, "post", 3)).toHaveLength(3);
  });
  it("with no text keeps order, no highlights, capped", () => {
    expect(rank(items, "", 2)).toEqual([
      { item: items[0], highlight: [] },
      { item: items[1], highlight: [] },
    ]);
  });
});

describe("which sources show", () => {
  it("> only actions, @ only @ sources, otherwise all", () => {
    const actions = src("actions");
    const sites = src("sites", { prefix: "@" });
    const entries = src("entries");
    expect([actions, sites, entries].filter((s) => wanted(s, ">")).map((s) => s.id)).toEqual([
      "actions",
    ]);
    expect([actions, sites, entries].filter((s) => wanted(s, "@")).map((s) => s.id)).toEqual([
      "sites",
    ]);
    expect([actions, sites, entries].filter((s) => wanted(s, null)).map((s) => s.id)).toEqual([
      "actions",
      "sites",
      "entries",
    ]);
  });
  it("before typing, only emptyQuery sources", () => {
    expect(visibleWhenEmpty(src("entries"), "")).toBe(false);
    expect(visibleWhenEmpty(src("goto", { emptyQuery: true }), "")).toBe(true);
    expect(visibleWhenEmpty(src("entries"), "h")).toBe(true);
  });
});
