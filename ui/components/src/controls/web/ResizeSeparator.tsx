import { useEffect, useRef } from "react";

export interface ResizeSeparatorProps {
  label: string;
  /** Measures the trailing pane and its containing row when a gesture begins. */
  measure(): { value: number; max: number };
  min: number;
  onChange(value: number): void;
  onReset(): void;
  /** Called once a gesture ends (pointer released, or one arrow-key step). */
  onEnd?(): void;
}

/** Keyboard and pointer resizing for the trailing pane in a horizontal split. */
export function ResizeSeparator({
  label,
  measure,
  min,
  onChange,
  onReset,
  onEnd,
}: ResizeSeparatorProps) {
  const cleanup = useRef<(() => void) | null>(null);
  useEffect(() => () => cleanup.current?.(), []);
  const clamp = (value: number, max: number) => Math.round(Math.min(Math.max(value, min), max));
  return (
    <div
      className="ctl-resize"
      role="separator"
      aria-orientation="vertical"
      aria-label={label}
      tabIndex={0}
      title="Drag to resize · double-click to reset"
      onDoubleClick={onReset}
      onKeyDown={(event) => {
        if (event.defaultPrevented || event.nativeEvent.isComposing) return;
        if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
        event.preventDefault();
        const { value, max } = measure();
        onChange(clamp(value + (event.key === "ArrowLeft" ? 40 : -40), max));
        onEnd?.();
      }}
      onPointerDown={(event) => {
        if (event.button !== 0) return;
        event.preventDefault();
        cleanup.current?.();
        window.getSelection()?.removeAllRanges();
        // Measured from where the drag starts: the width at the grab point plus the distance moved.
        // Anchoring to an edge instead would make the first move jump by the gap between them.
        const { value: startValue, max } = measure();
        const startX = event.clientX;
        const element = event.currentTarget;
        element.setPointerCapture?.(event.pointerId);
        document.body.classList.add("ctl-resizing");
        const move = (next: PointerEvent) =>
          onChange(clamp(startValue + (startX - next.clientX), max));
        const stop = () => {
          element.removeEventListener("pointermove", move);
          element.removeEventListener("pointerup", stop);
          element.removeEventListener("pointercancel", stop);
          element.removeEventListener("lostpointercapture", stop);
          document.body.classList.remove("ctl-resizing");
          cleanup.current = null;
          onEnd?.();
        };
        cleanup.current = stop;
        element.addEventListener("pointermove", move);
        element.addEventListener("pointerup", stop);
        element.addEventListener("pointercancel", stop);
        element.addEventListener("lostpointercapture", stop);
      }}
    />
  );
}
