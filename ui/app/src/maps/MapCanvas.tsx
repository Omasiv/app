import type { MapGraphEdge, MapGraphNode, MapNodeType, MapViewport } from "@pressroom/bridge";
import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent,
  type PointerEvent,
} from "react";
import { MAP_WORDS as W } from "./words";
import { fitView, panBy, zoomAt, type CanvasView } from "./viewport";

/** What the author has selected: a node by key, or an edge by its id. */
export type MapSelection = { kind: "node"; key: string } | { kind: "edge"; id: string };

export const edgeId = (e: Pick<MapGraphEdge, "from" | "to" | "kind">) =>
  `${e.from}|${e.to}|${e.kind}`;

/** Node box size in map units. A link is a circle of radius URL_R. */
export const NODE_W = 132;
export const NODE_H = 40;
export const URL_R = 18;

type Point = { x: number; y: number };

/** A pointer that moves less than this from where it went down is still a click. */
const DRAG_THRESHOLD = 4;

/** Cuts a label to n characters with an ellipsis. */
export function truncate(s: string, n: number): string {
  const chars = [...s.trim()];
  return chars.length > n ? `${chars.slice(0, n - 1).join("")}…` : chars.join("");
}

/** The half-size of a node's box: a link's circle, or the rectangle the others share. */
const halfSize = (type: MapNodeType) =>
  type === "url" ? { hw: URL_R, hh: URL_R } : { hw: NODE_W / 2, hh: NODE_H / 2 };

/** Where the segment from `from` toward `to` leaves the box around `from`. */
function boundary(from: Point, to: Point, hw: number, hh: number): Point {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  if (dx === 0 && dy === 0) return from;
  const t = Math.min(
    dx !== 0 ? hw / Math.abs(dx) : Infinity,
    dy !== 0 ? hh / Math.abs(dy) : Infinity,
  );
  return { x: from.x + dx * t, y: from.y + dy * t };
}

