import { IconButton, Segmented } from "@omasiv/components";
import {
  Columns2,
  Maximize,
  Minimize,
  Monitor,
  Smartphone,
  Tablet,
  type LucideIcon,
} from "lucide-react";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { useCommands } from "@omasiv/commands";

export type PreviewMode = "site" | "clean";
export type PreviewWidth = "desktop" | "tablet" | "phone";

const WIDTHS: Record<PreviewWidth, { label: string; px: number; icon: LucideIcon }> = {
  desktop: { label: "Desktop width", px: 1280, icon: Monitor },
  tablet: { label: "Tablet width", px: 768, icon: Tablet },
  phone: { label: "Phone width", px: 390, icon: Smartphone },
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
const ICON = { wide: Columns2, full: Maximize, exit: Minimize };
const Glyph = ({ icon: I }: { icon: LucideIcon }) => (
  <I size={15} strokeWidth={1.8} aria-hidden="true" />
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
        <Segmented
          compact
          label="Preview mode"
          value={mode}
          onChange={setMode}
          options={[
            { value: "site", label: "Site" },
            { value: "clean", label: "Markdown" },
          ]}
        />
        {mode === "site" && (
          <div className="pr-preview-widths">
            <Segmented<PreviewWidth>
              compact
              label="Width"
              value={width}
              onChange={setWidth}
              options={(Object.keys(WIDTHS) as PreviewWidth[]).map((w) => ({
                value: w,
                label: WIDTHS[w].label,
                title: `${WIDTHS[w].label} (${WIDTHS[w].px}px)`,
                iconOnly: true,
                icon: <Glyph icon={WIDTHS[w].icon} />,
              }))}
            />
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
              <IconButton
                pressed={!!wide}
                label={wide ? "Back to the normal layout" : "Wide preview"}
                title={
                  wide
                    ? "Back to the normal layout"
                    : "Wide preview: editor and preview side by side"
                }
                onPress={onWide}
              >
                <Glyph icon={ICON.wide} />
              </IconButton>
            )}
            <IconButton
              pressed={full}
              label={full ? "Leave full window" : "Full window"}
              title={full ? "Leave full window (Esc)" : "Full window"}
              onPress={() => setFull((f) => !f)}
            >
              <Glyph icon={full ? ICON.exit : ICON.full} />
            </IconButton>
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
