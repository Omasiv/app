import { describe, expect, it, vi } from "vitest";
import { useState } from "react";
import { act, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { renderScreen } from "../support/render";
import { DirtyProvider, WindowCloseGuard, useDirty, useDirtyGuard } from "../../src/shell/dirty";
import { NoteEditor } from "../../src/notes/NoteEditor";
import { LibraryWorkspace } from "../../src/library/LibraryWorkspace";

function OtherDirtyScreen() {
  useDirtyGuard("other-screen", { dirty: true, label: "another screen", save: async () => true });
  return null;
}

function DirtyStatus() {
  const { anyDirty } = useDirty();
  return <output aria-label="dirty status">{anyDirty ? "dirty" : "clean"}</output>;
}

function NotesSwitchHost({
  bridge,
  noteId,
}: {
  bridge: ReturnType<typeof createFakeBridge>;
  noteId: string;
}) {
  const { confirmIfDirty } = useDirty();
  const [tab, setTab] = useState<"notes" | "saved">("notes");
  return (
    <LibraryWorkspace
      bridge={bridge}
      accounts={[]}
      tab={tab}
      onNavigate={(screen) =>
        confirmIfDirty(
          () => setTab(screen.kind === "library" ? "saved" : "notes"),
          "Leave the note",
        )
      }
    >
      {tab === "notes" ? (
        <NoteEditor bridge={bridge} noteId={noteId} onOpen={() => {}} onDeleted={() => {}} />
      ) : (
        <p>Saved items</p>
      )}
    </LibraryWorkspace>
  );
}

describe("note save lifecycle", () => {
  it("guards switching Library sections while note edits are unsaved", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const note = await bridge.createNote({ title: "Guarded", body: "initial" });
    const user = userEvent.setup();
    renderScreen(
      <DirtyProvider>
        <NotesSwitchHost bridge={bridge} noteId={note.id} />
      </DirtyProvider>,
    );
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.click(editor);
    await user.keyboard("{Control>}{End}{/Control}!");
    const nav = await screen.findByRole("group", { name: "Library sections" });
    await user.click(within(nav).getByRole("button", { name: "Saved" }));
    const dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Stay here" }));
    expect(screen.getByRole("textbox", { name: /body/i })).toBeTruthy();
    expect(screen.queryByText("Saved items")).toBeNull();
  });

  it("flushes note edits without clearing another screen's dirty registration", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const note = await bridge.createNote({ title: "Lifecycle", body: "initial" });
    const user = userEvent.setup();
    renderScreen(
      <DirtyProvider>
        <OtherDirtyScreen />
        <DirtyStatus />
        <NoteEditor bridge={bridge} noteId={note.id} onOpen={() => {}} onDeleted={() => {}} />
      </DirtyProvider>,
    );
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.click(editor);
    await user.keyboard("{Control>}{End}{/Control}! ");
    await waitFor(async () => expect((await bridge.getNote(note.id)).body).toContain("!"), {
      timeout: 3000,
    });
    expect(screen.getByRole("status", { name: "dirty status" }).textContent).toBe("dirty");
  });

  it("does not confirm a desktop close after a failed save, then confirms after retry succeeds", async () => {
    const bridge = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
    const note = await bridge.createNote({ title: "Close flow", body: "initial" });
    let closeRequested: (quit: boolean) => void = () => {};
    const confirmClose = vi.fn();
    const update = vi
      .spyOn(bridge, "updateNote")
      .mockRejectedValueOnce(new Error("offline"))
      .mockRejectedValueOnce(new Error("offline"));
    const user = userEvent.setup();
    renderScreen(
      <DirtyProvider>
        <WindowCloseGuard
          bridge={{
            onCloseRequested: (cb: (quit: boolean) => void) => {
              closeRequested = cb;
              return () => {};
            },
            confirmClose,
          }}
        />
        <NoteEditor bridge={bridge} noteId={note.id} onOpen={() => {}} onDeleted={() => {}} />
      </DirtyProvider>,
    );
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.click(editor);
    await user.keyboard("{Control>}{End}{/Control}!");
    await act(async () => closeRequested(false));
    let dialog = await screen.findByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Save draft" }));
    expect(await screen.findByText(/could not be saved/i)).toBeTruthy();
    expect(confirmClose).not.toHaveBeenCalled();
    dialog = screen.getByRole("alertdialog");
    await user.click(within(dialog).getByRole("button", { name: "Save draft" }));
    await waitFor(() => expect(confirmClose).toHaveBeenCalledTimes(1));
    expect(await bridge.getNote(note.id)).toMatchObject({ body: "initial!" });
    expect(update).toHaveBeenCalledTimes(3);
  });
});
