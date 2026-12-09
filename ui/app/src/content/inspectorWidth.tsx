import { ResizeSeparator } from "@omasiv/components";
import { useCallback, useRef, useState } from "react";

const INSPECTOR_KEY = "pr-inspector-width";

/** The inspector's width, dragged by its edge and kept on this device; 0 = the default. */
export function useInspectorWidth(): [number, (w: number) => void] {
  const [w, setW] = useState(() => {
    try {
      return Number(localStorage.getItem(INSPECTOR_KEY)) || 0;
    } catch {
      return 0;
    }
  });
  const set = useCallback((n: number) => {
    setW(n);
    try {
      if (n) localStorage.setItem(INSPECTOR_KEY, String(Math.round(n)));
      else localStorage.removeItem(INSPECTOR_KEY);
    } catch {
      /* this session only */
    }
  }, []);
  return [w, set];
}

/**
 * The inspector's left edge: drag to resize it (the body keeps at least 420px), arrow keys nudge
 * it, double-click puts it back to the default.
 */
const MIN_WIDTH = 300;

export function ResizeHandle({
  work,
  onResize,
  onReset,
  onClose,
}: {
  work: React.RefObject<HTMLDivElement | null>;
  onResize(w: number): void;
  onReset(): void;
  /** Dragged narrower than the minimum: the pane closes. */
  onClose(): void;
}) {
  // The width while a drag is under way, and the last width that was at least MIN_WIDTH. Dropping
  // below MIN_WIDTH only narrows the pane; releasing there closes it and restores the wide width.
  const last = useRef<number | null>(null);
  const lastWide = useRef<number | null>(null);
  return (
    <ResizeSeparator
      label="Resize the inspector"
      // The separator caps only the maximum; a drag can narrow the pane to 1px and back out.
      min={0}
      onChange={(w) => {
        last.current = w;
        if (w >= MIN_WIDTH) lastWide.current = w;
        onResize(Math.max(w, 1));
      }}
      onEnd={() => {
        const w = last.current;
        const wide = lastWide.current;
        last.current = null;
        lastWide.current = null;
        if (w !== null && w < MIN_WIDTH) {
          onResize(wide ?? 0);
          onClose();
        }
      }}
      onReset={onReset}
      measure={() => {
        const bounds = work.current?.getBoundingClientRect();
        // The pane's own right edge, not the work area's: the rail sits inside the work area, after
        // the pane, so measuring to the work area's edge shifted the pane by the rail's width.
        const pane = work.current
          ?.querySelector<HTMLElement>(".pr-inspector")
          ?.getBoundingClientRect();
        return {
          value: pane?.width ?? 360,
          max: bounds?.width ? Math.max(MIN_WIDTH, bounds.width - 420) : 1200,
        };
      }}
    />
  );
}
