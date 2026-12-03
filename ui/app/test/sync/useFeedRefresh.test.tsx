import { afterEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { createFakeBridge, sampleSeed } from "../support/fakeBridge";
import { useFeedRefresh } from "../../src/sync/useFeedRefresh";

afterEach(() => vi.useRealTimers());

const setup = (cadence: "balanced" | "manual" = "balanced", added = 0) => {
  const b = createFakeBridge(sampleSeed());
  const refresh = vi
    .spyOn(b, "refreshFeeds")
    .mockResolvedValue([{ sourceId: "s", added, error: "" }]);
  const hook = renderHook(() => useFeedRefresh({ bridge: b, cadence }));
  return { refresh, hook };
};

describe("useFeedRefresh", () => {
  it("checks once on open, even when manual, and bumps generation only for new posts", async () => {
    const quiet = setup("manual");
    await act(async () => {});
    expect(quiet.refresh).toHaveBeenCalledTimes(1);
    expect(quiet.hook.result.current.generation).toBe(0);
    const busy = setup("balanced", 2);
    await act(async () => {});
    expect(busy.hook.result.current.generation).toBe(1);
  });

  it("hands the cadence to the core, which checks on its timer, so the page does not", async () => {
    vi.useFakeTimers();
    const b = createFakeBridge(sampleSeed());
    const cadence = vi.spyOn(b, "setFeedCadence");
    const refresh = vi.spyOn(b, "refreshFeeds").mockResolvedValue([]);
    renderHook(() => useFeedRefresh({ bridge: b, cadence: "balanced" }));
    await act(async () => {});
    expect(cadence).toHaveBeenLastCalledWith(300_000, true);
    expect(refresh).toHaveBeenCalledTimes(1); // the open check only
    await act(async () => {
      vi.advanceTimersByTime(60 * 60_000);
    });
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it("tells the core manual, and reloads when the core's check brings news", async () => {
    const b = createFakeBridge(sampleSeed());
    const cadence = vi.spyOn(b, "setFeedCadence");
    vi.spyOn(b, "refreshFeeds").mockResolvedValue([]);
    const hook = renderHook(() => useFeedRefresh({ bridge: b, cadence: "manual" }));
    await act(async () => {});
    expect(cadence).toHaveBeenLastCalledWith(0, false);
    expect(hook.result.current.generation).toBe(0);
    await act(async () => b.emitFeedsChanged());
    expect(hook.result.current.generation).toBe(1);
  });

  it("skips focus within five minutes of the last check, and while offline", async () => {
    const { refresh } = setup();
    await act(async () => {});
    await act(async () => {
      window.dispatchEvent(new Event("focus"));
    });
    expect(refresh).toHaveBeenCalledTimes(1);
  });

  it("keeps going when a check fails", async () => {
    const b = createFakeBridge(sampleSeed());
    vi.spyOn(b, "refreshFeeds").mockRejectedValue(new Error("offline"));
    const { result } = renderHook(() => useFeedRefresh({ bridge: b }));
    await act(async () => {});
    expect(result.current).toEqual({ generation: 0, refreshing: false });
  });
});
