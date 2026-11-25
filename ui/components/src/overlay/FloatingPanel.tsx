import { useRef, type ReactNode } from "react";
import { useDraggable, type Offset } from "./web/useDraggable";

export interface FloatingPanelProps {
  children: ReactNode;
  /** The region's accessible name: "Now playing". */
  label: string;
  /** Where the place you drag it to is kept (on this device). */
  storageKey: string;
  /** Width in px; changing it animates, so a compact and an open state can share the panel. */
  width: number;
  /** Where it starts, from the window's right and bottom edges. */
  initial?: Offset;
}

/**
 * A small frosted panel that floats over the page and can be dragged anywhere in the window: now
 * playing, a transfer tray. Only floating layers carry elevation on the flat page; this is one.
 */
export function FloatingPanel({
  children,
  label,
  storageKey,
  width,
  initial = { right: 20, bottom: 44 },
}: FloatingPanelProps) {
  const box = useRef<HTMLElement>(null);
  const { pos, handlers } = useDraggable(storageKey, initial, box);
  return (
    <section
      ref={box}
      aria-label={label}
      className="ctl-floating"
      {...handlers}
      style={{
        right: pos.right,
        bottom: pos.bottom,
        width: `min(${width}px, calc(100vw - 40px))`,
      }}
    >
      {children}
    </section>
  );
}
