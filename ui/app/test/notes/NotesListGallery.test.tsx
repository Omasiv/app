import { beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NotesList, sortNotes } from "../../src/notes/NotesList";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };

async function twoNotes() {
  const bridge = createFakeBridge(seed);
  await bridge.createNote({
    title: "Beta",
    body: "---\nx: y\n---\n# Head\n\nSome **bold** [link](http://a.b) text",
    tags: ["go", "ideas"],
  });
  await bridge.createNote({ title: "Alpha", body: "plain", tags: ["go"] });
  return bridge;
}

beforeEach(() => localStorage.clear());

describe("notes list", () => {
  it("shows a stripped excerpt, tags and the time on each row", async () => {
    renderScreen(<NotesList bridge={await twoNotes()} onOpen={() => {}} />);
    const list = await screen.findByRole("list", { name: "Notes list" });
    expect(within(list).getByText("Head Some bold link text")).toBeTruthy();
    expect(within(list).getAllByText("go")).toHaveLength(2);
  });

  it("toggles to cards and remembers the choice", async () => {
    const user = userEvent.setup();
    const bridge = await twoNotes();
    const first = renderScreen(<NotesList bridge={bridge} onOpen={() => {}} />);
    await screen.findByRole("list", { name: "Notes list" });
    await user.click(screen.getByRole("radio", { name: "Cards" }));
    expect(screen.getAllByRole("radiogroup", { name: "View" })).toHaveLength(1);
    expect(screen.getByRole("button", { name: "Open Beta" })).toBeTruthy();
    expect(localStorage.getItem("pr-notes-view")).toBe("cards");
    first.unmount();
    renderScreen(<NotesList bridge={bridge} onOpen={() => {}} />);
    expect(await screen.findByRole("button", { name: "Open Alpha" })).toBeTruthy();
  });

  it("sorts by title and filters by several tags shown as chips", async () => {
    const user = userEvent.setup();
    renderScreen(<NotesList bridge={await twoNotes()} onOpen={() => {}} />);
    const list = await screen.findByRole("list", { name: "Notes list" });
    await user.selectOptions(screen.getByRole("combobox", { name: "Sort notes" }), "title");
    const titles = () =>
      within(list)
        .getAllByRole("listitem")
        .map((li) => li.querySelector("strong")!.textContent);
    expect(titles()).toEqual(["Alpha", "Beta"]);
    await user.selectOptions(screen.getByRole("combobox", { name: "Filter by tag" }), "go");
    expect(titles()).toEqual(["Alpha", "Beta"]);
    await user.selectOptions(screen.getByRole("combobox", { name: "Filter by tag" }), "ideas");
    expect(titles()).toEqual(["Beta"]);
    await user.click(
      within(screen.getByRole("group", { name: "Tag filters" })).getByRole("button", {
        name: "ideas",
      }),
    );
    expect(titles()).toEqual(["Alpha", "Beta"]);
  });

  it("says when nothing matches, and offers to clear", async () => {
    const user = userEvent.setup();
    renderScreen(<NotesList bridge={await twoNotes()} onOpen={() => {}} />);
    await screen.findByRole("list", { name: "Notes list" });
    await user.type(screen.getByRole("searchbox", { name: "Search notes" }), "zzzz");
    expect(await screen.findByText("No matching notes")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Clear search and tags" }));
    expect(await screen.findByRole("list", { name: "Notes list" })).toBeTruthy();
  });

  it("moves with the arrow keys and opens with Enter", async () => {
    const onOpen = vi.fn();
    const bridge = await twoNotes();
    renderScreen(<NotesList bridge={bridge} onOpen={onOpen} />);
    await screen.findByRole("list", { name: "Notes list" });
    fireEvent.keyDown(document.body, { key: "ArrowDown", code: "ArrowDown" });
    fireEvent.keyDown(document.body, { key: "ArrowDown", code: "ArrowDown" });
    fireEvent.keyDown(document.body, { key: "ArrowUp", code: "ArrowUp" });
    fireEvent.keyDown(document.body, { key: "Enter", code: "Enter" });
    await waitFor(() => expect(onOpen).toHaveBeenCalledTimes(1));
    const first = sortNotes((await bridge.listNotes()).notes, "updated")[0]!;
    expect(onOpen).toHaveBeenCalledWith(first.id);
  });
});

describe("notes list Enter", () => {
  it("opens once when a focused row is activated with Enter", async () => {
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<NotesList bridge={await twoNotes()} onOpen={onOpen} />);
    const list = await screen.findByRole("list", { name: "Notes list" });
    fireEvent.keyDown(document.body, { key: "ArrowDown", code: "ArrowDown" });
    const row = within(list).getAllByRole("button")[0]!;
    row.focus();
    await user.keyboard("{Enter}");
    await waitFor(() => expect(onOpen).toHaveBeenCalled());
    expect(onOpen).toHaveBeenCalledTimes(1);
  });
});

describe("sortNotes", () => {
  it("orders by updated, created and title", () => {
    const n = (title: string, created: string, updated: string) =>
      ({ id: title, title, revision: "", tags: [], created, updated }) as never;
    const notes = [n("b", "2", "3"), n("a", "3", "1"), n("c", "1", "2")];
    expect(sortNotes(notes, "updated").map((x: { id: string }) => x.id)).toEqual(["b", "c", "a"]);
    expect(sortNotes(notes, "created").map((x: { id: string }) => x.id)).toEqual(["a", "b", "c"]);
    expect(sortNotes(notes, "title").map((x: { id: string }) => x.id)).toEqual(["a", "b", "c"]);
  });
});
