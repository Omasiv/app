import { fireEvent, render, screen, waitFor } from "@testing-library/react";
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

  it("keeps the draft when Escape hides the window", async () => {
    const { capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "keep me");
    expect(capture.dirty()).toBe(true);
    fireEvent.keyDown(document.body, { key: "Escape", code: "Escape" });
    await waitFor(() => expect(capture.hideCount()).toBe(1));
    expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain("keep me");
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
