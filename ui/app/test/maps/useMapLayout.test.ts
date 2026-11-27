import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { MAP_DISPLAY_DEFAULTS, type MapDisplay } from "../../src/maps/mapDisplay";
import { useMapLayout } from "../../src/maps/useMapLayout";

const node = (key: string, over: Partial<MapGraphNode> = {}) =>
  ({
    key,
    type: "note",
    title: key,
    note: "",
    color: "",
    url: "",
    x: null,
    y: null,
    ...over,
  }) as MapGraphNode;
const nodes = [node("pin", { x: 3, y: 4 }), ...Array.from({ length: 10 }, (_, i) => node(`n${i}`))];
const edges = Array.from({ length: 9 }, (_, i) => ({
  from: `n${i}`,
  to: `n${i + 1}`,
  kind: "link",
  vanished: false,
})) as unknown as MapGraphEdge[];

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

describe("useMapLayout", () => {
  it("glides to a new balance frame by frame, without a jump or a refit", () => {
    const { result, rerender } = renderHook(
      ({ d }: { d: MapDisplay }) => useMapLayout(nodes, edges, {}, d),
      { initialProps: { d: MAP_DISPLAY_DEFAULTS } },
    );
    const first = result.current.auto;
    rerender({ d: { ...MAP_DISPLAY_DEFAULTS, linkDistance: 320 } });
    // Nothing moves until the first frame, and then only a little.
    expect(result.current.auto).toBe(first);
    act(() => void vi.advanceTimersByTime(17));
    const one = result.current.auto;
    expect(one).not.toEqual(first);
    const step = Math.hypot(one.n4!.x - first.n4!.x, one.n4!.y - first.n4!.y);
    expect(step).toBeLessThan(60);
    act(() => void vi.advanceTimersByTime(17 * 300));
    const end = result.current.auto;
    expect(Math.hypot(end.n4!.x - first.n4!.x, end.n4!.y - first.n4!.y)).toBeGreaterThan(step);
    // The view is not asked to refit.
    expect(result.current.version).toBe(0);
  });

  it("stops its frames on unmount", () => {
    const cancel = vi.spyOn(globalThis, "cancelAnimationFrame");
    const { rerender, unmount } = renderHook(
      ({ d }: { d: MapDisplay }) => useMapLayout(nodes, edges, {}, d),
      { initialProps: { d: MAP_DISPLAY_DEFAULTS } },
    );
    rerender({ d: { ...MAP_DISPLAY_DEFAULTS, repel: 2 } });
    unmount();
    expect(cancel).toHaveBeenCalled();
  });

  it("is deterministic: the same settings give the same layout", () => {
    const a = renderHook(() => useMapLayout(nodes, edges, {}, MAP_DISPLAY_DEFAULTS));
    const b = renderHook(() => useMapLayout(nodes, edges, {}, MAP_DISPLAY_DEFAULTS));
    expect(a.result.current.auto).toEqual(b.result.current.auto);
  });

  it("keeps placed nodes (saved or dragged) where they are in every run", () => {
    const own = { n3: { x: 500, y: -500 } };
    const { result, rerender } = renderHook(
      ({ d }: { d: MapDisplay }) => useMapLayout(nodes, edges, own, d),
      { initialProps: { d: MAP_DISPLAY_DEFAULTS } },
    );
    expect(result.current.auto.pin).toEqual({ x: 3, y: 4 });
    expect(result.current.auto.n3).toEqual({ x: 500, y: -500 });
    rerender({ d: { ...MAP_DISPLAY_DEFAULTS, repel: 2.5, centre: 0.9 } });
    act(() => void vi.advanceTimersByTime(17 * 300));
    expect(result.current.auto.pin).toEqual({ x: 3, y: 4 });
    expect(result.current.auto.n3).toEqual({ x: 500, y: -500 });
    act(() => result.current.rearrange());
    expect(result.current.auto.pin).toEqual({ x: 3, y: 4 });
    expect(result.current.auto.n3).toEqual({ x: 500, y: -500 });
  });
});
