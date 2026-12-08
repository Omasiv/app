import { describe, expect, it } from "vitest";
import type { Collection, Field } from "@omasiv/bridge";
import { linkedFrom } from "../../src/settings/collectionRefs";

const col = (name: string, fields: Field[]): Collection => ({
  name,
  path: `content/${name}`,
  filename: "{slug}.md",
  format: "yaml-frontmatter",
  fields,
});

describe("linkedFrom", () => {
  const list = [
    col("writing", [{ name: "title", type: "string" }]),
    col("projects", [
      { name: "series", type: "relation", to: "writing" },
      { name: "more", type: "list", of: "relation", to: "writing" },
      { name: "data", type: "ref", file: "data/writing.yml", to: "writing" },
      { name: "other", type: "relation", to: "pages" },
      { name: "meta", type: "object", fields: [{ name: "w", type: "relation", to: "writing" }] },
    ]),
    col("pages", [{ name: "self", type: "relation", to: "pages" }]),
  ];
  it("lists relation fields that point at the collection", () => {
    expect(linkedFrom("writing", list)).toEqual([
      { collection: "projects", field: "series" },
      { collection: "projects", field: "more" },
      { collection: "projects", field: "meta.w" },
    ]);
  });
  it("ignores ref fields and other targets, and includes a collection's own relation", () => {
    expect(linkedFrom("pages", list)).toEqual([
      { collection: "projects", field: "other" },
      { collection: "pages", field: "self" },
    ]);
    expect(linkedFrom("nope", list)).toEqual([]);
    // A link to another name is excluded; a link to "writing" is included.
    expect(linkedFrom("pages", list).some((l) => l.field === "series")).toBe(false);
    expect(linkedFrom("writing", list).some((l) => l.field === "series")).toBe(true);
  });
});
