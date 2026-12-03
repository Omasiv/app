import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useOutbox } from "../../src/outbox/useOutbox";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("the Outbox is read when the core announces a change, not on a timer", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("does not poll while a run is going", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const read = vi.spyOn(bridge, "getOutbox");
    renderHook(() => useOutbox(bridge, "site1"));
    await act(async () => {});
    // hold the queue so a job stays waiting and the run stays up
    bridge.holdOutbox("site1", true);
    await act(async () => bridge.enqueueCrosspost("site1", []));
    const start = read.mock.calls.length;

    await act(async () => vi.advanceTimersByTimeAsync(60000));
    expect(read.mock.calls.length).toBe(start);
  });

  it("reads again when this site's Outbox changes, and ignores another site's", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const read = vi.spyOn(bridge, "getOutbox");
    renderHook(() => useOutbox(bridge, "site1"));
    await act(async () => {});
    const start = read.mock.calls.length;

    await act(async () => bridge.emitOutboxChanged("site1"));
    expect(read.mock.calls.length).toBe(start + 1);

    await act(async () => bridge.emitOutboxChanged("site2"));
    expect(read.mock.calls.length).toBe(start + 1);
  });
});
