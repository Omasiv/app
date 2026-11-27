import { useCallback, useEffect, useRef, useState } from "react";
import { transformOf, type CanvasView } from "./viewport";

/** How long after the last change the view is committed to React state. */
export const VIEW_IDLE = 100;
/** How long a button's zoom or fit eases for. */
export const EASE_MS = 220;

const START: CanvasView = { x: 0, y: 0, zoom: 1 };

export interface CanvasViewControl {
  /** The view as of the last commit: for what React draws from it (labels, the zoom readout). */
  view: CanvasView;
  /** The view right now, ahead of the commit. */
  viewRef: { readonly current: CanvasView };
  /** Attach to the group the view transforms. */
  worldRef: (el: SVGGElement | null) => void;
  /** A change during a gesture: the transform is written on the next frame, no React render. */
  live(view: CanvasView): void;
  /** Sets the view now, and commits it. */
  jump(view: CanvasView): void;
  /** Eases to a view over EASE_MS, a frame at a time. */
  animateTo(view: CanvasView, ms?: number): void;
  /** Stops an ease in progress, where it is. */
  stop(): void;
}

/**
 * The canvas view (pan and zoom) kept out of React state while it changes: wheel, drag and eased
 * zooms write the SVG transform once per animation frame, and React hears of the result only
 * when the view has been still for VIEW_IDLE. So a wheel event never re-renders the nodes.
 */
export function useCanvasView(
  onCommit?: (view: CanvasView) => void,
  /** Called with the view each time the transform is written, a frame at a time. */
  onFrame?: (view: CanvasView) => void,
): CanvasViewControl {
  const [view, setView] = useState(START);
  const viewRef = useRef(START);
  const world = useRef<SVGGElement | null>(null);
  const frame = useRef(0);
  const idle = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const ease = useRef(0);
  const commitRef = useRef(onCommit);
  commitRef.current = onCommit;
  const frameRef = useRef(onFrame);
  frameRef.current = onFrame;

  const paint = () => {
    world.current?.setAttribute("transform", transformOf(viewRef.current));
    frameRef.current?.(viewRef.current);
  };
  const commit = useCallback(() => {
    setView(viewRef.current);
    commitRef.current?.(viewRef.current);
  }, []);
  const stop = useCallback(() => {
    cancelAnimationFrame(ease.current);
    ease.current = 0;
  }, []);

  const live = useCallback(
    (v: CanvasView) => {
      viewRef.current = v;
      if (!frame.current)
        frame.current = requestAnimationFrame(() => {
          frame.current = 0;
          paint();
        });
      clearTimeout(idle.current);
      idle.current = setTimeout(commit, VIEW_IDLE);
    },
    [commit],
  );
  const jump = useCallback(
    (v: CanvasView) => {
      stop();
      clearTimeout(idle.current);
      viewRef.current = v;
      paint();
      commit();
    },
    [commit, stop],
  );
  const animateTo = useCallback(
    (target: CanvasView, ms = EASE_MS) => {
      stop();
      const from = viewRef.current;
      const t0 = performance.now();
      const step = () => {
        const k = Math.min(1, (performance.now() - t0) / ms);
        const e = 1 - (1 - k) ** 3;
        live({
          x: from.x + (target.x - from.x) * e,
          y: from.y + (target.y - from.y) * e,
          // Zoom eases in log space, so in and out feel the same.
          zoom: from.zoom * (target.zoom / from.zoom) ** e,
        });
        ease.current = k < 1 ? requestAnimationFrame(step) : 0;
      };
      ease.current = requestAnimationFrame(step);
    },
    [live, stop],
  );

  useEffect(
    () => () => {
      cancelAnimationFrame(frame.current);
      cancelAnimationFrame(ease.current);
      clearTimeout(idle.current);
    },
    [],
  );

  return {
    view,
    viewRef,
    worldRef: (el) => {
      world.current = el;
    },
    live,
    jump,
    animateTo,
    stop,
  };
}
