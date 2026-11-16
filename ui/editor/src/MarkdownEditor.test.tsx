import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MarkdownEditor } from "./MarkdownEditor";
import { Preview } from "./Preview";

describe("MarkdownEditor", () => {
  it("shows the text and does not change it on mount", () => {
    const onChange = vi.fn();
    render(<MarkdownEditor value={"# Title\n\nBody"} readOnly={false} onChange={onChange} />);
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("# Title");
    expect(onChange).not.toHaveBeenCalled();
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

describe("Preview", () => {
  it("renders sanitised HTML", () => {
    const { container } = render(<Preview source={"## Sub\n\n<img src=x onerror=alert(1)>"} />);
    expect(container.querySelector("h2")?.textContent).toBe("Sub");
    expect(container.innerHTML).not.toMatch(/onerror/);
  });
});
