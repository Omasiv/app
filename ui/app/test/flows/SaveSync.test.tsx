import { renderApp } from "../support/renderApp";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { App } from "../../src/App";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const syncs = (b: ReturnType<typeof createFakeBridge>) =>
  b.calls.filter((c) => c.method === "sync").length;

describe("a save reaches the host through the background sync", () => {
  beforeEach(() =>
    vi.useFakeTimers({
      shouldAdvanceTime: true,
      toFake: ["setTimeout", "clearTimeout", "setInterval", "clearInterval", "Date"],
    }),
  );
  afterEach(() => vi.useRealTimers());

  it("sends the save after the quiet period, not at once", async () => {
    const b = createFakeBridge(sampleSeed());
    const user = userEvent.setup({ advanceTimers: (ms) => vi.advanceTimersByTime(ms) });
    await renderApp(<App bridge={b} />);
    await user.click(await screen.findByRole("button", { name: /Hello/ }));
    await user.type(await screen.findByLabelText(/^Title/), "!");
    await user.click(screen.getByRole("button", { name: /save draft/i }));
    await screen.findByText(/saved to draft/i);
    const before = syncs(b);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(20_000);
    });
    expect(syncs(b)).toBe(before); // still within the quiet period
    await act(async () => {
      await vi.advanceTimersByTimeAsync(11_000);
    });
    expect(syncs(b)).toBe(before + 1);
  });
});
