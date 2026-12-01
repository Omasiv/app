import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { Bridge } from "@omasiv/bridge";
import { CaptureWindow } from "../../src/capture";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { createFakeCapture } from "../support/fakeCapture";

const preferences = { get: () => "light", set: () => {} };

function setup(options: { library?: boolean } = {}) {
  const capture = createFakeCapture();
  const bridge = createFakeBridge({
    ...sampleSeed(),
    ...(options.library === false ? {} : { library: { repoUrl: "", branch: "main" } }),
  });
  const withCapture: Bridge = { ...bridge, capture };
  render(<CaptureWindow bridge={withCapture} preferences={preferences} />);
  return { bridge, capture };
}

// The save shortcut is $mod+Enter: Ctrl on the test platform (not macOS).
function pressSave() {
  fireEvent.keyDown(document.body, { key: "Enter", code: "Enter", ctrlKey: true });
}

describe("CaptureWindow", () => {
  it("appends the thought on the save shortcut and hides the window", async () => {
    const { bridge, capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "remember the bakery");
    pressSave();
    await waitFor(async () =>
      expect((await bridge.getScratchpad()).body).toContain("remember the bakery"),
    );
    await waitFor(() => expect(capture.hideCount()).toBe(1));
    expect(capture.dirty()).toBe(false);
  });

  it("asks before discarding a draft on Escape, and Keep editing keeps it", async () => {
    const { capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "keep me");
    expect(capture.dirty()).toBe(true);
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    expect(await screen.findByRole("alertdialog", { name: /Discard this draft/ })).toBeTruthy();
    expect(capture.hideCount()).toBe(0);
    await user.click(screen.getByRole("button", { name: "Keep editing" }));
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(capture.hideCount()).toBe(0);
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("keep me");
  });

  it("starts the confirm on Discard, the action Enter takes, and shows the key hints", async () => {
    setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "focus check");
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    const d = await screen.findByRole("alertdialog", { name: /Discard this draft/ });
    const discard = within(d).getByRole("button", { name: "Discard" });
    await waitFor(() => expect(document.activeElement).toBe(discard));
    expect(discard.textContent).toMatch(/↩|Enter/);
    expect(within(d).getByRole("button", { name: "Keep editing" }).textContent).toContain("esc");
  });

  it("discards the draft and hides the window when the person confirms", async () => {
    const { capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "throw me away");
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    await user.click(await screen.findByRole("button", { name: "Discard" }));
    await waitFor(() => expect(capture.hideCount()).toBe(1));
    expect(capture.dirty()).toBe(false);
  });

  it("Enter discards while the confirm is open, and Escape keeps editing", async () => {
    const { capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "keyboard only");
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    await screen.findByRole("alertdialog", { name: /Discard this draft/ });
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    await waitFor(() => expect(screen.queryByRole("alertdialog")).toBeNull());
    expect(capture.hideCount()).toBe(0);
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    await screen.findByRole("alertdialog", { name: /Discard this draft/ });
    fireEvent.keyDown(document.body, { key: "Enter", code: "Enter" });
    await waitFor(() => expect(capture.hideCount()).toBe(1));
    expect(capture.dirty()).toBe(false);
  });

  it("Enter does not discard when there is no confirm", async () => {
    const { capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "still here");
    fireEvent.keyDown(document.body, { key: "Enter", code: "Enter" });
    expect(capture.hideCount()).toBe(0);
    expect(capture.dirty()).toBe(true);
  });

  it("hides at once on Escape when there is nothing to discard", async () => {
    const { capture } = setup();
    await screen.findByRole("textbox", { name: /body/i });
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    await waitFor(() => expect(capture.hideCount()).toBe(1));
    expect(screen.queryByRole("alertdialog")).toBeNull();
  });

  it("has one dismiss control and no separate discard button", async () => {
    setup();
    await screen.findByRole("textbox", { name: /body/i });
    expect(screen.queryByRole("button", { name: "Discard draft" })).toBeNull();
    expect(screen.getByRole("button", { name: /Dismiss/ })).toBeTruthy();
  });

  it("refuses an empty thought and writes nothing", async () => {
    const { bridge } = setup();
    await screen.findByRole("textbox", { name: /body/i });
    pressSave();
    expect(await screen.findByText(/Write something before adding it/)).toBeTruthy();
    expect((await bridge.getScratchpad()).body.trim()).toBe("");
  });

  it("shows the Library setup when the Library is not set up", async () => {
    setup({ library: false });
    expect(await screen.findByRole("button", { name: /Start a library/ })).toBeTruthy();
  });

  it("shows the save shortcut on the Add button", async () => {
    setup();
    const add = await screen.findByRole("button", { name: /^Add/ });
    expect(add.textContent).toMatch(/Enter/);
  });

  it("saves on the shortcut while the cursor is in the editor", async () => {
    const { bridge, capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "typed in the editor");
    const content = editor.querySelector(".cm-content") ?? editor;
    fireEvent.keyDown(content, { key: "Enter", code: "Enter", ctrlKey: true });
    await waitFor(async () =>
      expect((await bridge.getScratchpad()).body).toContain("typed in the editor"),
    );
    await waitFor(() => expect(capture.hideCount()).toBe(1));
    expect((await bridge.getScratchpad()).body).not.toMatch(/\n\s*\n\s*\n/);
  });

  it("hides the formatting bar until text is selected", async () => {
    setup();
    await screen.findByRole("textbox", { name: /body/i });
    expect(screen.queryByRole("toolbar", { name: "Formatting" })).toBeNull();
  });
});
