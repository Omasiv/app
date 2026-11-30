import { act, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { Bridge } from "@omasiv/bridge";
import { Scratchpad } from "../../src/notes/Scratchpad";
import { ScratchpadCaptureProvider } from "../../src/notes/scratchpadCapture";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { createFakeCapture } from "../support/fakeCapture";
import { renderScreen } from "../support/render";

function setup() {
  const capture = createFakeCapture();
  const base = createFakeBridge({ ...sampleSeed(), library: { repoUrl: "", branch: "main" } });
  const bridge: Bridge = { ...base, capture };
  renderScreen(
    <ScratchpadCaptureProvider bridge={bridge}>
      <Scratchpad bridge={bridge} onOpen={() => {}} />
    </ScratchpadCaptureProvider>,
  );
  return { bridge, capture };
}

/** Another window saves the Scratchpad, as the capture window does. */
async function saveElsewhere(bridge: Bridge, text: string) {
  const current = await bridge.getScratchpad();
  await bridge.saveScratchpad(current.revision, text);
}

describe("Scratchpad refresh after a capture", () => {
  it("shows a capture saved in the capture window when there are no unsaved edits", async () => {
    const { bridge, capture } = setup();
    await screen.findByRole("textbox", { name: /body/i });
    await saveElsewhere(bridge, "captured thought\n");
    await act(async () => capture.emitScratchpadChanged());
    await waitFor(
      () =>
        expect(screen.getByRole("textbox", { name: /body/i }).textContent).toContain(
          "captured thought",
        ),
      { timeout: 4000 },
    );
  });

  it("keeps unsaved edits and says the Scratchpad changed", async () => {
    const { bridge, capture } = setup();
    const user = userEvent.setup();
    const editor = await screen.findByRole("textbox", { name: /body/i });
    await user.type(editor, "my typing");
    await saveElsewhere(bridge, "captured thought\n");
    await act(async () => capture.emitScratchpadChanged());
    expect(editor.textContent).toContain("my typing");
    expect(await screen.findByText(/A capture was added in the capture window/)).toBeTruthy();
  });
});
