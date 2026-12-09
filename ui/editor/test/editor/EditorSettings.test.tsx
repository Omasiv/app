import { describe, expect, it, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MarkdownEditor } from "../../src/editor/MarkdownEditor";
import { EDITOR_PREF_DEFAULTS, type EditorPrefs } from "../../src/editor/editorPrefs";

const prefs = (over: Partial<EditorPrefs> = {}): EditorPrefs => ({
  ...EDITOR_PREF_DEFAULTS,
  lineNumbers: "always",
  ...over,
});

const wrapOf = (container: HTMLElement) => container.querySelector<HTMLElement>(".pe-editor-wrap")!;

/** Renders the editor with its cog wired to `onPrefsChange`. */
function editor(p: EditorPrefs, extra: Partial<Parameters<typeof MarkdownEditor>[0]> = {}) {
  const onPrefsChange = vi.fn();
  const result = render(
    <MarkdownEditor
      value={"one\n\ntwo\n\nthree"}
      readOnly={false}
      onChange={() => undefined}
      prefs={p}
      onPrefsChange={onPrefsChange}
      {...extra}
    />,
  );
  return { ...result, onPrefsChange };
}

describe("the editor's settings from its cog", () => {
  it("lists the size, line numbers and three switches, and reports each change in full", async () => {
    const user = userEvent.setup();
    const { onPrefsChange } = editor(prefs());
    await user.click(screen.getByRole("button", { name: "Editor settings" }));
    expect(screen.getByRole("combobox", { name: "Font size" })).toBeTruthy();

    await user.selectOptions(screen.getByRole("combobox", { name: "Line numbers" }), "hover");
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ lineNumbers: "hover" }));

    await user.selectOptions(screen.getByRole("combobox", { name: "Line numbers" }), "focus");
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ lineNumbers: "focus" }));

    await user.selectOptions(screen.getByRole("combobox", { name: "Font size" }), "19");
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ size: 19 }));

    await user.click(screen.getByRole("button", { name: "Font family" }));
    await user.click(screen.getByRole("option", { name: "Mono" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ family: "mono" }));

    await user.click(screen.getByRole("switch", { name: "Wrap lines" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ wrap: false }));
    await user.click(screen.getByRole("switch", { name: "Spell check" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ spellcheck: false }));
    const focus = screen.getByText("Focus mode").closest<HTMLElement>(".pe-menu-group")!;
    expect(within(focus).getByRole("switch", { name: "Dim other paragraphs" })).toBeTruthy();
    await user.click(screen.getByRole("switch", { name: "Dim other paragraphs" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ dimOthers: false }));

    const status = screen.getByText("Status line").closest<HTMLElement>(".pe-menu-group")!;
    await user.click(within(status).getByRole("switch", { name: "Word count" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ showWords: false }));
    await user.click(within(status).getByRole("switch", { name: "Reading time" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ showReadingTime: false }));
  });

  it("fades the side that has text out of view, as the line is scrolled", () => {
    const { container } = editor(prefs({ wrap: false }));
    const scroller = container.querySelector<HTMLElement>(".cm-scroller")!;
    const wrapper = wrapOf(container);
    Object.defineProperty(scroller, "scrollWidth", { configurable: true, value: 1000 });
    Object.defineProperty(scroller, "clientWidth", { configurable: true, value: 300 });

    scroller.scrollLeft = 0;
    scroller.dispatchEvent(new Event("scroll"));
    expect(wrapper.dataset.more).toBe("right");

    scroller.scrollLeft = 350;
    scroller.dispatchEvent(new Event("scroll"));
    expect(wrapper.dataset.more).toBe("both");

    scroller.scrollLeft = 700;
    scroller.dispatchEvent(new Event("scroll"));
    expect(wrapper.dataset.more).toBe("left");

    scroller.scrollTop = 40;
    scroller.dispatchEvent(new Event("scroll"));
    expect(wrapper.dataset.moreY).toBe("top");
    scroller.scrollTop = 0;
    scroller.dispatchEvent(new Event("scroll"));
    expect(wrapper.dataset.moreY).toBe("none");
  });

  it("offers the fonts installed on the computer after the built-in faces", async () => {
    const user = userEvent.setup();
    const { onPrefsChange } = editor(prefs(), { installedFonts: ["Avenir Next", "Charter Pro"] });
    await user.click(screen.getByRole("button", { name: "Editor settings" }));
    await user.click(screen.getByRole("button", { name: "Font family" }));
    await user.click(screen.getByRole("option", { name: "Avenir Next" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ family: "installed:Avenir Next" }));
  });

  it("has no cog when the host does not keep the settings", () => {
    render(<MarkdownEditor value="one" readOnly={false} onChange={() => undefined} />);
    expect(screen.queryByRole("button", { name: "Editor settings" })).toBeNull();
  });

  it("sets the writing text's size through a variable on the editor", () => {
    const { container } = editor(prefs({ size: 21 }));
    expect(wrapOf(container).style.getPropertyValue("--editor-size")).toBe("21px");
  });

  it("shows the line numbers always, fades them on hover, or hides them, keeping the column", () => {
    const { container, rerender } = editor(prefs({ lineNumbers: "always" }));
    expect(wrapOf(container).getAttribute("data-line-numbers")).toBe("always");
    expect(container.querySelector(".cm-gutters")).not.toBeNull();

    rerender(
      <MarkdownEditor
        value="one"
        readOnly={false}
        onChange={() => undefined}
        prefs={prefs({ lineNumbers: "hover" })}
      />,
    );
    expect(wrapOf(container).getAttribute("data-line-numbers")).toBe("hover");
    expect(container.querySelector(".cm-gutters")).not.toBeNull();

    rerender(
      <MarkdownEditor
        value="one"
        readOnly={false}
        onChange={() => undefined}
        prefs={prefs({ lineNumbers: "never" })}
      />,
    );
    expect(wrapOf(container).getAttribute("data-line-numbers")).toBe("never");
    // The column stays, so the text keeps its place; CSS hides the numbers.
    expect(container.querySelector(".cm-gutters")).not.toBeNull();
  });

  it("wraps long lines, or lets them run on when wrapping is off", () => {
    const { container, unmount } = editor(prefs({ wrap: true }));
    expect(container.querySelector(".cm-lineWrapping")).not.toBeNull();
    unmount();

    const off = editor(prefs({ wrap: false }));
    expect(off.container.querySelector(".cm-lineWrapping")).toBeNull();
    expect(wrapOf(off.container).getAttribute("data-wrap")).toBe("off");
  });

  it("turns spellcheck off on the text", () => {
    const { container } = editor(prefs({ spellcheck: false }));
    expect(container.querySelector(".cm-content")?.getAttribute("spellcheck")).toBe("false");
  });

  it("dims the other paragraphs in focus mode only when that is on", () => {
    const on = editor(prefs({ dimOthers: true }), { focus: true });
    expect(on.container.querySelector(".cm-dim")).not.toBeNull();
    on.unmount();

    const off = editor(prefs({ dimOthers: false }), { focus: true });
    expect(off.container.querySelector(".cm-dim")).toBeNull();
  });
});
