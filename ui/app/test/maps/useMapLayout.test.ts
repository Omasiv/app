import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import { MAP_DISPLAY_DEFAULTS, type MapDisplay } from "../../src/maps/mapDisplay";
import { FORCE_DELAY, useMapLayout } from "../../src/maps/useMapLayout";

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
  it("re-runs the layout once the forces settle, not at each slider step", () => {
    const { result, rerender } = renderHook(
      ({ d }: { d: MapDisplay }) => useMapLayout(nodes, edges, {}, d),
      { initialProps: { d: MAP_DISPLAY_DEFAULTS } },
    );
    const first = result.current.auto;
    rerender({ d: { ...MAP_DISPLAY_DEFAULTS, linkDistance: 300 } });
    rerender({ d: { ...MAP_DISPLAY_DEFAULTS, linkDistance: 320 } });
    expect(result.current.auto).toBe(first);
    expect(result.current.version).toBe(0);
    act(() => void vi.advanceTimersByTime(FORCE_DELAY + 1));
    expect(result.current.auto).not.toEqual(first);
    expect(result.current.version).toBe(1);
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
    act(() => void vi.advanceTimersByTime(FORCE_DELAY + 1));
    act(() => result.current.rearrange());
    expect(result.current.auto.pin).toEqual({ x: 3, y: 4 });
    expect(result.current.auto.n3).toEqual({ x: 500, y: -500 });
  });
});
