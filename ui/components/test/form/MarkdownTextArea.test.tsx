import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { Button, MarkdownTextArea } from "../../src";
import { renderThemed } from "../support/render";

function Sample({ initial = "", onChange }: { initial?: string; onChange?(v: string): void }) {
  const [value, setValue] = useState(initial);
  return (
    <MarkdownTextArea
      label="Post"
      value={value}
      onChange={(v) => {
        setValue(v);
        onChange?.(v);
      }}
    />
  );
}

function box() {
  return screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Post" });
}

describe("MarkdownTextArea", () => {
  it("has a labelled formatting toolbar above the box", () => {
    renderThemed(<Sample />);
    const bar = screen.getByRole("toolbar", { name: "Formatting" });
    for (const name of ["Bold", "Italic", "Code", "Link", "Heading", "Bulleted list", "Quote"]) {
      expect(bar.querySelector(`[aria-label="${name}"]`)).toBeTruthy();
    }
    expect(screen.getByRole("textbox", { name: "Post" })).toBeTruthy();
  });

  it("shows the shortcut in each tooltip", () => {
    renderThemed(<Sample />);
    expect(screen.getByRole("button", { name: "Bold" }).getAttribute("title")).toMatch(
      /^Bold \((⌘|Ctrl\+)B\)$/,
    );
    expect(screen.getByRole("button", { name: "Code" }).getAttribute("title")).toBe("Code");
  });

  it("wraps the selection with the Bold button", async () => {
    renderThemed(<Sample initial="hello" />);
    const input = box();
    input.setSelectionRange(0, 5);
    await userEvent.click(screen.getByRole("button", { name: "Bold" }));
    expect(input.value).toBe("**hello**");
    expect([input.selectionStart, input.selectionEnd]).toEqual([2, 7]);
  });

  it("applies Cmd/Ctrl+B and +I from the field", () => {
    renderThemed(<Sample initial="word" />);
    const input = box();
    input.setSelectionRange(0, 4);
    fireEvent.keyDown(input, { key: "b", ctrlKey: true });
    expect(input.value).toBe("**word**");
    input.setSelectionRange(2, 6);
    fireEvent.keyDown(input, { key: "i", metaKey: true });
    expect(input.value).toBe("***word***");
  });

  it("inserts a link with the url selected on Cmd/Ctrl+K", () => {
    renderThemed(<Sample />);
    const input = box();
    fireEvent.keyDown(input, { key: "k", ctrlKey: true });
    expect(input.value).toBe("[text](url)");
    expect([input.selectionStart, input.selectionEnd]).toEqual([7, 10]);
  });

  it("continues a bulleted list on Enter, and ends it on an empty item", async () => {
    renderThemed(<Sample />);
    const input = box();
    await userEvent.type(input, "- a{Enter}");
    expect(input.value).toBe("- a\n- ");
    await userEvent.type(input, "{Enter}");
    expect(input.value).toBe("- a\n");
  });

  it("does not trap Tab in the field", async () => {
    renderThemed(
      <>
        <Sample />
        <Button>After</Button>
      </>,
    );
    box().focus();
    await userEvent.tab();
    expect(document.activeElement?.textContent).toBe("After");
  });

  it("reports changes through onChange", async () => {
    const onChange = vi.fn();
    renderThemed(<Sample onChange={onChange} />);
    await userEvent.type(box(), "ok");
    expect(onChange).toHaveBeenLastCalledWith("ok");
  });

  it("is read-only: the toolbar is off and shortcuts do nothing", () => {
    renderThemed(<MarkdownTextArea label="Post" value="kept" onChange={() => {}} readOnly />);
    expect(screen.getByRole("button", { name: "Bold" })).toHaveProperty("disabled", true);
    fireEvent.keyDown(box(), { key: "b", ctrlKey: true });
    expect(box().value).toBe("kept");
  });
});
