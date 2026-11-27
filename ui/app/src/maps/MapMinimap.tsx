import type { MapGraphNode } from "@pressroom/bridge";
import { IconButton } from "@pressroom/components";
import { useEffect, useMemo, useRef, type PointerEvent } from "react";
import { miniFrame, miniToWorld, viewRect, worldToMini } from "./minimap";
import { boundsOf, type CanvasView } from "./viewport";
import { MAP_WORDS as W } from "./words";

/** The minimap box, in pixels. */
export const MINIMAP_W = 180;
export const MINIMAP_H = 120;

/** Told the canvas view as it changes: the minimap moves its rectangle without a React render. */
export type FrameListener = (view: CanvasView, size: { width: number; height: number }) => void;

export interface MapMinimapProps {
  nodes: MapGraphNode[];
  positions: Record<string, { x: number; y: number }>;
  /** Hands over the function that follows the canvas view; null when the minimap goes away. */
  register(listener: FrameListener | null): void;
  /** Pan the canvas so this map point is in the middle. */
  onCenter(p: { x: number; y: number }): void;
  onHide(): void;
}

/**
 * The whole (filtered) map as dots coloured by kind, with a rectangle for what the canvas shows.
 * Click or drag to move the canvas there.
 */
export function MapMinimap({ nodes, positions, register, onCenter, onHide }: MapMinimapProps) {
  const svg = useRef<SVGSVGElement>(null);
  const rect = useRef<SVGRectElement>(null);
  const dragging = useRef(false);
  const dots = useMemo(
    () => nodes.filter((n) => positions[n.key]).map((n) => ({ n, p: positions[n.key]! })),
    [nodes, positions],
  );
  const { bounds, frame } = useMemo(() => {
    const b = boundsOf(
      dots.map((d) => d.p),
      0,
      0,
    ) ?? { minX: -1, minY: -1, maxX: 1, maxY: 1 };
    return { bounds: b, frame: miniFrame(b, { width: MINIMAP_W, height: MINIMAP_H }) };
  }, [dots]);

  useEffect(() => {
    register((view, size) => {
      const el = rect.current;
      if (!el) return;
      const r = viewRect(view, size);
      const a = worldToMini({ x: r.x, y: r.y }, bounds, frame);
      el.setAttribute("x", String(a.x));
      el.setAttribute("y", String(a.y));
      el.setAttribute("width", String(r.w * frame.scale));
      el.setAttribute("height", String(r.h * frame.scale));
    });
    return () => register(null);
  }, [register, bounds, frame]);

  const centreAt = (e: PointerEvent<SVGSVGElement>) => {
    const box = svg.current?.getBoundingClientRect();
    const sx = box && box.width > 0 ? MINIMAP_W / box.width : 1;
    const sy = box && box.height > 0 ? MINIMAP_H / box.height : 1;
    const p = { x: (e.clientX - (box?.left ?? 0)) * sx, y: (e.clientY - (box?.top ?? 0)) * sy };
    onCenter(miniToWorld(p, bounds, frame));
  };

  return (
    <div className="pr-map-mini" role="group" aria-label={W.minimapLabel}>
      <svg
        ref={svg}
        width={MINIMAP_W}
        height={MINIMAP_H}
        viewBox={`0 0 ${MINIMAP_W} ${MINIMAP_H}`}
        onPointerDown={(e) => {
          dragging.current = true;
          try {
            e.currentTarget.setPointerCapture(e.pointerId);
          } catch {
            // Not every host supports capture.
          }
          centreAt(e);
        }}
        onPointerMove={(e) => {
          if (dragging.current) centreAt(e);
        }}
        onPointerUp={() => (dragging.current = false)}
        onPointerCancel={() => (dragging.current = false)}
      >
        {dots.map(({ n, p }) => {
          const m = worldToMini(p, bounds, frame);
          return (
            <circle
              key={n.key}
              cx={m.x}
              cy={m.y}
              r={2.2}
              className={`pr-map-dot pr-map-k-${n.type}`}
              data-mini-dot={n.type}
            />
          );
        })}
        <rect ref={rect} className="pr-map-mini-view" width={0} height={0} />
      </svg>
      <div className="pr-map-mini-hide">
        <IconButton label={W.hideMinimap} onPress={onHide}>
          <svg
            viewBox="0 0 16 16"
            width="12"
            height="12"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            aria-hidden="true"
          >
            <path d="m4 4 8 8M12 4l-8 8" />
          </svg>
        </IconButton>
      </div>
    </div>
  );
}
