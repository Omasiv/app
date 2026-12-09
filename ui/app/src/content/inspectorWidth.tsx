import { ResizeSeparator } from "@omasiv/components";
import { useCallback, useState } from "react";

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
}: {
  work: React.RefObject<HTMLDivElement | null>;
  onResize(w: number): void;
  onReset(): void;
}) {
  return (
    <ResizeSeparator
      label="Resize the inspector"
      min={MIN_WIDTH}
      onChange={onResize}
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
          // The pane takes at most 40% of the work area, so the text keeps at least 60%, and never
          // more than leaves 420px for the text.
          max: bounds?.width
            ? Math.max(MIN_WIDTH, Math.min(bounds.width * 0.4, bounds.width - 420))
            : 1200,
        };
      }}
    />
  );
}
