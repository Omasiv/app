import { describe, expect, it } from "vitest";
import { outline } from "../../src/outline/outline";

describe("outline", () => {
  it("lists ATX headings with level, text and 1-based line", () => {
    const md = "# One\n\ntext\n\n## Two ##\n### Three {#custom}\n";
    expect(outline(md)).toEqual([
      { level: 1, text: "One", line: 1 },
      { level: 2, text: "Two", line: 5 },
      { level: 3, text: "Three", line: 6 },
    ]);
  });
  it("reads setext headings", () => {
    expect(outline("Title\n=====\n\nSub\n---\n")).toEqual([
      { level: 1, text: "Title", line: 1 },
      { level: 2, text: "Sub", line: 4 },
    ]);
  });
  it("skips code fences and HTML comments", () => {
    const md = "```\n# not a heading\n```\n~~~\n# nor this\n~~~\n<!--\n# nor this\n-->\n# Real\n";
    expect(outline(md)).toEqual([{ level: 1, text: "Real", line: 10 }]);
  });
  it("does not treat a horizontal rule after a blank line as a setext underline", () => {
    expect(outline("para\n\n---\n\nmore")).toEqual([]);
  });
  it("needs a space after the hashes and allows up to three of indent", () => {
    expect(outline("#nospace\n   # Indented\n    # code\n####### seven")).toEqual([
      { level: 1, text: "Indented", line: 2 },
    ]);
  });
  it("strips emphasis, code and link syntax from the text", () => {
    expect(outline("## A **bold** `code` [link](http://x)")).toEqual([
      { level: 2, text: "A bold code link", line: 1 },
    ]);
  });
  it("keeps the line numbers when the body starts after frontmatter", () => {
    expect(outline("# H", 5)).toEqual([{ level: 1, text: "H", line: 5 }]);
  });
  it("is empty for no headings", () => {
    expect(outline("")).toEqual([]);
  });
});
