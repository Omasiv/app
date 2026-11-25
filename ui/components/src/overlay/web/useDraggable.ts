import {
  useEffect,
  useRef,
  useState,
  type PointerEvent as RPointerEvent,
  type RefObject,
} from "react";

export interface Offset {
  /** Distance from the window's right edge, px. */
  right: number;
  /** Distance from the window's bottom edge, px. */
  bottom: number;
}

const EDGE = 8;
const DRAGGING = "pr-dragging";

/**
 * Makes a fixed-position box (placed with `right` and `bottom`) draggable by any part that is not a
 * button, input or link. It keeps inside the window (also when the window shrinks), remembers the
 * place under `storageKey`, and stops the drag from selecting text underneath.
 */
export function useDraggable(
  storageKey: string,
  initial: Offset,
  box: RefObject<HTMLElement | null>,
) {
  const [pos, setPos] = useState<Offset>(() => {
    try {
      const v = JSON.parse(localStorage.getItem(storageKey) ?? "null") as Offset | null;
      if (v && Number.isFinite(v.right) && Number.isFinite(v.bottom)) return v;
    } catch {
      /* the default */
    }
    return initial;
  });
  const start = useRef<{ x: number; y: number } & Offset>(null as never);
  const active = useRef(false);
  const moved = useRef(false);

  const clamp = (p: Offset): Offset => {
    const r = box.current?.getBoundingClientRect();
    const w = r?.width ?? 280;
    const h = r?.height ?? 56;
    return {
      right: Math.min(Math.max(EDGE, p.right), Math.max(EDGE, window.innerWidth - w - EDGE)),
      bottom: Math.min(Math.max(EDGE, p.bottom), Math.max(EDGE, window.innerHeight - h - EDGE)),
    };
  };
  useEffect(() => {
    const on = () => setPos((p) => clamp(p));
    window.addEventListener("resize", on);
    return () => window.removeEventListener("resize", on);
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

  const end = () => {
    active.current = false;
    document.body.classList.remove(DRAGGING);
  };
  const handlers = {
    onPointerDown(e: RPointerEvent<HTMLElement>) {
      if ((e.target as Element).closest("button, input, a")) return;
      start.current = { x: e.clientX, y: e.clientY, right: pos.right, bottom: pos.bottom };
      active.current = true;
      moved.current = false;
      // Without these the drag also selects text in what is underneath.
      e.preventDefault();
      window.getSelection()?.removeAllRanges();
      document.body.classList.add(DRAGGING);
      e.currentTarget.setPointerCapture(e.pointerId);
    },
    onPointerMove(e: RPointerEvent<HTMLElement>) {
      if (!active.current) return;
      const d = start.current;
      const dx = e.clientX - d.x;
      const dy = e.clientY - d.y;
      if (!moved.current && Math.hypot(dx, dy) < 4) return;
      moved.current = true;
      setPos(clamp({ right: d.right - dx, bottom: d.bottom - dy }));
    },
    onPointerUp(e: RPointerEvent<HTMLElement>) {
      if (!active.current) return;
      end();
      e.currentTarget.releasePointerCapture(e.pointerId);
      if (moved.current) {
        try {
          localStorage.setItem(storageKey, JSON.stringify(pos));
        } catch {
          /* kept for this session */
        }
      }
    },
    onPointerCancel: end,
  };
  return { pos, handlers };
}
