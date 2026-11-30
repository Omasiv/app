import { fireEvent, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { Bridge } from "@omasiv/bridge";
import { CaptureShortcut } from "../../src/settings/CaptureShortcut";
import { renderScreen } from "../support/render";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { createFakeCapture } from "../support/fakeCapture";

function setup(options: Parameters<typeof createFakeCapture>[0] = {}) {
  const capture = createFakeCapture(options);
  const bridge: Bridge = { ...createFakeBridge(sampleSeed()), capture };
  renderScreen(<CaptureShortcut bridge={bridge} />);
  return { capture };
}

/** Records a key press in the recorder that appears after "Record shortcut". */
async function record(code: string, key: string, modifiers: Record<string, boolean>) {
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: /^(Record|Change) shortcut/ }));
  const recorder = await screen.findByRole("group", { name: "Shortcut recorder" });
  fireEvent.keyDown(recorder, { code, key, ...modifiers });
}

describe("CaptureShortcut", () => {
  it("shows that no shortcut is set (there is no default key)", async () => {
    setup();
    expect(await screen.findByText("No shortcut set")).toBeTruthy();
  });

  it("records a combination with a modifier and saves it", async () => {
    const { capture } = setup();
    await record("KeyN", "n", { metaKey: true, shiftKey: true });
    expect(await screen.findByRole("group", { name: "Cmd+Shift+N" })).toBeTruthy();
    expect(await capture.shortcut()).toBe("Cmd+Shift+N");
  });

  it("reports a shortcut another app already holds and keeps the previous one", async () => {
    const { capture } = setup({ shortcut: "Cmd+Alt+J", taken: ["Cmd+Shift+X"] });
    await waitFor(async () => expect(await capture.shortcut()).toBe("Cmd+Alt+J"));
    await record("KeyX", "x", { metaKey: true, shiftKey: true });
    expect(await screen.findByText(/already used by another app/)).toBeTruthy();
    expect(screen.getByRole("group", { name: "Cmd+Alt+J" })).toBeTruthy();
  });

  it("says why a stored shortcut could not be used", async () => {
    setup({ problem: "stored capture shortcut: garbage" });
    expect(await screen.findByText(/garbage/)).toBeTruthy();
  });

  it("clears the shortcut", async () => {
    const { capture } = setup({ shortcut: "Cmd+Alt+J" });
    const user = userEvent.setup();
    await user.click(await screen.findByRole("button", { name: "Clear shortcut" }));
    expect(await screen.findByText("No shortcut set")).toBeTruthy();
    expect(await capture.shortcut()).toBe("");
  });

  it("cancels recording on Escape", async () => {
    setup();
    const user = userEvent.setup();
    await user.click(screen.getByRole("button", { name: /^(Record|Change) shortcut/ }));
    const recorder = await screen.findByRole("group", { name: "Shortcut recorder" });
    fireEvent.keyDown(recorder, { code: "Escape", key: "Escape" });
    await waitFor(() =>
      expect(screen.queryByRole("group", { name: "Shortcut recorder" })).toBeNull(),
    );
  });
});
