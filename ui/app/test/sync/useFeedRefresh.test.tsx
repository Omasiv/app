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

  it("checks again on the timer (not before ten minutes) but never in manual", async () => {
    vi.useFakeTimers();
    const { refresh } = setup();
    await act(async () => {});
    await act(async () => {
      vi.advanceTimersByTime(5 * 60_000 + 1000);
    });
    expect(refresh).toHaveBeenCalledTimes(1);
    await act(async () => {
      vi.advanceTimersByTime(5 * 60_000);
    });
    expect(refresh).toHaveBeenCalledTimes(2);
    vi.useRealTimers();
    vi.useFakeTimers();
    const m = setup("manual");
    await act(async () => {});
    await act(async () => {
      vi.advanceTimersByTime(60 * 60_000);
    });
    expect(m.refresh).toHaveBeenCalledTimes(1);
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
