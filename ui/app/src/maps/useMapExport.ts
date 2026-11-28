import { toast } from "@pressroom/components";
import { errorText, type Bridge } from "@pressroom/bridge";
import { useState } from "react";
import { MAP_WORDS as W } from "./words";

export type ExportKind = "svg" | "mermaid";

export interface MapExporter {
  busy: boolean;
  /** Writes the SVG and Mermaid renders into the Library repository and says so. */
  exportToLibrary(): Promise<void>;
  /** Asks where to save one render and writes it there; cancelling does nothing. */
  saveAs(kind: ExportKind): Promise<void>;
  /** Puts the Mermaid text on the clipboard. */
  copyMermaid(): Promise<void>;
}

/** "Spring series!" gives "spring-series"; a title with nothing usable gives "map". */
export function fileSlug(title: string): string {
  const s = title
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, "-")
    .replace(/^-+|-+$/g, "");
  return s || "map";
}

const FILES = {
  svg: { ext: "svg", mime: "image/svg+xml" },
  mermaid: { ext: "mmd", mime: "text/vnd.mermaid" },
} as const;

/**
 * Exports a map. Layout the author just changed is saved first, so the export shows where the
 * nodes are now. Failures are toasts; the screen stays as it was.
 */
export function useMapExport(
  bridge: Bridge,
  mapId: string,
  title: string,
  flush: () => Promise<boolean>,
): MapExporter {
  const [busy, setBusy] = useState(false);

  const run = async (work: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    try {
      await flush();
      await work();
    } catch (e) {
      void toast({ title: W.exportFailed, body: errorText(e), kind: "error" });
    } finally {
      setBusy(false);
    }
  };

  return {
    busy,
    exportToLibrary: () =>
      run(async () => {
        const out = await bridge.exportMap(mapId);
        const dir = out.files[0]?.replace(/\/[^/]*$/, "") ?? `maps/${mapId}/renders`;
        const notes = [...(out.changed ? [] : [W.exportUpToDate]), ...out.warnings];
        void toast({
          title: W.exported(out.files.length, dir),
          body: notes.length > 0 ? notes.join(" ") : undefined,
          kind: out.warnings.length > 0 ? "warn" : "success",
        });
      }),
    saveAs: (kind) =>
      run(async () => {
        const out = await bridge.renderMap(mapId);
        const f = FILES[kind];
        const suggestedName = `${fileSlug(title)}.${f.ext}`;
        const saved = await bridge.saveExportFile({
          suggestedName,
          mime: f.mime,
          data: kind === "svg" ? out.svg : out.mermaid,
        });
        if (saved === null) return;
        void toast({
          title: W.savedAs(saved.split(/[\\/]/).pop() ?? suggestedName),
          body: out.warnings.length > 0 ? out.warnings.join(" ") : undefined,
          kind: out.warnings.length > 0 ? "warn" : "success",
        });
      }),
    copyMermaid: () =>
      run(async () => {
        const out = await bridge.renderMap(mapId);
        try {
          await navigator.clipboard.writeText(out.mermaid);
          void toast({ title: W.mermaidCopied, kind: "success" });
        } catch {
          void toast({ title: W.mermaidCopyFailed, kind: "error" });
        }
      }),
  };
}
