import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MarkdownEditor } from "../../src/editor/MarkdownEditor";
import { Preview } from "../../src/preview/Preview";

describe("MarkdownEditor", () => {
  it("shows the text and does not change it on mount", () => {
    const onChange = vi.fn();
    render(<MarkdownEditor value={"# Title\n\nBody"} readOnly={false} onChange={onChange} />);
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("# Title");
    expect(onChange).not.toHaveBeenCalled();
  });

  it("highlights the Markdown: marked-up spans, and plain text stays unmarked", () => {
    render(<MarkdownEditor value={"## Heading\n\nplain and **bold** and [a link](https://x.example)"} readOnly={false} onChange={() => {}} />);
    const spans = Array.from(document.querySelectorAll(".cm-line span")).map((e) => e.textContent);
    expect(spans).toEqual(expect.arrayContaining(["##", " Heading", "**", "bold"]));
    expect(spans).toContain("https://x.example");
    expect(spans).not.toContain("plain and ");
  });

  it("the line it jumps to glows for a moment", () => {
    const { rerender } = render(<MarkdownEditor value={"one\ntwo\nthree"} readOnly={false} onChange={() => {}} />);
    expect(document.querySelector(".pe-flash")).toBeNull();
    rerender(<MarkdownEditor value={"one\ntwo\nthree"} readOnly={false} onChange={() => {}} revealLine={{ line: 2 }} />);
    expect(document.querySelector(".pe-flash")?.textContent).toBe("two");
  });

  it("highlights fenced code in the language it names", async () => {
    render(<MarkdownEditor value={"```python\ndef hi():\n    return 1\n```"} readOnly={false} onChange={() => {}} />);
    await waitFor(() => {
      const spans = Array.from(document.querySelectorAll(".cm-line span")).map((e) => e.textContent);
      expect(spans).toEqual(expect.arrayContaining(["def", "return"]));
    });
  });

  it("reports typing", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="Hi" readOnly={false} onChange={onChange} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}!");
    expect(onChange).toHaveBeenLastCalledWith(expect.stringContaining("!"));
  });

  it("read-only cannot be edited", () => {
    render(<MarkdownEditor value="Hi" readOnly onChange={() => {}} />);
    expect(screen.getByRole("textbox", { name: /body/i }).getAttribute("contenteditable")).toBe("false");
  });
});

describe("MarkdownEditor references", () => {
  const source = {
    list: async () => [{ id: "a", title: "Go generics", url: "https://go.dev/a", site: "go.dev" }],
    copy: async () => ({ text: "", highlights: [] }),
  };

  it("has no Reference button without a source", () => {
    render(<MarkdownEditor value="Hi" readOnly={false} onChange={() => {}} />);
    expect(screen.queryByRole("button", { name: "Reference" })).toBeNull();
  });

  it("inserts a link from the picker at the cursor", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="See " readOnly={false} onChange={onChange} references={source} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}");
    await user.click(screen.getByRole("button", { name: "Reference" }));
    await user.click(await screen.findByText("Go generics"));
    await user.click(screen.getByRole("button", { name: "Insert link" }));
    expect(onChange).toHaveBeenLastCalledWith("See [Go generics](https://go.dev/a)");
    expect(screen.queryByRole("dialog", { name: /reference/i })).toBeNull();
  });

  it("starts a quote on its own paragraph when the cursor is mid-line", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    const quoting = { ...source, copy: async () => ({ text: "", highlights: ["A passage."] }) };
    render(<MarkdownEditor value="Some text" readOnly={false} onChange={onChange} references={quoting} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}");
    await user.click(screen.getByRole("button", { name: "Reference" }));
    await user.click(await screen.findByText("Go generics"));
    await user.click(screen.getByRole("button", { name: "Quote" }));
    await user.click(await screen.findByRole("button", { name: /quote highlight/i }));
    expect(onChange).toHaveBeenLastCalledWith("Some text\n\n> A passage.\n>\n> — [Go generics](https://go.dev/a)\n");
  });

  it("opens the picker with Mod-Shift-k", async () => {
    const user = userEvent.setup();
    render(<MarkdownEditor value="" readOnly={false} onChange={() => {}} references={source} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{Shift>}k{/Shift}{/Control}");
    expect(await screen.findByRole("dialog", { name: /reference/i })).toBeTruthy();
  });
});

describe("Preview", () => {
  it("renders sanitised HTML", () => {
    const { container } = render(<Preview source={"## Sub\n\n<img src=x onerror=alert(1)>"} />);
    expect(container.querySelector("h2")?.textContent).toBe("Sub");
    expect(container.innerHTML).not.toMatch(/onerror/);
  });
});

describe("MarkdownEditor revealLine", () => {
  it("puts the cursor at the start of the line and focuses the editor", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value={"a\nb\nc"} readOnly={false} onChange={onChange} revealLine={{ line: 2 }} />);
    await user.keyboard("X");
    expect(onChange).toHaveBeenLastCalledWith("a\nXb\nc");
  });

  it("moves again when asked for the same line with a new request", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    const { rerender } = render(<MarkdownEditor value={"a\nb\nc"} readOnly={false} onChange={onChange} revealLine={{ line: 3 }} />);
    await user.keyboard("{ArrowUp}");
    rerender(<MarkdownEditor value={"a\nb\nc"} readOnly={false} onChange={onChange} revealLine={{ line: 3 }} />);
    await user.keyboard("Y");
    expect(onChange).toHaveBeenLastCalledWith("a\nb\nYc");
  });

  it("clamps a line past the end to the last line", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value={"a\nb"} readOnly={false} onChange={onChange} revealLine={{ line: 99 }} />);
    await user.keyboard("Z");
    expect(onChange).toHaveBeenLastCalledWith("a\nZb");
  });
});

describe("MarkdownEditor formatting", () => {
  it("wraps the selection in bold and takes it off again", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="Hi" readOnly={false} onChange={onChange} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}a{/Control}");
    await user.click(screen.getByRole("button", { name: "Bold" }));
    expect(onChange).toHaveBeenLastCalledWith("**Hi**");
    await user.click(screen.getByRole("button", { name: "Bold" }));
    expect(onChange).toHaveBeenLastCalledWith("Hi");
  });

  it("toggles a heading prefix on the line and makes links", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="Title" readOnly={false} onChange={onChange} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.click(screen.getByRole("button", { name: "Heading" }));
    expect(onChange).toHaveBeenLastCalledWith("## Title");
    await user.click(screen.getByRole("button", { name: "Heading" }));
    expect(onChange).toHaveBeenLastCalledWith("Title");
    await user.keyboard("{Control>}a{/Control}");
    await user.click(screen.getByRole("button", { name: "Link" }));
    expect(onChange).toHaveBeenLastCalledWith("[Title](url)");
  });

  it("has no formatting toolbar when read-only", () => {
    render(<MarkdownEditor value="Hi" readOnly onChange={() => {}} />);
    expect(screen.queryByRole("toolbar", { name: "Formatting" })).toBeNull();
  });

  it("reports the cursor line", async () => {
    const onCursor = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value={"one\ntwo\nthree"} readOnly={false} onChange={() => {}} onCursor={onCursor} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}");
    expect(onCursor).toHaveBeenLastCalledWith(3);
  });
});
