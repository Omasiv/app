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

describe("rank with aliases", () => {
  const create: PaletteItem = {
    ...item("Create note"),
    aliases: ["new note", "add note", "quick note"],
  };
  const pad: PaletteItem = { ...item("Write to Scratchpad"), aliases: ["new scratchpad", "jot"] };
  const items = [create, pad, item("Library Notes")];

  it("finds a row by an alias and marks nothing in the title", () => {
    const [hit] = rank(items, "new note", 5);
    expect(hit.item.id).toBe("Create note");
    expect(hit.highlight).toEqual([]);
  });
  it("finds the other row by its own alias", () => {
    expect(rank(items, "new scratchpad", 5)[0].item.id).toBe("Write to Scratchpad");
    expect(rank(items, "jot", 5)[0].item.id).toBe("Write to Scratchpad");
  });
  it("still marks the title when the title matches", () => {
    const [hit] = rank(items, "create", 5);
    expect(hit.item.id).toBe("Create note");
    expect(hit.highlight).toEqual([[0, 6]]);
  });
  it("lists a row once, even when the title and several aliases match", () => {
    const hits = rank(items, "note", 5).filter((r) => r.item.id === "Create note");
    expect(hits).toHaveLength(1);
  });
  it("ranks a title match above an alias-only match of the same word", () => {
    const ids = rank(items, "notes", 5).map((r) => r.item.id);
    expect(ids[0]).toBe("Library Notes");
  });
  it("does not match text no title or alias holds", () => {
    expect(rank(items, "zebra", 5)).toEqual([]);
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
