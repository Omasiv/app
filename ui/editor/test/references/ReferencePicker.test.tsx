import { describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { ReferencePicker } from "../../src/references/ReferencePicker";
import {
  formatLink,
  formatQuote,
  type Reference,
  type ReferenceSource,
} from "../../src/references/references";

const items: Reference[] = [
  {
    id: "a",
    title: "Go generics",
    url: "https://go.dev/a",
    site: "go.dev",
    discussion: "https://news.ycombinator.com/item?id=1",
  },
  {
    id: "b",
    title: "Rust async",
    url: "https://rust.example/b",
    site: "rust.example",
    note: "for the talk",
  },
];
const source = (copy: Record<string, { text: string; highlights: string[] }>): ReferenceSource => ({
  list: async () => items,
  copy: async (id) => copy[id] ?? { text: "", highlights: [] },
});

describe("ReferencePicker", () => {
  it("lists and filters saved items by title, site and note", async () => {
    const user = userEvent.setup();
    render(<ReferencePicker source={source({})} onInsert={() => {}} onClose={() => {}} />);
    expect(await screen.findByText("Go generics")).toBeTruthy();
    await user.type(screen.getByRole("searchbox", { name: /search saved/i }), "talk");
    expect(screen.queryByText("Go generics")).toBeNull();
    expect(screen.getByText("Rust async")).toBeTruthy();
  });

  it("inserts a link to the article or the discussion", async () => {
    const user = userEvent.setup();
    const onInsert = vi.fn();
    render(<ReferencePicker source={source({})} onInsert={onInsert} onClose={() => {}} />);
    await user.click(await screen.findByText("Go generics"));
    await user.click(screen.getByRole("button", { name: "Insert link" }));
    expect(onInsert).toHaveBeenLastCalledWith(formatLink(items[0], false));
    await user.click(screen.getByRole("button", { name: "Link discussion" }));
    expect(onInsert).toHaveBeenLastCalledWith(formatLink(items[0], true));
  });

  it("quotes a highlight or the selected text from the copy", async () => {
    const user = userEvent.setup();
    const onInsert = vi.fn();
    render(
      <ReferencePicker
        source={source({
          a: { text: "Generics land in Go.\n\nThey are nice.", highlights: ["They are nice."] },
        })}
        onInsert={onInsert}
        onClose={() => {}}
      />,
    );
    await user.click(await screen.findByText("Go generics"));
    await user.click(screen.getByRole("button", { name: "Quote" }));
    await user.click(
      await screen.findByRole("button", { name: /quote highlight: They are nice/i }),
    );
    expect(onInsert).toHaveBeenLastCalledWith(formatQuote("They are nice.", items[0]));

    const copy = screen.getByLabelText("Saved copy") as HTMLTextAreaElement;
    copy.setSelectionRange(0, "Generics land in Go.".length);
    await user.click(screen.getByRole("button", { name: "Quote selection" }));
    expect(onInsert).toHaveBeenLastCalledWith(formatQuote("Generics land in Go.", items[0]));
  });

  it("says when there is no saved copy and still offers the link", async () => {
    const user = userEvent.setup();
    render(<ReferencePicker source={source({})} onInsert={() => {}} onClose={() => {}} />);
    await user.click(await screen.findByText("Rust async"));
    await user.click(screen.getByRole("button", { name: "Quote" }));
    await waitFor(() => expect(screen.getByText("No saved copy")).toBeTruthy());
    expect(screen.getByRole("button", { name: "Insert link" })).toBeTruthy();
  });

  it("shows why the list could not load", async () => {
    render(
      <ReferencePicker
        source={{
          list: async () => {
            throw new Error("Set up a library to reference saved items");
          },
          copy: async () => ({ text: "", highlights: [] }),
        }}
        onInsert={() => {}}
        onClose={() => {}}
      />,
    );
    expect(await screen.findByText(/set up a library/i)).toBeTruthy();
  });
});

describe("ReferencePicker keys", () => {
  it("moves with the arrows, links with Enter, quotes with Tab and goes back with Esc", async () => {
    const user = userEvent.setup();
    const onInsert = vi.fn();
    const onClose = vi.fn();
    render(
      <ReferencePicker
        source={source({ b: { text: "", highlights: ["One", "Two"] } })}
        onInsert={onInsert}
        onClose={onClose}
      />,
    );
    await screen.findByText("Go generics");
    await user.keyboard("{ArrowDown}");
    expect(screen.getByRole("option", { selected: true }).textContent).toContain("Rust async");
    await user.keyboard("{Tab}");
    await screen.findByRole("button", { name: /quote highlight: One/i });
    await user.keyboard("{ArrowDown}{Enter}");
    expect(onInsert).toHaveBeenLastCalledWith(formatQuote("Two", items[1]!));
    await user.keyboard("{Escape}");
    expect(await screen.findByRole("searchbox", { name: /search saved/i })).toBeTruthy();
    await user.keyboard("{Enter}");
    expect(onInsert).toHaveBeenLastCalledWith(formatLink(items[1]!, false));
    await user.keyboard("{Escape}");
    expect(onClose).toHaveBeenCalled();
  });
});
