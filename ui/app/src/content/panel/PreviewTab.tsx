import { Button } from "@pressroom/components";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { useCommands } from "@pressroom/commands";

export type PreviewMode = "site" | "clean";
export type PreviewWidth = "desktop" | "tablet" | "phone";

const WIDTHS: Record<PreviewWidth, { label: string; px: number; icon: string }> = {
  desktop: { label: "Desktop width", px: 1280, icon: "M3 5h18v11H3zM8 20h8M12 16v4" },
  tablet: { label: "Tablet width", px: 768, icon: "M6 3h12v18H6zM11 18h2" },
  phone: { label: "Phone width", px: 390, icon: "M8 3h8v18H8zM11 18h2" },
};

export interface PreviewTabProps {
  /** The Markdown preview in the app's own style. */
  clean: ReactNode;
  /** The site's own page from its generator. */
  site: ReactNode;
  /** Wide preview: the editor and the preview share the window. Omitted = no button. */
  wide?: boolean;
  onWide?(): void;
}

/** The Preview tab: the site's own page, or a clean Markdown view; and how wide to show it. */
const ICON = {
  wide: "M3 4h18v16H3zM12 4v16",
  full: "M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5",
  exit: "M9 4v5H4M15 4v5h5M9 20v-5H4M15 20v-5h5",
};
const Glyph = ({ d }: { d: string }) => (
  <svg
    viewBox="0 0 24 24"
    width="15"
    height="15"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.8"
    strokeLinecap="round"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <path d={d} />
  </svg>
);

export function PreviewTab({ clean, site, wide, onWide }: PreviewTabProps) {
  const [mode, setMode] = useState<PreviewMode>("clean");
  // Full window: the same preview, shown over everything (not a second copy), until Escape.
  const [full, setFull] = useState(false);
  useCommands([
    {
      id: "preview.exit-full",
      title: "Leave the full-window preview",
      keys: "Escape",
      group: "Preview",
      enabled: full,
      run: () => setFull(false),
    },
  ]);
  const [width, setWidth] = useState<PreviewWidth>("desktop");
  // The page is laid out at the chosen width and scaled down to fit the panel, so Desktop shows
  // the site's desktop layout even in a narrow panel.
  const stage = useRef<HTMLDivElement>(null);
  const [room, setRoom] = useState(0);
  useEffect(() => {
    const el = stage.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const ro = new ResizeObserver(([e]) => setRoom(e?.contentRect.width ?? 0));
    ro.observe(el);
    return () => ro.disconnect();
  }, [mode, full]);
  const px = WIDTHS[width].px;
  const scale = room > 0 && room < px ? room / px : 1;
  const tab = (
    <div className={`pr-preview-tab ${mode}${full ? " full" : ""}`}>
      <div className="pr-preview-bar">
        <div className="pr-seg" role="group" aria-label="Preview mode">
          <Button aria-pressed={mode === "site"} onPress={() => setMode("site")}>
            Site
          </Button>
          <Button aria-pressed={mode === "clean"} onPress={() => setMode("clean")}>
            Clean
          </Button>
        </div>
        {mode === "site" && (
          <div className="pr-seg pr-preview-widths" role="group" aria-label="Width">
            {(Object.keys(WIDTHS) as PreviewWidth[]).map((w) => (
              <button
                key={w}
                type="button"
                aria-label={WIDTHS[w].label}
                title={`${WIDTHS[w].label} (${WIDTHS[w].px}px)`}
                aria-pressed={width === w}
                onClick={() => setWidth(w)}
              >
                <svg
                  viewBox="0 0 24 24"
                  width="15"
                  height="15"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  aria-hidden="true"
                >
                  <path d={WIDTHS[w].icon} />
                </svg>
              </button>
            ))}
          </div>
        )}
        {mode === "site" && scale < 1 && (
          <span className="pr-preview-scale" title="Scaled to fit">
            {Math.round(scale * 100)}%
          </span>
        )}
        {/* Wide and full window work for both views, so they stay whichever is showing. */}
        {
          <div className="pr-preview-views">
            {onWide && !full && (
              <button
                type="button"
                className="pr-preview-ic"
                aria-pressed={!!wide}
                aria-label={wide ? "Back to the normal layout" : "Wide preview"}
                title={
                  wide
                    ? "Back to the normal layout"
                    : "Wide preview: editor and preview side by side"
                }
                onClick={onWide}
              >
                <Glyph d={ICON.wide} />
              </button>
            )}
            <button
              type="button"
              className="pr-preview-ic"
              aria-pressed={full}
              aria-label={full ? "Leave full window" : "Full window"}
              title={full ? "Leave full window (Esc)" : "Full window"}
              onClick={() => setFull((f) => !f)}
            >
              <Glyph d={full ? ICON.exit : ICON.full} />
            </button>
          </div>
        }
      </div>
      <div
        ref={stage}
        className="pr-preview-stage"
        style={
          mode === "site"
            ? ({
                "--pv-width": `${px}px`,
                "--pv-scale": String(scale),
                maxWidth: width === "desktop" ? undefined : px,
              } as React.CSSProperties)
            : undefined
        }
      >
        {mode === "site" ? site : clean}
      </div>
    </div>
  );
  // Over the whole window, outside the inspector, so nothing in the app's layout can sit above it.
  // (Moving it there loads the page again; it keeps its place in the site.)
  return full && typeof document !== "undefined" ? (
    <>
      <div className="pr-preview-tab-held" />
      {createPortal(tab, document.body)}
    </>
  ) : (
    tab
  );
}
