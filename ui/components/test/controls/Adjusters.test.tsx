import { describe, expect, it, vi } from "vitest";
import { fireEvent, screen } from "@testing-library/react";
import { ComparisonHandle, ResizeSeparator } from "../../src";
import { renderThemed } from "../support/render";

describe("pane and comparison adjustment", () => {
  it("resizes a trailing pane with arrows, clamps it, and resets on double click", () => {
    const change = vi.fn();
    const reset = vi.fn();
    renderThemed(
      <ResizeSeparator
        label="Pane width"
        min={300}
        measure={() => ({ value: 320, max: 350, end: 900 })}
        onChange={change}
        onReset={reset}
      />,
    );
    const handle = screen.getByRole("separator", { name: "Pane width" });
    fireEvent.keyDown(handle, { key: "ArrowLeft" });
    expect(change).toHaveBeenLastCalledWith(350);
    fireEvent.keyDown(handle, { key: "ArrowRight" });
    expect(change).toHaveBeenLastCalledWith(300);
    fireEvent.doubleClick(handle);
    expect(reset).toHaveBeenCalledOnce();
  });

  it("moves image comparison by two percent, or ten with Shift, without exceeding bounds", () => {
    const change = vi.fn();
    renderThemed(<ComparisonHandle label="Compare" value={95} onChange={change} />);
    const handle = screen.getByRole("slider", { name: "Compare" });
    fireEvent.keyDown(handle, { key: "ArrowLeft" });
    expect(change).toHaveBeenLastCalledWith(93);
    fireEvent.keyDown(handle, { key: "ArrowRight", shiftKey: true });
    expect(change).toHaveBeenLastCalledWith(100);
    change.mockClear();
    fireEvent.keyDown(handle, { key: "ArrowLeft", isComposing: true });
    expect(change).not.toHaveBeenCalled();
  });
});
