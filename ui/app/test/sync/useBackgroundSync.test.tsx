import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useBackgroundSync } from "../../src/sync/useBackgroundSync";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";

const syncs = (b: ReturnType<typeof createFakeBridge>) => b.calls.filter((c) => c.method === "sync").length;
const flush = () => act(async () => {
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
    const { result } = renderHook(() => useBackgroundSync({ bridge: b, siteId: "site1", paused: false }));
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
    const { rerender } = renderHook(({ paused }) => useBackgroundSync({ bridge: b, siteId: "site1", paused }), { initialProps: { paused: true } });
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
    const { result } = renderHook(() => useBackgroundSync({ bridge: b, siteId: "site1", paused: false }));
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
    const { result } = renderHook(() => useBackgroundSync({ bridge: b, siteId: "site1", paused: false }));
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
    const { rerender, result } = renderHook(({ siteId }) => useBackgroundSync({ bridge: b, siteId, paused: false }), { initialProps: { siteId: "site1" } });
    await flush();
    rerender({ siteId: "site2" });
    release();
    await flush();
    expect(b.calls.filter((c) => c.method === "sync").map((c) => c.args[0])).toEqual(["site1", "site2"]);
    expect(result.current.syncing).toBe(false);
  });
});
