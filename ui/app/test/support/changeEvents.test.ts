import { describe, expect, it, vi } from "vitest";
import { createFakeBridge, sampleSeed } from "./fakeBridge";

// The held and Outbox change events: a listener hears only its own site, several listeners
// all hear it, and an unsubscribed listener hears nothing more.
describe("held and Outbox change events", () => {
  it.each([
    ["onHeldChanged", "emitHeldChanged"],
    ["onOutboxChanged", "emitOutboxChanged"],
  ] as const)("%s reaches only its own site and stops after unsubscribe", (on, emit) => {
    const b = createFakeBridge(sampleSeed());
    const first = vi.fn();
    const second = vi.fn();
    const other = vi.fn();
    const stop = b[on]("site1", first);
    b[on]("site1", second);
    b[on]("site2", other);

    b[emit]("site1");
    expect(first).toHaveBeenCalledTimes(1);
    expect(second).toHaveBeenCalledTimes(1);
    expect(other).not.toHaveBeenCalled();

    stop();
    b[emit]("site1");
    expect(first).toHaveBeenCalledTimes(1);
    expect(second).toHaveBeenCalledTimes(2);
  });
});
