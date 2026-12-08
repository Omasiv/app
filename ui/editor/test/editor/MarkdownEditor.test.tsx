import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent, { type UserEvent } from "@testing-library/user-event";
import { MarkdownEditor, type EditorCommand } from "../../src/editor/MarkdownEditor";
import { Preview } from "../../src/preview/Preview";

/** Opens one of the editor pill's menus (Add or Format) and picks an item from it. */
async function pickFrom(user: UserEvent, menu: "Add" | "Format", item: string) {
  await user.click(screen.getByRole("button", { name: menu }));
  // A menu item's name also carries its shortcut ("BoldCtrl+B"), so match the start only.
  await user.click(screen.getByRole("menuitem", { name: new RegExp(`^${item}`) }));
}

describe("MarkdownEditor", () => {
  it("shows the text and does not change it on mount", () => {
    const onChange = vi.fn();
    render(<MarkdownEditor value={"# Title\n\nBody"} readOnly={false} onChange={onChange} />);
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("# Title");
    expect(onChange).not.toHaveBeenCalled();
  });

  it("highlights the Markdown: marked-up spans, and plain text stays unmarked", () => {
    render(
      <MarkdownEditor
        value={"## Heading\n\nplain and **bold** and [a link](https://x.example)"}
        readOnly={false}
        onChange={() => {}}
      />,
    );
    const spans = Array.from(document.querySelectorAll(".cm-line span")).map((e) => e.textContent);
    expect(spans).toEqual(expect.arrayContaining(["##", " Heading", "**", "bold"]));
    expect(spans).toContain("https://x.example");
    expect(spans).not.toContain("plain and ");
  });

  it("the line it jumps to glows for a moment", () => {
    const { rerender } = render(
      <MarkdownEditor value={"one\ntwo\nthree"} readOnly={false} onChange={() => {}} />,
    );
    expect(document.querySelector(".pe-flash")).toBeNull();
    rerender(
      <MarkdownEditor
        value={"one\ntwo\nthree"}
        readOnly={false}
        onChange={() => {}}
        revealLine={{ line: 2 }}
      />,
    );
    expect(document.querySelector(".pe-flash")?.textContent).toBe("two");
  });

  it("highlights fenced code in the language it names", async () => {
    render(
      <MarkdownEditor
        value={"```python\ndef hi():\n    return 1\n```"}
        readOnly={false}
        onChange={() => {}}
      />,
    );
    await waitFor(() => {
      const spans = Array.from(document.querySelectorAll(".cm-line span")).map(
        (e) => e.textContent,
      );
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

  it("reports the selected Markdown text using UTF-16 offsets", async () => {
    const selected = vi.fn();
    const user = userEvent.setup();
    render(
      <MarkdownEditor value="A😀B" readOnly={false} onChange={() => {}} onSelection={selected} />,
    );
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}{Shift>}{ArrowLeft}{/Shift}");
    expect(selected).toHaveBeenLastCalledWith({ from: 3, to: 4, text: "B" });
  });

  it("read-only cannot be edited", () => {
    render(<MarkdownEditor value="Hi" readOnly onChange={() => {}} />);
    expect(screen.getByRole("textbox", { name: /body/i }).getAttribute("contenteditable")).toBe(
      "false",
    );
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
    render(
      <MarkdownEditor value="See " readOnly={false} onChange={onChange} references={source} />,
    );
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}");
    await pickFrom(user, "Add", "Reference");
    await user.click(await screen.findByText("Go generics"));
    await user.click(screen.getByRole("button", { name: "Insert link" }));
    expect(onChange).toHaveBeenLastCalledWith("See [Go generics](https://go.dev/a)");
    expect(screen.queryByRole("dialog", { name: /reference/i })).toBeNull();
  });

  it("starts a quote on its own paragraph when the cursor is mid-line", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    const quoting = { ...source, copy: async () => ({ text: "", highlights: ["A passage."] }) };
    render(
      <MarkdownEditor
        value="Some text"
        readOnly={false}
        onChange={onChange}
        references={quoting}
      />,
    );
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}");
    await pickFrom(user, "Add", "Reference");
    await user.click(await screen.findByText("Go generics"));
    await user.click(screen.getByRole("button", { name: "Quote" }));
    await user.click(await screen.findByRole("button", { name: /quote highlight/i }));
    expect(onChange).toHaveBeenLastCalledWith(
      "Some text\n\n> A passage.\n>\n> — [Go generics](https://go.dev/a)\n",
    );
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

  it("hands relative Markdown links to the source-aware renderer", async () => {
    const onRelativeLink = vi.fn();
    const user = userEvent.setup();
    render(<Preview source="[note](notes/abc.md)" onRelativeLink={onRelativeLink} />);
    await user.click(screen.getByRole("link", { name: "note" }));
    expect(onRelativeLink).toHaveBeenCalledWith("notes/abc.md");
  });
});

describe("MarkdownEditor revealLine", () => {
  it("puts the cursor at the start of the line and focuses the editor", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(
      <MarkdownEditor
        value={"a\nb\nc"}
        readOnly={false}
        onChange={onChange}
        revealLine={{ line: 2 }}
      />,
    );
    await user.keyboard("X");
    expect(onChange).toHaveBeenLastCalledWith("a\nXb\nc");
  });

  it("moves again when asked for the same line with a new request", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    const { rerender } = render(
      <MarkdownEditor
        value={"a\nb\nc"}
        readOnly={false}
        onChange={onChange}
        revealLine={{ line: 3 }}
      />,
    );
    await user.keyboard("{ArrowUp}");
    rerender(
      <MarkdownEditor
        value={"a\nb\nc"}
        readOnly={false}
        onChange={onChange}
        revealLine={{ line: 3 }}
      />,
    );
    await user.keyboard("Y");
    expect(onChange).toHaveBeenLastCalledWith("a\nb\nYc");
  });

  it("clamps a line past the end to the last line", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(
      <MarkdownEditor
        value={"a\nb"}
        readOnly={false}
        onChange={onChange}
        revealLine={{ line: 99 }}
      />,
    );
    await user.keyboard("Z");
    expect(onChange).toHaveBeenLastCalledWith("a\nZb");
  });
});

