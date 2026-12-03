import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useHeld } from "../../src/held/useHeld";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

describe("held changes are read when the core announces them, not on a timer", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("reads once on open and not again while nothing moves", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const list = vi.spyOn(bridge, "listHeld");
    renderHook(() => useHeld(bridge, "site1"));
    await act(async () => {});
    const start = list.mock.calls.length;

    await act(async () => vi.advanceTimersByTimeAsync(60000));
    expect(list.mock.calls.length).toBe(start);
  });

  it("reads again when this site's changes move", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const list = vi.spyOn(bridge, "listHeld");
    renderHook(() => useHeld(bridge, "site1"));
    await act(async () => {});
    const start = list.mock.calls.length;

    await act(async () => bridge.emitHeldChanged("site1"));
    expect(list.mock.calls.length).toBe(start + 1);
  });

  it("ignores another site's change", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const list = vi.spyOn(bridge, "listHeld");
    renderHook(() => useHeld(bridge, "site1"));
    await act(async () => {});
    const start = list.mock.calls.length;

    await act(async () => bridge.emitHeldChanged("site2"));
    expect(list.mock.calls.length).toBe(start);
  });

  it("stops reading once unmounted", async () => {
    const bridge = createFakeBridge(sampleSeed());
    const list = vi.spyOn(bridge, "listHeld");
    const { unmount } = renderHook(() => useHeld(bridge, "site1"));
    await act(async () => {});
    unmount();
    const start = list.mock.calls.length;

    await act(async () => bridge.emitHeldChanged("site1"));
    expect(list.mock.calls.length).toBe(start);
  });
});
