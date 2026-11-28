import { useRef } from "react";

/** A draggable, keyboard-accessible divider over two overlaid images. Value is a percentage. */
export function ComparisonHandle({
  label,
  value,
  onChange,
}: {
  label: string;
  value: number;
  onChange(value: number): void;
}) {
  const dragging = useRef(false);
  const update = (next: number) => onChange(Math.min(100, Math.max(0, next)));
  return (
    <span
      className="ctl-comparison"
      role="slider"
      tabIndex={0}
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(value)}
      style={{ left: `${value}%` }}
      onPointerDown={(event) => {
        if (event.button !== 0) return;
        event.preventDefault();
        event.currentTarget.setPointerCapture?.(event.pointerId);
        dragging.current = true;
      }}
      onPointerMove={(event) => {
        if (!dragging.current) return;
        const bounds = event.currentTarget.parentElement?.getBoundingClientRect();
        if (bounds && bounds.width > 0)
          update(((event.clientX - bounds.left) / bounds.width) * 100);
      }}
      onPointerUp={() => {
        dragging.current = false;
      }}
      onPointerCancel={() => {
        dragging.current = false;
      }}
      onLostPointerCapture={() => {
        dragging.current = false;
      }}
      onKeyDown={(event) => {
        if (event.defaultPrevented || event.nativeEvent.isComposing) return;
        if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
        event.preventDefault();
        update(value + (event.key === "ArrowLeft" ? -1 : 1) * (event.shiftKey ? 10 : 2));
      }}
    >
      <span aria-hidden="true">⇔</span>
    </span>
  );
}