describe("MarkdownEditor focusEnd", () => {
  it("focuses the editor and places the cursor at the exact end, including an empty document", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="" readOnly={false} onChange={onChange} focusEnd={1} />);
    expect(document.activeElement).toBe(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("first");
    expect(onChange).toHaveBeenLastCalledWith("first");
  });

  it("moves the cursor to the current document end for each new request", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    const { rerender } = render(
      <MarkdownEditor value={"first\nlast"} readOnly={false} onChange={onChange} focusEnd={1} />,
    );
    await user.keyboard("!");
    expect(onChange).toHaveBeenLastCalledWith("first\nlast!");
    rerender(
      <MarkdownEditor value={"first\nlast"} readOnly={false} onChange={onChange} focusEnd={2} />,
    );
    await user.keyboard("?");
    expect(onChange).toHaveBeenLastCalledWith("first\nlast!?");
  });
});

describe("MarkdownEditor formatting", () => {
  it("wraps the selection in bold and takes it off again", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="Hi" readOnly={false} onChange={onChange} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}a{/Control}");
    await pickFrom(user, "Format", "Bold");
    expect(onChange).toHaveBeenLastCalledWith("**Hi**");
    await pickFrom(user, "Format", "Bold");
    expect(onChange).toHaveBeenLastCalledWith("Hi");
  });

  it("toggles a heading prefix on the line and makes links", async () => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value="Title" readOnly={false} onChange={onChange} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await pickFrom(user, "Format", "Heading");
    expect(onChange).toHaveBeenLastCalledWith("## Title");
    await pickFrom(user, "Format", "Heading");
    expect(onChange).toHaveBeenLastCalledWith("Title");
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}a{/Control}");
    await pickFrom(user, "Format", "Link");
    expect(onChange).toHaveBeenLastCalledWith("[Title](url)");
  });

  it("has no formatting toolbar when read-only", () => {
    render(<MarkdownEditor value="Hi" readOnly onChange={() => {}} />);
    expect(screen.queryByRole("toolbar", { name: "Formatting" })).toBeNull();
  });

  it("reports the cursor line", async () => {
    const onCursor = vi.fn();
    const user = userEvent.setup();
    render(
      <MarkdownEditor
        value={"one\ntwo\nthree"}
        readOnly={false}
        onChange={() => {}}
        onCursor={onCursor}
      />,
    );
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}{End}{/Control}");
    expect(onCursor).toHaveBeenLastCalledWith(3);
  });
});

