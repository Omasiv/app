import { describe, expect, it, vi } from "vitest";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { NotesList } from "../../src/notes/NotesList";
import { NoteEditor } from "../../src/notes/NoteEditor";

const seed = { ...sampleSeed(), library: { repoUrl: "", branch: "main" } };

describe("Library notes", () => {
  it("offers creation when empty and opens the created note", async () => {
    const bridge = createFakeBridge(seed);
    const onOpen = vi.fn();
    const user = userEvent.setup();
    renderScreen(<NotesList bridge={bridge} onOpen={onOpen} />);
    await user.click(await screen.findByRole("button", { name: "Create a note" }));
    await waitFor(() => expect(onOpen).toHaveBeenCalledWith(expect.any(String)));
    expect(await bridge.listNotes()).toMatchObject({
      notes: [{ title: "Untitled note" }],
      diagnostics: [],
    });
  });

  it("searches title, body and tags and filters by exact tag", async () => {
    const bridge = createFakeBridge(seed);
    await bridge.createNote({ title: "Alpha", body: "research on Go", tags: ["go", "ideas"] });
    await bridge.createNote({ title: "Beta", body: "other research", tags: ["golang"] });
    const user = userEvent.setup();
    renderScreen(<NotesList bridge={bridge} onOpen={() => {}} />);
    const list = await screen.findByRole("list", { name: "Notes list" });
    await user.type(screen.getByRole("textbox", { name: "Search notes" }), "research");
    expect(within(list).getAllByRole("listitem")).toHaveLength(2);
    await user.clear(screen.getByRole("textbox", { name: "Search notes" }));
    await user.selectOptions(screen.getByRole("combobox", { name: "Filter by tag" }), "go");
    expect(within(list).getAllByRole("listitem")).toHaveLength(1);
    expect(within(list).getByText("Alpha")).toBeTruthy();
  });

  it("saves title and tags and lets deletion be cancelled", async () => {
    const bridge = createFakeBridge(seed);
    const note = await bridge.createNote({ title: "First", tags: ["one"] });
    const user = userEvent.setup();
    renderScreen(
      <NoteEditor bridge={bridge} noteId={note.id} onOpen={() => {}} onDeleted={() => {}} />,
    );
    const title = await screen.findByRole("textbox", { name: "Title" });
    await user.clear(title);
    await user.type(title, "Renamed");
    await user.tab();
    const tags = screen.getByRole("textbox", { name: "Tags" });
    await user.clear(tags);
    await user.type(tags, "work, research");
    await user.tab();
    await waitFor(async () =>
      expect(await bridge.getNote(note.id)).toMatchObject({
        title: "Renamed",
        tags: ["work", "research"],
      }),
    );
    await user.click(screen.getByRole("button", { name: "Delete note" }));
    const dialog = screen.getByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
    expect(await bridge.getNote(note.id)).toMatchObject({ title: "Renamed" });
  });
});
