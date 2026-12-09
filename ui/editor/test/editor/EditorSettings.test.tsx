import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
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
    expect(screen.getByRole("combobox", { name: "Text size" })).toBeTruthy();

    await user.selectOptions(screen.getByRole("combobox", { name: "Line numbers" }), "hover");
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ lineNumbers: "hover" }));

    await user.selectOptions(screen.getByRole("combobox", { name: "Text size" }), "19");
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ size: 19 }));

    await user.click(screen.getByRole("switch", { name: "Wrap lines" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ wrap: false }));
    await user.click(screen.getByRole("switch", { name: "Spellcheck" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ spellcheck: false }));
    await user.click(screen.getByRole("switch", { name: "Dim others" }));
    expect(onPrefsChange).toHaveBeenLastCalledWith(prefs({ dimOthers: false }));
  });

  it("has no cog when the host does not keep the settings", () => {
    render(<MarkdownEditor value="one" readOnly={false} onChange={() => undefined} />);
    expect(screen.queryByRole("button", { name: "Editor settings" })).toBeNull();
  });

  it("sets the writing text's size through a variable on the editor", () => {
    const { container } = editor(prefs({ size: 21 }));
    expect(wrapOf(container).style.getPropertyValue("--editor-size")).toBe("21px");
  });

  it("shows the line numbers always, fades them on hover, or leaves them out", () => {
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
    expect(container.querySelector(".cm-gutters")).toBeNull();
  });

  it("wraps long lines, or lets them run on when wrapping is off", () => {
    const { container, unmount } = editor(prefs({ wrap: true }));
    expect(container.querySelector(".cm-lineWrapping")).not.toBeNull();
    unmount();

    const off = editor(prefs({ wrap: false }));
    expect(off.container.querySelector(".cm-lineWrapping")).toBeNull();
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
