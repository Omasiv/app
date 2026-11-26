import { describe, expect, it } from "vitest";
import { render, waitFor } from "@testing-library/react";
import { CodeBlock } from "../../src/code/CodeBlock";

describe("CodeBlock", () => {
  it.each([
    ["rss.xml.ts", "const title: string = 'Feed';\nexport { title };\n", ".hl-kw"],
    ["FEED.JSON", '{"title": "Feed",\n"limit": 20}\n', ".hl-str"],
    ["feed.xml", "<rss>\n<channel />\n</rss>\n", ".hl-tag"],
  ])("colours %s by its final extension without changing source", async (file, code, token) => {
    const { container } = render(<CodeBlock file={file} code={code} />);
    expect(container.querySelector("code")!.textContent).toBe(code);
    await waitFor(() => expect(container.querySelector(token)).not.toBeNull());
    expect(container.querySelector("code")!.textContent).toBe(code);
  });

  it("shows unknown extensions as plain source, including blank lines", () => {
    const code = "first\n\nlast\n";
    const { container } = render(<CodeBlock file="feed.unknown" code={code} />);
    expect(container.querySelector("code")!.textContent).toBe(code);
    expect(container.querySelector("code span")).toBeNull();
  });

  it("clears old highlighting when the file and source change", async () => {
    const { container, rerender } = render(<CodeBlock file="feed.ts" code="const x = 1" />);
    await waitFor(() => expect(container.querySelector(".hl-kw")).not.toBeNull());
    rerender(<CodeBlock file="feed.txt" code={"plain\nsource"} />);
    expect(container.querySelector("code")!.textContent).toBe("plain\nsource");
    expect(container.querySelector("code span")).toBeNull();
  });
});
