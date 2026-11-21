import { describe, expect, it } from "vitest";
import { renderMarkdown } from "../../src/preview/render";

describe("renderMarkdown", () => {
  it("renders Markdown", () => {
    expect(renderMarkdown("# Hi")).toContain("<h1");
    expect(renderMarkdown("| a | b |\n|---|---|\n| 1 | 2 |")).toContain("<table");
  });
  it("removes scripts and handlers", () => {
    const out = renderMarkdown(
      '<script>alert(1)</script>\n\n<img src=x onerror=alert(1)>\n\n<a href="x" onclick="alert(1)">a</a>',
    );
    expect(out).not.toMatch(/<script/i);
    expect(out).not.toMatch(/onerror/i);
    expect(out).not.toMatch(/onclick/i);
  });
  it("removes javascript: links", () => {
    expect(renderMarkdown("[x](javascript:alert(1))")).not.toMatch(/javascript:/i);
  });
  it("does not render iframes or forms", () => {
    const out = renderMarkdown('<iframe src="https://evil.example"></iframe><form><input></form>');
    expect(out).not.toMatch(/<iframe|<form|<input/i);
  });
});
