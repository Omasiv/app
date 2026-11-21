import { useState, type ReactNode } from "react";

export type PreviewMode = "site" | "clean";
export type PreviewWidth = "desktop" | "tablet" | "phone";

const WIDTHS: Record<PreviewWidth, { label: string; px?: number }> = {
  desktop: { label: "Desktop width" },
  tablet: { label: "Tablet width", px: 768 },
  phone: { label: "Phone width", px: 390 },
};

export interface PreviewTabProps {
  /** The Markdown preview in the app's own style. */
  clean: ReactNode;
  /** The site's own page from its generator. */
  site: ReactNode;
}

/** The Preview tab: the site's own page, or a clean Markdown view; and how wide to show it. */
export function PreviewTab({ clean, site }: PreviewTabProps) {
  const [mode, setMode] = useState<PreviewMode>("clean");
  const [width, setWidth] = useState<PreviewWidth>("desktop");
  return (
    <div className="pr-preview-tab">
      <div className="pr-preview-bar">
        <div className="pr-seg" role="group" aria-label="Preview mode">
          <button type="button" aria-pressed={mode === "site"} onClick={() => setMode("site")}>
            Site
          </button>
          <button type="button" aria-pressed={mode === "clean"} onClick={() => setMode("clean")}>
            Clean
          </button>
        </div>
        {mode === "site" && (
          <div className="pr-seg" role="group" aria-label="Width">
            {(Object.keys(WIDTHS) as PreviewWidth[]).map((w) => (
              <button
                key={w}
                type="button"
                aria-label={WIDTHS[w].label}
                aria-pressed={width === w}
                onClick={() => setWidth(w)}
              >
                {w === "desktop" ? "Desktop" : w === "tablet" ? "Tablet" : "Phone"}
              </button>
            ))}
          </div>
        )}
      </div>
      <div
        className="pr-preview-stage"
        style={mode === "site" && WIDTHS[width].px ? { maxWidth: WIDTHS[width].px } : undefined}
      >
        {mode === "site" ? site : clean}
      </div>
    </div>
  );
}