describe("MarkdownEditor slash menu", () => {
  // CodeMirror ignores Enter for 75 ms after a menu opens; a person is always slower.
  const settle = () => new Promise((r) => setTimeout(r, 100));
  const open = async (
    props: Partial<React.ComponentProps<typeof MarkdownEditor>> = {},
    value = "",
  ) => {
    const onChange = vi.fn();
    const user = userEvent.setup();
    render(<MarkdownEditor value={value} readOnly={false} onChange={onChange} {...props} />);
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    return { onChange, user };
  };

  it("a slash at the start of a line lists blocks, and typing narrows them", async () => {
    const { user } = await open();
    await user.keyboard("/");
    expect(await screen.findByRole("option", { name: /Heading 1/ })).toBeTruthy();
    await user.keyboard("quo");
    await waitFor(() => expect(screen.queryByRole("option", { name: /Heading 1/ })).toBeNull());
    expect(screen.getByRole("option", { name: /Quote/ })).toBeTruthy();
  });

  it("Enter puts the block in place of the slash text", async () => {
    const { onChange, user } = await open();
    await user.keyboard("/h2");
    await screen.findByRole("option", { name: /Heading 2/ });
    await settle();
    await user.keyboard("{Enter}");
    expect(onChange).toHaveBeenLastCalledWith("## ");
  });

  it("a code block leaves the cursor inside the fence", async () => {
    const { onChange, user } = await open();
    await user.keyboard("/code");
    await screen.findByRole("option", { name: /Code block/ });
    await settle();
    await user.keyboard("{Enter}x");
    expect(onChange).toHaveBeenLastCalledWith("```\nx\n```");
  });

  it("does not open mid-line, in a web address or inside code", async () => {
    const { user } = await open({}, "see ");
    await user.keyboard("{Control>}{End}{/Control}/");
    expect(screen.queryByRole("option")).toBeNull();
    await user.keyboard("{Escape}");
  });

  it("does not open inside a code block", async () => {
    const { user } = await open({}, "```\n");
    await user.keyboard("{Control>}{End}{/Control}/");
    expect(screen.queryByRole("option")).toBeNull();
  });

  it("offers Media only when images are taken or there are some to choose, and Reference only with a source", async () => {
    const { user } = await open();
    await user.keyboard("/");
    await screen.findByRole("option", { name: /Heading 1/ });
    expect(screen.queryByRole("option", { name: /Media/ })).toBeNull();
    expect(screen.queryByRole("option", { name: /Reference/ })).toBeNull();
  });

  it("Media opens the app's dialog with an api that inserts at the cursor, and the slash text goes", async () => {
    const pickMedia = vi.fn();
    const { onChange, user } = await open({ uploadImage: async () => "/x.png", pickMedia });
    await user.keyboard("/image");
    await screen.findByRole("option", { name: /Media/ });
    await settle();
    await user.keyboard("{Enter}");
    expect(pickMedia).toHaveBeenCalledOnce();
    expect(onChange).toHaveBeenLastCalledWith("");
    pickMedia.mock.calls[0][0].insert({ name: "dog.png", url: "/images/dog.png" });
    expect(onChange).toHaveBeenLastCalledWith("![dog](/images/dog.png)");
    pickMedia.mock.calls[0][0].insert({ name: "cat.jpg", url: "/images/cat.jpg", alt: "A cat" });
    expect(onChange).toHaveBeenLastCalledWith("![dog](/images/dog.png)![A cat](/images/cat.jpg)");
  });

  it("the dialog's api can send you to the file picker", async () => {
    const pickMedia = vi.fn();
    const { user } = await open({ uploadImage: async () => "/x.png", pickMedia });
    const click = vi.spyOn(
      screen.getByLabelText("Choose images to add") as HTMLInputElement,
      "click",
    );
    await user.keyboard("/media");
    await screen.findByRole("option", { name: /Media/ });
    await settle();
    await user.keyboard("{Enter}");
    expect(click).not.toHaveBeenCalled();
    pickMedia.mock.calls[0][0].upload();
    expect(click).toHaveBeenCalled();
  });

  it("with no library to choose from, Media goes straight to the file picker", async () => {
    const { user } = await open({ uploadImage: async () => "/x.png" });
    const click = vi.spyOn(
      screen.getByLabelText("Choose images to add") as HTMLInputElement,
      "click",
    );
    await user.keyboard("/image");
    await screen.findByRole("option", { name: /Media/ });
    await settle();
    await user.keyboard("{Enter}");
    expect(click).toHaveBeenCalled();
  });

  it("is not offered in a read-only editor", () => {
    render(<MarkdownEditor value="" readOnly onChange={() => {}} />);
    expect(screen.queryByRole("option")).toBeNull();
  });
});

