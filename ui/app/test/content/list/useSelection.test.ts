import { describe, expect, it } from "vitest";
import { act, renderHook } from "@testing-library/react";
import type { EntrySummary } from "@pressroom/bridge";
import { useSelection } from "../../../src/content/list/useSelection";

const rows = ["a", "b", "c", "d", "e"].map((s): EntrySummary => ({
  ref: { collection: "posts", path: `${s}.md` },
  slug: s,
  title: s,
  date: "",
  hasDraft: false,
  draftOnly: false,
  fields: {},
  words: 0,
}));

describe("useSelection", () => {
  it("set replaces the selection and has reads it", () => {
    const { result } = renderHook(() => useSelection(rows, "k"));
    act(() => result.current.set(["b.md"]));
    expect(result.current.has("b.md")).toBe(true);
    act(() => result.current.set([]));
    expect(result.current.selected.size).toBe(0);
  });

  it("the anchor is a ref the group reads: clear drops it", () => {
    const { result } = renderHook(() => useSelection(rows, "k"));
    result.current.anchor.current = "b.md";
    act(() => result.current.clear());
    expect(result.current.anchor.current).toBeNull();
  });

  it("selectAll selects the rows given, and clear empties it", () => {
    const { result } = renderHook(() => useSelection(rows.slice(0, 3), "k"));
    act(() => result.current.selectAll());
    expect([...result.current.selected].sort()).toEqual(["a.md", "b.md", "c.md"]);
    act(() => result.current.clear());
    expect(result.current.selected.size).toBe(0);
  });

  it("keepOnly narrows the selection to the paths given", () => {
    const { result } = renderHook(() => useSelection(rows, "k"));
    act(() => result.current.selectAll());
    act(() => result.current.keepOnly(["b.md", "z.md"]));
    expect([...result.current.selected]).toEqual(["b.md"]);
  });

  it("a new resetKey clears the selection", () => {
    const { result, rerender } = renderHook(({ k }) => useSelection(rows, k), {
      initialProps: { k: "one" },
    });
    act(() => result.current.set(["a.md"]));
    rerender({ k: "two" });
    expect(result.current.selected.size).toBe(0);
  });

  it("rows that disappear are dropped from the selection", () => {
    const { result, rerender } = renderHook(({ r }) => useSelection(r, "k"), {
      initialProps: { r: rows },
    });
    act(() => result.current.set(["a.md", "b.md"]));
    rerender({ r: rows.slice(1) });
    expect([...result.current.selected]).toEqual(["b.md"]);
  });
});
