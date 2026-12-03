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
      min={300}
      onChange={onResize}
      onReset={onReset}
      measure={() => {
        const bounds = work.current?.getBoundingClientRect();
        return {
          value:
            work.current?.querySelector<HTMLElement>(".pr-inspector")?.getBoundingClientRect()
              .width ?? 360,
          max: bounds?.width ? Math.max(300, bounds.width - 420) : 1200,
          end: bounds?.right ?? 0,
        };
      }}
    />
  );
}