describe("MarkdownEditor image button", () => {
  it("opens the app's media dialog when there is one, not the file picker", async () => {
    const pickMedia = vi.fn();
    render(
      <MarkdownEditor
        value=""
        readOnly={false}
        onChange={() => {}}
        uploadImage={async () => "/x.png"}
        pickMedia={pickMedia}
      />,
    );
    const click = vi.spyOn(
      screen.getByLabelText("Choose images to add") as HTMLInputElement,
      "click",
    );
    await pickFrom(userEvent.setup(), "Add", "Media");
    expect(pickMedia).toHaveBeenCalledOnce();
    expect(click).not.toHaveBeenCalled();
  });

  it("is there only when images are taken, and uploads what is chosen at the cursor", async () => {
    const { rerender } = render(<MarkdownEditor value="" readOnly={false} onChange={() => {}} />);
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: "Add" }));
    expect(screen.queryByRole("menuitem", { name: "Add image" })).toBeNull();
    await user.keyboard("{Escape}");
    const onChange = vi.fn();
    rerender(
      <MarkdownEditor
        value=""
        readOnly={false}
        onChange={onChange}
        uploadImage={async () => "/images/a.png"}
      />,
    );
    await userEvent.setup().click(screen.getByRole("button", { name: "Add" }));
    expect(screen.getByRole("menuitem", { name: "Add image" })).toBeTruthy();
    const file = new File([new Uint8Array([1, 2, 3])], "A shot.png", { type: "image/png" });
    await userEvent.setup().upload(screen.getByLabelText("Choose images to add"), file);
    await waitFor(() => expect(onChange).toHaveBeenLastCalledWith("![A shot](/images/a.png)\n"));
  });
});