const validColor = (c: string) => (/^#[0-9a-f]{3,8}$/i.test(c) ? c : undefined);

/**
 * One node's outline, centred on 0,0. Each kind has its own shape so the kinds read apart
 * without colour: entry a rounded box, note a page, saved item a bookmark ribbon, link a circle,
 * tag a pill, reader item a square box and plan a dashed box.
 */
export function NodeShape({
  type,
  w = NODE_W,
  h = NODE_H,
  stroke,
  dashed = false,
  className,
}: {
  type: MapNodeType;
  w?: number;
  h?: number;
  /** A node's own colour, when it has a valid one. */
  stroke?: string;
  dashed?: boolean;
  className?: string;
}) {
  const hw = w / 2;
  const hh = h / 2;
  // The node's own colour goes in a custom property, so the stylesheet decides the stroke.
  const style = stroke ? ({ "--node-stroke": stroke } as CSSProperties) : undefined;
  const cls = ["pr-map-shape", dashed || type === "plan" ? "pr-map-dashed" : "", className ?? ""]
    .filter(Boolean)
    .join(" ");
  switch (type) {
    case "url":
      return <circle r={hh} style={style} className={cls} />;
    case "tag":
      return <rect x={-hw} y={-hh} width={w} height={h} rx={hh} style={style} className={cls} />;
    case "note":
      return (
        <path
          d={`M${-hw} ${-hh} H${hw - 12} L${hw} ${-hh + 12} V${hh} H${-hw} Z`}
          style={style}
          className={cls}
        />
      );
    case "saved":
      return (
        <path
          d={`M${-hw} ${-hh} H${hw} V${hh} L0 ${hh - 12} L${-hw} ${hh} Z`}
          style={style}
          className={cls}
        />
      );
    case "plan":
      return <rect x={-hw} y={-hh} width={w} height={h} rx={4} style={style} className={cls} />;
    case "reader":
      return <rect x={-hw} y={-hh} width={w} height={h} rx={2} style={style} className={cls} />;
    default:
      return <rect x={-hw} y={-hh} width={w} height={h} rx={10} style={style} className={cls} />;
  }
}

export interface MapCanvasProps {
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  /** Where each node is drawn, in map units. */
  positions: Record<string, Point>;
  /** The saved view. A zoom of 0 means unset: the canvas fits the content. */
  view: MapViewport;
  selection: MapSelection | null;
  onSelect(selection: MapSelection | null): void;
  /** Reports pan and zoom changes (not the first view). */
  onViewChange?(view: CanvasView): void;
}

/** Pan and zoom canvas of a map. Read-only: it draws the nodes and edges and reports selection. */
export function MapCanvas({
  nodes,
  edges,
  positions,
  view: stored,
  selection,
  onSelect,
  onViewChange,
}: MapCanvasProps) {
  const [view, setView] = useState<CanvasView>(() => ({
    x: stored.x,
    y: stored.y,
    zoom: stored.zoom || 1,
  }));
  const svgRef = useRef<SVGSVGElement>(null);
  const drag = useRef<{ x: number; y: number; sx: number; sy: number } | null>(null);
  /** Set when the current pointer gesture has moved past the threshold: it is not a click. */
  const dragged = useRef(false);
  const notified = useRef(false);
  const fitted = useRef(stored.zoom !== 0);

  const byKey = new Map(nodes.map((n) => [n.key, n]));
  const titleOf = (key: string) => byKey.get(key)?.title ?? key;

  // An unset view fits the content, once the canvas is measured.
  useLayoutEffect(() => {
    if (fitted.current) return;
    fitted.current = true;
    const r = svgRef.current?.getBoundingClientRect();
    const size = r && r.width > 0 && r.height > 0 ? { width: r.width, height: r.height } : null;
    const pts = nodes.map((n) => positions[n.key]).filter((p): p is Point => !!p);
    const bounds = pts.length
      ? {
          minX: Math.min(...pts.map((p) => p.x)) - NODE_W / 2,
          maxX: Math.max(...pts.map((p) => p.x)) + NODE_W / 2,
          minY: Math.min(...pts.map((p) => p.y)) - NODE_H / 2,
          maxY: Math.max(...pts.map((p) => p.y)) + NODE_H / 2,
        }
      : null;
    setView(fitView(bounds, size ?? { width: 800, height: 600 }));
  }, [nodes, positions]);

  // Wheel zooms around the pointer. React attaches wheel listeners as passive, so this one is
  // added directly to keep the page from scrolling under the canvas.
  useEffect(() => {
    const el = svgRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      const r = el.getBoundingClientRect();
      const p = { x: e.clientX - r.left, y: e.clientY - r.top };
      const dy = e.deltaMode === 1 ? e.deltaY * 16 : e.deltaY;
      const factor = Math.exp(-dy * 0.002);
      setView((v) => zoomAt(v, p, factor));
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  useEffect(() => {
    if (!notified.current) {
      notified.current = true;
      return;
    }
    onViewChange?.(view);
  }, [view]); // eslint-disable-line react-hooks/exhaustive-deps

  // Panning starts on the background at once. The pointer is captured only once the gesture is
  // a drag, so a plain click still reaches the background and clears the selection.
  const onPointerDown = (e: PointerEvent<SVGSVGElement>) => {
    if (!(e.target as Element).hasAttribute("data-bg")) return;
    drag.current = { x: e.clientX, y: e.clientY, sx: e.clientX, sy: e.clientY };
    dragged.current = false;
  };
  const onPointerMove = (e: PointerEvent<SVGSVGElement>) => {
    const d = drag.current;
    if (!d) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (
      !dragged.current &&
      Math.abs(e.clientX - d.sx) + Math.abs(e.clientY - d.sy) > DRAG_THRESHOLD
    ) {
      dragged.current = true;
      try {
        e.currentTarget.setPointerCapture(e.pointerId);
      } catch {
        // Not every host supports capture; the pan still works while the pointer stays over the canvas.
      }
    }
    d.x = e.clientX;
    d.y = e.clientY;
    if (dragged.current && (dx || dy)) setView((v) => panBy(v, dx, dy));
  };
  const endDrag = () => {
    drag.current = null;
  };
  const onBackgroundClick = () => {
    if (dragged.current) return;
    onSelect(null);
  };

  const activate = (e: KeyboardEvent, sel: MapSelection) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      onSelect(sel);
    }
  };

  const idBase = "pr-map-arrow";

  return (
    <svg
      ref={svgRef}
      className="pr-map-canvas"
      role="group"
      aria-label={W.canvasLabel}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={endDrag}
      onPointerCancel={endDrag}
    >
      <defs>
        <marker
          id={idBase}
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="7"
          markerHeight="7"
          orient="auto-start-reverse"
        >
          <path d="M0 0 L10 5 L0 10 Z" className="pr-map-arrowhead" />
        </marker>
      </defs>
      <rect
        data-bg=""
        x={0}
        y={0}
        width="100%"
        height="100%"
        fill="transparent"
        onClick={onBackgroundClick}
      />
      <g transform={`translate(${view.x} ${view.y}) scale(${view.zoom})`}>
        {edges.map((e) => {
          const a = positions[e.from];
          const b = positions[e.to];
          const fa = byKey.get(e.from);
          const fb = byKey.get(e.to);
          if (!a || !b || !fa || !fb) return null;
          const sa = halfSize(fa.type);
          const sb = halfSize(fb.type);
          const p1 = boundary(a, b, sa.hw, sa.hh);
          const p2 = boundary(b, a, sb.hw, sb.hh);
          const id = edgeId(e);
          const selected = selection?.kind === "edge" && selection.id === id;
          const name = `${W.kindNames[e.kind]}: ${titleOf(e.from)} to ${titleOf(e.to)}`;
          const cls = [
            "pr-map-edge",
            e.manual ? "pr-map-edge-manual" : "",
            e.vanished ? "pr-map-edge-vanished" : "",
            selected ? "pr-map-selected" : "",
          ]
            .filter(Boolean)
            .join(" ");
          return (
            <g
              key={id}
              role="button"
              tabIndex={0}
              aria-label={name}
              aria-pressed={selected}
              data-edge={e.kind}
              className={cls}
              onClick={() => onSelect({ kind: "edge", id })}
              onKeyDown={(ev) => activate(ev, { kind: "edge", id })}
            >
              <line x1={p1.x} y1={p1.y} x2={p2.x} y2={p2.y} className="pr-map-edge-hit" />
              <line
                x1={p1.x}
                y1={p1.y}
                x2={p2.x}
                y2={p2.y}
                className="pr-map-edge-line"
                markerEnd={`url(#${idBase})`}
              />
            </g>
          );
        })}
        {nodes.map((n) => {
          const p = positions[n.key];
          if (!p) return null;
          const selected = selection?.kind === "node" && selection.key === n.key;
          const dashed = n.missing;
          const { hh } = halfSize(n.type);
          const cls = [
            "pr-map-node",
            `pr-map-node-${n.type}`,
            n.missing ? "pr-map-missing" : "",
            selected ? "pr-map-selected" : "",
          ]
            .filter(Boolean)
            .join(" ");
          const label = `${W.typeNames[n.type]}: ${n.title}${n.missing ? `, ${W.missingNode}` : ""}`;
          return (
            <g
              key={n.key}
              role="button"
              tabIndex={0}
              aria-label={label}
              aria-pressed={selected}
              data-type={n.type}
              transform={`translate(${p.x} ${p.y})`}
              className={cls}
              onClick={() => onSelect({ kind: "node", key: n.key })}
              onKeyDown={(ev) => activate(ev, { kind: "node", key: n.key })}
            >
              <NodeShape type={n.type} stroke={validColor(n.color)} dashed={dashed} />
              {n.type === "url" ? (
                <text y={hh + 14} className="pr-map-label" textAnchor="middle">
                  {truncate(n.title, 22)}
                </text>
              ) : (
                <text dy="0.35em" className="pr-map-label" textAnchor="middle">
                  {truncate(n.title, 18)}
                </text>
              )}
              {n.missing && (
                <text y={-hh - 6} className="pr-map-missing-label" textAnchor="middle">
                  {W.missingNode}
                </text>
              )}
            </g>
          );
        })}
      </g>
    </svg>
  );
}
