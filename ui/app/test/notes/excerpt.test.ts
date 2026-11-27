import { describe, expect, it } from "vitest";
import { excerptOf } from "../../src/notes/excerpt";

describe("excerptOf", () => {
  it("strips front matter, headings, emphasis, links and code", () => {
    const body =
      "---\ntitle: x\n---\n# Heading\n\nSome **bold** and a [link](http://a.b).\n\n```go\ncode()\n```\n- item one\n> quoted";
    expect(excerptOf(body)).toBe("Heading Some bold and a link. item one quoted");
  });

  it("cuts a long body with an ellipsis", () => {
    const e = excerptOf("word ".repeat(100), 40);
    expect(e.length).toBeLessThanOrEqual(40);
    expect(e.endsWith("…")).toBe(true);
  });

  it("is empty for an empty body", () => {
    expect(excerptOf("")).toBe("");
  });
});
