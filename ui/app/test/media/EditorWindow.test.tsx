import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import type { Bridge, EditorPayload, EditorResult } from "@omasiv/bridge";
import type { PreferenceStore } from "@omasiv/theme";
import { EditorWindow } from "../../src/media/EditorWindow";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const prefs: PreferenceStore = { get: () => "light", set: () => {} };

// A PNG header is enough for the editor to open the file (the preview comes from the fake bridge).
const pngData = "iVBORw0KGgo=";

function withEditor(payload: EditorPayload) {
  const finished: EditorResult[] = [];
  const editor = {
    open: vi.fn(async () => {}),
    take: vi.fn(async () => payload),
    finish: vi.fn(async (r: EditorResult) => {
      finished.push(r);
    }),
    close: vi.fn(async () => {}),
    setDirty: vi.fn(async () => {}),
    onResult: vi.fn(() => () => {}),
  };
  const bridge: Bridge = { ...createFakeBridge(sampleSeed()), imageEditor: editor };
  return { bridge, editor, finished };
}

test("a file handed over opens in the editor, and Use edited image sends it back", async () => {
  const { bridge, editor, finished } = withEditor({
    kind: "file",
    siteId: "s1",
    name: "Harbour.png",
    mime: "image/png",
    data: pngData,
  });
  render(<EditorWindow bridge={bridge} preferences={prefs} />);
  // The window is the editor itself: no dialog is drawn around it.
  const use = (await screen.findByRole("button", {
    name: "Use edited image",
  })) as HTMLButtonElement;
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(editor.take).toHaveBeenCalledTimes(1);
  await waitFor(() => expect(use.disabled).toBe(false));
  await userEvent.setup().click(use);
  await waitFor(() => expect(finished).toHaveLength(1));
  expect(finished[0]).toMatchObject({
    kind: "used",
    edited: { name: "Harbour.png", mime: "image/png" },
  });
  expect(finished[0]!.edited!.data.length).toBeGreaterThan(0);
});

test("Escape closes the window when nothing has changed", async () => {
  const { bridge, editor } = withEditor({
    kind: "file",
    siteId: "s1",
    name: "Harbour.png",
    mime: "image/png",
    data: pngData,
  });
  render(<EditorWindow bridge={bridge} preferences={prefs} />);
  await screen.findByRole("button", { name: "Use edited image" });
  const user = userEvent.setup();
  // The Crop card is open at first: the first Escape closes it, the second closes the window.
  await user.keyboard("{Escape}");
  expect(editor.close).not.toHaveBeenCalled();
  await user.keyboard("{Escape}");
  await waitFor(() => expect(editor.close).toHaveBeenCalledTimes(1));
});

test("without an image editor bridge the window says so", async () => {
  const bridge = createFakeBridge(sampleSeed());
  render(<EditorWindow bridge={bridge} preferences={prefs} />);
  expect(await screen.findByText("The image editor is not available here.")).toBeTruthy();
});
