import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useBackgroundSync } from "../../src/sync/useBackgroundSync";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const syncs = (b: ReturnType<typeof createFakeBridge>) =>
  b.calls.filter((c) => c.method === "sync").length;
const flush = () =>
  act(async () => {
    await vi.advanceTimersByTimeAsync(0);
  });

describe("useBackgroundSync", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => {
    vi.useRealTimers();
    Object.defineProperty(document, "hidden", { configurable: true, value: false });
  });

  it("syncs on mount and every five minutes", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    await flush();
    expect(syncs(b)).toBe(1);
    expect(result.current.generation).toBe(1);
    expect(result.current.lastSync).toBeTruthy();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(300_000);
    });
    expect(syncs(b)).toBe(2);
    expect(result.current.generation).toBe(2);
  });

  it("does not sync while paused or hidden", async () => {
    const b = createFakeBridge(sampleSeed());
    const { rerender } = renderHook(
      ({ paused }) => useBackgroundSync({ bridge: b, siteId: "site1", paused }),
      { initialProps: { paused: true } },
    );
    await act(async () => {
      await vi.advanceTimersByTimeAsync(300_000);
    });
    expect(syncs(b)).toBe(0);
    Object.defineProperty(document, "hidden", { configurable: true, value: true });
    rerender({ paused: false });
    await act(async () => {
      await vi.advanceTimersByTimeAsync(300_000);
    });
    expect(syncs(b)).toBe(0);
  });

  it("focus triggers a sync; overlapping triggers run one", async () => {
    const b = createFakeBridge(sampleSeed());
    renderHook(() => useBackgroundSync({ bridge: b, siteId: "site1", paused: false }));
    await flush();
    await act(async () => {
      await vi.advanceTimersByTimeAsync(20_000); // past the minimum gap since the first sync
    });
    const release = b.hold("sync");
    await act(async () => {
      window.dispatchEvent(new Event("focus"));
      window.dispatchEvent(new Event("focus"));
      window.dispatchEvent(new Event("online"));
    });
    release();
    await flush();
    expect(syncs(b)).toBe(2);
  });

  it("an error is reported and the next tick retries", async () => {
    const b = createFakeBridge(sampleSeed());
    b.fail("sync", new Error("network down"));
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    await flush();
    expect(result.current.error).toMatch(/network down/);
    expect(result.current.generation).toBe(0);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(300_000);
    });
    expect(result.current.error).toBeUndefined();
    expect(result.current.generation).toBe(1);
  });

  it("syncNow joins a running sync", async () => {
    const b = createFakeBridge(sampleSeed());
    const release = b.hold("sync");
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    let done = false;
    await act(async () => {
      void result.current.syncNow().then(() => (done = true));
    });
    release();
    await flush();
    expect(done).toBe(true);
    expect(syncs(b)).toBe(1);
  });

  it("switching site during a sync still syncs the new site", async () => {
    const b = createFakeBridge(sampleSeed());
    const release = b.hold("sync");
    const { rerender, result } = renderHook(
      ({ siteId }) => useBackgroundSync({ bridge: b, siteId, paused: false }),
      { initialProps: { siteId: "site1" } },
    );
    await flush();
    rerender({ siteId: "site2" });
    release();
    await flush();
    expect(b.calls.filter((c) => c.method === "sync").map((c) => c.args[0])).toEqual([
      "site1",
      "site2",
    ]);
    expect(result.current.syncing).toBe(false);
  });
});

