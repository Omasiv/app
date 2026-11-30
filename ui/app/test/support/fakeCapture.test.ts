import { describe, expect, it } from "vitest";
import { createFakeCapture } from "./fakeCapture";

describe("fake capture bridge", () => {
  it("has no shortcut by default", async () => {
    const capture = createFakeCapture();
    expect(await capture.shortcut()).toBe("");
  });

  it("keeps a recorded shortcut", async () => {
    const capture = createFakeCapture();
    await capture.setShortcut("Cmd+Shift+N");
    expect(await capture.shortcut()).toBe("Cmd+Shift+N");
  });

  it("refuses a shortcut another app holds and keeps the previous one", async () => {
    const capture = createFakeCapture({ taken: ["Cmd+Shift+X"] });
    await capture.setShortcut("Cmd+Alt+J");
    await expect(capture.setShortcut("Cmd+Shift+X")).rejects.toThrow(/already used/);
    expect(await capture.shortcut()).toBe("Cmd+Alt+J");
  });

  it("refuses a key without a modifier", async () => {
    const capture = createFakeCapture();
    await expect(capture.setShortcut("N")).rejects.toThrow();
  });

  it("notifies listeners after a save, and stops when unsubscribed", async () => {
    const capture = createFakeCapture();
    let heard = 0;
    const stop = capture.onScratchpadChanged(() => heard++);
    await capture.saved();
    stop();
    await capture.saved();
    expect(heard).toBe(1);
  });

  it("reports the stored problem it was given", async () => {
    const capture = createFakeCapture({ problem: "stored capture shortcut: garbage" });
    expect(await capture.problem()).toMatch(/garbage/);
  });
});
