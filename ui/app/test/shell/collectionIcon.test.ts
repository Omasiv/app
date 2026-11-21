import { describe, expect, it } from "vitest";
import { collectionIcon } from "../../src/shell/collectionIcon";

const c = (name: string, fields: Array<[string, string]> = [], label?: string) => ({
  name,
  label,
  fields: fields.map(([n, type]) => ({ name: n, type })) as never,
});

describe("collectionIcon", () => {
  it("reads the name: the sidebar from the screenshot", () => {
    expect(collectionIcon(c("writing"))).toBe("pen");
    expect(collectionIcon(c("projects"))).toBe("folder");
    expect(collectionIcon(c("notes"))).toBe("note");
    expect(collectionIcon(c("now"))).toBe("clock");
    expect(collectionIcon(c("references"))).toBe("library");
    expect(collectionIcon(c("work"))).toBe("briefcase");
  });

  it("uses the label too, and ignores case, plurals and separators", () => {
    expect(collectionIcon(c("col1", [], "Blog Posts"))).toBe("pen");
    expect(collectionIcon(c("speaking-events"))).toBe("calendar");
    expect(collectionIcon(c("Authors"))).toBe("person");
    expect(collectionIcon(c("stories"))).toBe("pen");
  });

  it("falls back to what the entries are made of", () => {
    expect(
      collectionIcon(
        c("zzz", [
          ["title", "string"],
          ["published", "date"],
        ]),
      ),
    ).toBe("pen");
    expect(collectionIcon(c("zzz", [["src", "image"]]))).toBe("media");
    expect(collectionIcon(c("zzz", [["url", "string"]]))).toBe("link");
    expect(collectionIcon(c("zzz", [["title", "string"]]))).toBe("doc");
  });

  it("a name beats the fields", () => {
    expect(collectionIcon(c("notes", [["when", "date"]]))).toBe("note");
  });
});
