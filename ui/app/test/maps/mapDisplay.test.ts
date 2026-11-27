import { beforeEach, describe, expect, it } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { MAP_DISPLAY_DEFAULTS, MAP_DISPLAY_RANGE, useMapDisplay } from "../../src/maps/mapDisplay";

beforeEach(() => localStorage.clear());

describe("map display settings", () => {
  it("start from readable defaults: bigger nodes and text, fitted labels", () => {
    const { result } = renderHook(() => useMapDisplay());
    expect(result.current[0]).toEqual(MAP_DISPLAY_DEFAULTS);
    expect(MAP_DISPLAY_DEFAULTS.nodeSize).toBeGreaterThanOrEqual(1.5);
    expect(MAP_DISPLAY_DEFAULTS.textSize).toBeGreaterThan(11.5);
  });

  it("do not hide labels by default, and drop the old key whose default hid them all", () => {
    expect(MAP_DISPLAY_DEFAULTS.hideLabelsBelow).toBe(0);
    localStorage.setItem("pr-map-display", JSON.stringify({ hideLabelsBelow: 0.3 }));
    const { result } = renderHook(() => useMapDisplay());
    expect(result.current[0].hideLabelsBelow).toBe(0);
  });

  it("are saved on this device, read back, and reset", () => {
    const first = renderHook(() => useMapDisplay());
    act(() => first.result.current[1]({ nodeSize: 2.2, showTags: false }));
    first.unmount();
    const again = renderHook(() => useMapDisplay());
    expect(again.result.current[0]).toMatchObject({ nodeSize: 2.2, showTags: false });
    act(() => again.result.current[2]());
    expect(again.result.current[0]).toEqual(MAP_DISPLAY_DEFAULTS);
    expect(JSON.parse(localStorage.getItem("pr-map-display-v2")!)).toEqual(MAP_DISPLAY_DEFAULTS);
  });

  it("keep numbers inside their range and ignore values of the wrong type", () => {
    localStorage.setItem(
      "pr-map-display-v2",
      JSON.stringify({ nodeSize: 99, textSize: "big", linkWidth: -3, showArrows: "no" }),
    );
    const { result } = renderHook(() => useMapDisplay());
    expect(result.current[0].nodeSize).toBe(MAP_DISPLAY_RANGE.nodeSize.max);
    expect(result.current[0].textSize).toBe(MAP_DISPLAY_DEFAULTS.textSize);
    expect(result.current[0].linkWidth).toBe(MAP_DISPLAY_RANGE.linkWidth.min);
    expect(result.current[0].showArrows).toBe(true);
  });

  it("survive unreadable storage", () => {
    localStorage.setItem("pr-map-display-v2", "{not json");
    const { result } = renderHook(() => useMapDisplay());
    expect(result.current[0]).toEqual(MAP_DISPLAY_DEFAULTS);
  });
});