describe("useBackgroundSync cadence", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => {
    vi.useRealTimers();
    Object.defineProperty(document, "hidden", { configurable: true, value: false });
  });
  const advance = (ms: number) =>
    act(async () => {
      await vi.advanceTimersByTimeAsync(ms);
    });

  it("sends saves after a quiet period, and each new save starts the wait again", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    await flush();
    expect(syncs(b)).toBe(1);
    act(() => result.current.notifySaved());
    await advance(20_000);
    act(() => result.current.notifySaved()); // a second save: the 30 s start over
    await advance(20_000);
    expect(syncs(b)).toBe(1);
    await advance(10_001);
    expect(syncs(b)).toBe(2);
    await advance(29_000); // nothing more is pending
    expect(syncs(b)).toBe(2);
  });

  it("a quicker or slower preset changes the quiet period and the interval", async () => {
    const quiet = async (cadence: "frequent" | "relaxed") => {
      const b = createFakeBridge(sampleSeed());
      const { result, unmount } = renderHook(() =>
        useBackgroundSync({ bridge: b, siteId: "site1", paused: false, cadence }),
      );
      await flush();
      act(() => result.current.notifySaved());
      await advance(10_001);
      const afterTen = syncs(b);
      await advance(110_000); // two minutes in all
      const afterTwoMinutes = syncs(b);
      unmount();
      return { afterTen, afterTwoMinutes };
    };
    expect((await quiet("frequent")).afterTen).toBe(2); // frequent: 10 s
    expect((await quiet("relaxed")).afterTen).toBe(1); // relaxed: 2 min
    expect((await quiet("relaxed")).afterTwoMinutes).toBe(2);
  });

  it("flushes pending saves when the window loses focus or is hidden, and not when nothing is pending", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    await flush();
    await advance(20_000);
    act(() => {
      window.dispatchEvent(new Event("blur"));
    });
    await flush();
    expect(syncs(b)).toBe(1); // nothing pending: no sync
    act(() => result.current.notifySaved());
    act(() => {
      window.dispatchEvent(new Event("blur"));
    });
    await flush();
    expect(syncs(b)).toBe(2);
    await advance(40_000); // the quiet-period timer was cancelled by the flush
    expect(syncs(b)).toBe(2);
    act(() => result.current.notifySaved());
    Object.defineProperty(document, "hidden", { configurable: true, value: true });
    act(() => {
      document.dispatchEvent(new Event("visibilitychange"));
    });
    await flush();
    expect(syncs(b)).toBe(3);
  });

  it("flushes pending saves when the page is closing", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    await flush();
    act(() => result.current.notifySaved());
    act(() => {
      window.dispatchEvent(new Event("pagehide"));
    });
    await flush();
    expect(syncs(b)).toBe(2);
  });

  it("does not sync on focus or online more often than the minimum gap", async () => {
    const b = createFakeBridge(sampleSeed());
    renderHook(() => useBackgroundSync({ bridge: b, siteId: "site1", paused: false }));
    await flush();
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await flush();
    expect(syncs(b)).toBe(1);
    await advance(15_000);
    act(() => {
      window.dispatchEvent(new Event("focus"));
    });
    await flush();
    expect(syncs(b)).toBe(2);
  });

  it("waits while a save or publish is in flight, then sends", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result, rerender } = renderHook(
      ({ paused }) => useBackgroundSync({ bridge: b, siteId: "site1", paused }),
      { initialProps: { paused: false } },
    );
    await flush();
    act(() => result.current.notifySaved());
    rerender({ paused: true });
    await advance(35_000);
    expect(syncs(b)).toBe(1);
    rerender({ paused: false });
    await advance(3_000);
    expect(syncs(b)).toBe(2);
  });

  it("a failed sync keeps the saves pending for the next trigger", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false }),
    );
    await flush();
    act(() => result.current.notifySaved());
    b.fail("sync", new Error("no connection to the host [offline]"));
    await advance(30_001);
    expect(syncs(b)).toBe(2);
    expect(result.current.error).toMatch(/no connection/);
    act(() => {
      window.dispatchEvent(new Event("blur"));
    }); // still pending: a blur tries again
    await flush();
    expect(syncs(b)).toBe(3);
    expect(result.current.error).toBeUndefined();
  });

  it("manual does nothing on its own after the first sync, but Sync now works", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result } = renderHook(() =>
      useBackgroundSync({ bridge: b, siteId: "site1", paused: false, cadence: "manual" }),
    );
    await flush();
    expect(syncs(b)).toBe(1);
    act(() => result.current.notifySaved());
    act(() => {
      window.dispatchEvent(new Event("blur"));
      window.dispatchEvent(new Event("focus"));
      window.dispatchEvent(new Event("online"));
    });
    await advance(3_600_000);
    expect(syncs(b)).toBe(1);
    await act(async () => {
      await result.current.syncNow();
    });
    expect(syncs(b)).toBe(2);
  });

  it("changing the preset restarts the timers without syncing again", async () => {
    const b = createFakeBridge(sampleSeed());
    const { rerender } = renderHook(
      ({ cadence }) => useBackgroundSync({ bridge: b, siteId: "site1", paused: false, cadence }),
      { initialProps: { cadence: "balanced" as const } as { cadence: "balanced" | "frequent" } },
    );
    await flush();
    rerender({ cadence: "frequent" });
    await advance(60_000);
    expect(syncs(b)).toBe(1);
    await advance(61_000); // frequent: every 2 minutes
    expect(syncs(b)).toBe(2);
  });

  it("saves waiting when the preset changes are still sent, on the new schedule", async () => {
    const b = createFakeBridge(sampleSeed());
    const { result, rerender } = renderHook(
      ({ cadence }) => useBackgroundSync({ bridge: b, siteId: "site1", paused: false, cadence }),
      { initialProps: { cadence: "relaxed" as "relaxed" | "frequent" } },
    );
    await flush();
    act(() => result.current.notifySaved());
    rerender({ cadence: "frequent" });
    await advance(10_001);
    expect(syncs(b)).toBe(2);
  });
});
