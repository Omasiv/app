import { render, screen, waitFor, within } from "@testing-library/react";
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
  const dialog = await screen.findByRole("dialog", { name: "Edit Harbour.png" });
  expect(editor.take).toHaveBeenCalledTimes(1);
  const use = within(dialog).getByRole("button", { name: "Use edited image" }) as HTMLButtonElement;
  await waitFor(() => expect(use.disabled).toBe(false));
  await userEvent.setup().click(use);
  await waitFor(() => expect(finished).toHaveLength(1));
  expect(finished[0]).toMatchObject({
    kind: "used",
    edited: { name: "Harbour.png", mime: "image/png" },
  });
  expect(finished[0]!.edited!.data.length).toBeGreaterThan(0);
});

test("without an image editor bridge the window says so", async () => {
  const bridge = createFakeBridge(sampleSeed());
  render(<EditorWindow bridge={bridge} preferences={prefs} />);
  expect(await screen.findByText("The image editor is not available here.")).toBeTruthy();
});