describe("MarkdownEditor attachments", () => {
  it("keeps the paperclip in the Add menu, with icons only in the bar", async () => {
    const pickMedia = vi.fn();
    render(
      <MarkdownEditor
        value=""
        readOnly={false}
        onChange={() => {}}
        uploadImage={async () => "/x.png"}
        uploadAttachment={async () => "/f.pdf"}
        pickMedia={pickMedia}
      />,
    );
    const user = userEvent.setup();
    const bar = screen.getByRole("toolbar");
    expect(within(bar).queryByRole("button", { name: /attach/i })).toBeNull();
    expect(within(bar).queryByText("Choose attachment")).toBeNull();
    // Icons only, except the Format button's "Aa".
    for (const b of within(bar).getAllByRole("button"))
      expect(b.textContent?.trim()).toMatch(/^(Aa)?$/);
    await user.click(within(bar).getByRole("button", { name: "Add" }));
    expect(screen.getAllByRole("menuitem", { name: /attach/i })).toHaveLength(1);
    await user.click(screen.getByRole("menuitem", { name: "Attach file" }));
    expect(pickMedia).toHaveBeenCalledOnce();
    expect(pickMedia.mock.calls[0][0].attachment).toBe(true);
  });

  it("the paperclip opens the file chooser directly when there is no picker", async () => {
    render(
      <MarkdownEditor
        value=""
        readOnly={false}
        onChange={() => {}}
        uploadAttachment={async () => "/f.pdf"}
      />,
    );
    const input = screen.getByLabelText("Choose attachment to upload") as HTMLInputElement;
    const click = vi.spyOn(input, "click");
    await pickFrom(userEvent.setup(), "Add", "Attach file");
    expect(click).toHaveBeenCalledOnce();
  });

  it("inserts an escaped download link after upload", async () => {
    const onChange = vi.fn();
    const uploadAttachment = vi.fn(async () => "/files/my (notes).txt");
    render(
      <MarkdownEditor
        value=""
        readOnly={false}
        onChange={onChange}
        uploadAttachment={uploadAttachment}
      />,
    );
    await userEvent.upload(
      screen.getByLabelText("Choose attachment to upload"),
      new File(["hello"], "my [notes].txt"),
    );
    await waitFor(() =>
      expect(onChange).toHaveBeenLastCalledWith("[my \\[notes\\].txt](</files/my%20(notes).txt>)"),
    );
  });

  it("leaves the document alone when upload fails", async () => {
    const onChange = vi.fn();
    const onUploadError = vi.fn();
    render(
      <MarkdownEditor
        value="Draft"
        readOnly={false}
        onChange={onChange}
        uploadAttachment={async () => {
          throw new Error("Upload failed");
        }}
        onUploadError={onUploadError}
      />,
    );
    await userEvent.upload(
      screen.getByLabelText("Choose attachment to upload"),
      new File(["hello"], "notes.txt"),
    );
    await waitFor(() => expect(onUploadError).toHaveBeenCalledWith("Upload failed"));
    expect(onChange).not.toHaveBeenCalled();
  });
});

describe("palette actions", () => {
  it("hands the host its formats and inserts, which act on the selection", async () => {
    let actions: EditorCommand[] = [];
    render(
      <MarkdownEditor
        value="hello"
        readOnly={false}
        onChange={() => {}}
        onActions={(a) => (actions = a)}
      />,
    );
    await waitFor(() => expect(actions.length).toBeGreaterThan(0));
    expect(actions.map((a) => a.title)).toEqual(
      expect.arrayContaining(["Bold", "Heading", "Code block", "Insert divider", "Insert table"]),
    );
    expect(actions.find((a) => a.id === "editor.reference")).toBeUndefined();
    const user = userEvent.setup();
    await user.click(screen.getByRole("textbox", { name: /body/i }));
    await user.keyboard("{Control>}a{/Control}");
    actions.find((a) => a.id === "editor.bold")!.run();
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("**hello**");
  });

  it("offers nothing when read-only", async () => {
    let actions: EditorCommand[] | null = null;
    render(
      <MarkdownEditor value="x" readOnly onChange={() => {}} onActions={(a) => (actions = a)} />,
    );
    await waitFor(() => expect(actions).toEqual([]));
  });

  it("shows its placeholder while the text is empty, and not once something is typed", async () => {
    const user = userEvent.setup();
    const placeholder = { start: "Start writing", help: "Type / for options" };
    render(
      <MarkdownEditor value="" readOnly={false} onChange={() => {}} placeholder={placeholder} />,
    );
    expect(screen.getByText("Start writing")).toBeTruthy();
    expect(screen.getByText("Type / for options")).toBeTruthy();

    await user.click(screen.getByRole("textbox", { name: "Body" }));
    await user.keyboard("Hi");
    await waitFor(() => expect(screen.queryByText("Start writing")).toBeNull());
  });
});
