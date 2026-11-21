import { describe, expect, it } from "vitest";
import { diffFields } from "../../../src/content/review";

describe("diffFields", () => {
  it("lists only changed fields, in file order", () => {
    const before = { title: "A", tags: ["writing", "markdown"], draft: true, date: "2026-01-01" };
    const after = {
      title: "A",
      tags: ["writing", "markdown", "git", "tools"],
      draft: false,
      date: "2026-01-01",
    };
    expect(diffFields(before, after, ["title", "tags", "draft", "date"])).toEqual([
      { key: "tags", before: "writing, markdown", after: "writing, markdown, git, tools" },
      { key: "draft", before: "true", after: "false" },
    ]);
  });

  it("a field that appears or disappears shows a dash on the empty side", () => {
    expect(diffFields({}, { series: "Tools I use" }, ["series"])).toEqual([
      { key: "series", before: "—", after: "Tools I use" },
    ]);
    expect(diffFields({ series: "X" }, {}, ["series"])).toEqual([
      { key: "series", before: "X", after: "—" },
    ]);
  });

  it("fields missing from the key list follow it", () => {
    expect(diffFields({ a: 1 }, { a: 2, z: 3 }, ["a"]).map((d) => d.key)).toEqual(["a", "z"]);
  });

  it("nested values are shown as compact JSON", () => {
    expect(diffFields({ cover: { src: "a.jpg" } }, { cover: { src: "b.jpg" } }, ["cover"])).toEqual(
      [{ key: "cover", before: '{"src":"a.jpg"}', after: '{"src":"b.jpg"}' }],
    );
  });

  it("identical objects with a different key order are not a change", () => {
    expect(diffFields({ o: { a: 1, b: 2 } }, { o: { b: 2, a: 1 } }, ["o"])).toEqual([]);
  });
});
