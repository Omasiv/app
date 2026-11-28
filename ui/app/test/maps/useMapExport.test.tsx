import { describe, expect, it, vi } from "vitest";
import { act, renderHook } from "@testing-library/react";
import { useMapExport } from "../../src/maps/useMapExport";
import { createFakeBridge } from "../support/fakeBridge";

describe("useMapExport", () => {
  it("does not export when the layout could not be saved first", async () => {
    const bridge = createFakeBridge({ savePath: "/x/a.svg" });
    const render = vi.spyOn(bridge, "renderMap");
    const exportMap = vi.spyOn(bridge, "exportMap");
    const save = vi.spyOn(bridge, "saveExportFile");
    const { result } = renderHook(() => useMapExport(bridge, "m1", "Garden", async () => false));
    await act(async () => {
      await result.current.saveAs("svg");
      await result.current.exportToLibrary();
      await result.current.copyMermaid();
    });
    expect(render).not.toHaveBeenCalled();
    expect(exportMap).not.toHaveBeenCalled();
    expect(save).not.toHaveBeenCalled();
    expect(result.current.busy).toBe(false);
  });
});
