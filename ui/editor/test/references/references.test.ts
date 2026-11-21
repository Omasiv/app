import { describe, expect, it } from "vitest";
import { formatLink, formatQuote, type Reference } from "../../src/references/references";

const r: Reference = { id: "1", title: "T", url: "https://x", site: "x" };

describe("formatLink", () => {
  it("links the article and escapes brackets in the title", () => {
    expect(formatLink({ ...r, title: "A [b]" }, false)).toBe("[A \\[b\\]](https://x)");
  });
  it("links the discussion on request", () => {
    expect(formatLink({ ...r, discussion: "https://news.ycombinator.com/item?id=1" }, true)).toBe(
      "[T](https://news.ycombinator.com/item?id=1)",
    );
  });
  it("falls back to the article when there is no discussion", () => {
    expect(formatLink(r, true)).toBe("[T](https://x)");
  });
});

describe("formatQuote", () => {
  it("keeps paragraphs in one blockquote with the attribution", () => {
    expect(formatQuote("one\n\ntwo", r)).toBe("> one\n>\n> two\n>\n> — [T](https://x)\n");
  });
  it("escapes line starts that would turn into headings or nested quotes", () => {
    expect(formatQuote("# not a heading", r).startsWith("> \\# not a heading")).toBe(true);
    expect(formatQuote("> nested", r).startsWith("> \\> nested")).toBe(true);
  });
  it("escapes lines that would make the line above a heading", () => {
    expect(formatQuote("Foo\n---", r)).toBe("> Foo\n> \\---\n>\n> — [T](https://x)\n");
    expect(formatQuote("Foo\n===", r)).toBe("> Foo\n> \\===\n>\n> — [T](https://x)\n");
  });
  it("trims trailing spaces and surrounding blank lines", () => {
    expect(formatQuote("\n  one  \ntwo   \n\n", r)).toBe("> one\n> two\n>\n> — [T](https://x)\n");
  });
});
