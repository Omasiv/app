import type { MapGraphEdge, MapGraphNode, MapNodeType, MapViewport } from "@pressroom/bridge";
import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type PointerEvent,
} from "react";
import { NODE_H, NODE_W, URL_R, NodeShape, validColor } from "./MapShapes";
import { MAP_WORDS as W } from "./words";
import { fitView, panBy, zoomAt, type CanvasView } from "./viewport";

/** What the author has selected: a node by key, or an edge by its id. */
export type MapSelection = { kind: "node"; key: string } | { kind: "edge"; id: string };

export const edgeId = (e: Pick<MapGraphEdge, "from" | "to" | "kind">) =>
  `${e.from}|${e.to}|${e.kind}`;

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

export interface MapCanvasProps {
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  /** Where each node is drawn, in map units. */
  positions: Record<string, Point>;
  /** The saved view. A zoom of 0 means unset: the canvas fits the content. */
  view: MapViewport;
  selection: MapSelection | null;
  onSelect(selection: MapSelection | null): void;
  /** Reports pan and zoom the author made (not the first fit). */
  onViewChange?(view: CanvasView): void;
  /** Reports where a node is dragged to, in map units, as the pointer moves. */
  onMoveNode?(key: string, x: number, y: number): void;
  /** The node a connection starts from, marked while the author picks the other end. */
  connectFrom?: string | null;
}

/** Pan, zoom and node-drag canvas of a map. It draws the nodes and edges and reports gestures. */
export function MapCanvas({
  nodes,
  edges,
  positions,
  view: stored,
  selection,
  onSelect,
  onViewChange,
  onMoveNode,
  connectFrom,
}: MapCanvasProps) {
  const [view, setView] = useState<CanvasView>(() => ({
    x: stored.x,
    y: stored.y,
    zoom: stored.zoom || 1,
  }));
  const svgRef = useRef<SVGSVGElement>(null);
  const drag = useRef<{ x: number; y: number; sx: number; sy: number } | null>(null);
  /** A node being dragged: its key, where the pointer went down, and where the node was. */
  const nodeDrag = useRef<{ key: string; sx: number; sy: number; ox: number; oy: number } | null>(
    null,
  );
  /** Set when the current pointer gesture has moved past the threshold: it is not a click. */
  const dragged = useRef(false);
  /** Set by the author's own pan or zoom, so the view is reported only for those. */
  const moved = useRef(false);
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
      moved.current = true;
      setView((v) => zoomAt(v, p, factor));
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  // The view is reported after the author's own pan or zoom, never after the first fit.
  useEffect(() => {
    if (!moved.current) return;
    moved.current = false;
    onViewChange?.(view);
  }, [view]); // eslint-disable-line react-hooks/exhaustive-deps

  // Panning starts on the background at once. The pointer is captured only once the gesture is
  // a drag, so a plain click still reaches the background and clears the selection.
  const onPointerDown = (e: PointerEvent<SVGSVGElement>) => {
    if (!(e.target as Element).hasAttribute("data-bg")) return;
    drag.current = { x: e.clientX, y: e.clientY, sx: e.clientX, sy: e.clientY };
    dragged.current = false;
  };
  // A node press starts a drag only if the canvas can move nodes; either way it is not a pan.
  const onNodePointerDown = (e: PointerEvent<SVGGElement>, key: string, at: Point) => {
    e.stopPropagation();
    dragged.current = false;
    if (!onMoveNode) return;
    nodeDrag.current = { key, sx: e.clientX, sy: e.clientY, ox: at.x, oy: at.y };
  };
  const onPointerMove = (e: PointerEvent<SVGSVGElement>) => {
    const nd = nodeDrag.current;
    if (nd) {
      if (
        !dragged.current &&
        Math.abs(e.clientX - nd.sx) + Math.abs(e.clientY - nd.sy) > DRAG_THRESHOLD
      ) {
        dragged.current = true;
        try {
          e.currentTarget.setPointerCapture(e.pointerId);
        } catch {
          // Not every host supports capture; the node follows while the pointer stays over the canvas.
        }
      }
      if (dragged.current)
        onMoveNode?.(
          nd.key,
          nd.ox + (e.clientX - nd.sx) / view.zoom,
          nd.oy + (e.clientY - nd.sy) / view.zoom,
        );
      return;
    }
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
    if (dragged.current && (dx || dy)) {
      moved.current = true;
      setView((v) => panBy(v, dx, dy));
    }
  };
  const endDrag = () => {
    drag.current = null;
    nodeDrag.current = null;
  };
  const onBackgroundClick = () => {
    if (dragged.current) return;
    onSelect(null);
  };
  const onNodeClick = (sel: MapSelection) => {
    if (!dragged.current) onSelect(sel);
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
            connectFrom === n.key ? "pr-map-connect-from" : "",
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
              onPointerDown={(ev) => onNodePointerDown(ev, n.key, p)}
              onClick={() => onNodeClick({ kind: "node", key: n.key })}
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
