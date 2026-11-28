import { toast } from "@pressroom/components";
import { errorText, type Bridge } from "@pressroom/bridge";
import { useState } from "react";
import { MAP_WORDS as W } from "./words";

export interface MapExporter {
  exporting: boolean;
  /** Writes the SVG and Mermaid renders into the Library and says so. */
  exportFiles(): Promise<void>;
  /** The same export, then puts the Mermaid text on the clipboard. */
  copyMermaid(): Promise<void>;
}

/**
 * Exports a map. Layout the author just changed is saved first, so the SVG shows where the nodes
 * are now. Both files are always written together; the toast says where and carries any warnings.
 */
export function useMapExport(
  bridge: Bridge,
  mapId: string,
  flush: () => Promise<boolean>,
): MapExporter {
  const [exporting, setExporting] = useState(false);

  const run = async (afterwards?: (mermaid: string) => Promise<void>) => {
    if (exporting) return;
    setExporting(true);
    try {
      await flush();
      const out = await bridge.exportMap(mapId);
      const dir = out.files[0]?.replace(/\/[^/]*$/, "") ?? `maps/${mapId}/renders`;
      const notes = [...(out.changed ? [] : [W.exportUpToDate]), ...out.warnings];
      void toast({
        title: W.exported(out.files.length, dir),
        body: notes.length > 0 ? notes.join(" ") : undefined,
        kind: out.warnings.length > 0 ? "warn" : "success",
      });
      await afterwards?.(out.mermaid);
    } catch (e) {
      void toast({ title: W.exportFailed, body: errorText(e), kind: "error" });
    } finally {
      setExporting(false);
    }
  };

  return {
    exporting,
    exportFiles: () => run(),
    copyMermaid: () =>
      run(async (mermaid) => {
        try {
          await navigator.clipboard.writeText(mermaid);
          void toast({ title: W.mermaidCopied, kind: "success" });
        } catch {
          void toast({ title: W.mermaidCopyFailed, kind: "error" });
        }
      }),
  };
}
