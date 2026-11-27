import type { MapGraphEdge, MapGraphNode } from "@pressroom/bridge";
import {
  forwardRef,
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent,
  type PointerEvent,
} from "react";
import type { MapDisplay } from "./mapDisplay";
import { NodeShape, nodeBox, validColor } from "./MapShapes";
import { MAP_WORDS as W } from "./words";
import { boundsOf, fitView, panBy, zoomAt, type CanvasView } from "./viewport";

import { EDGE_KINDS, edgeId, focusOf, type MapSelection } from "./mapFocus";

export { edgeId, type MapSelection };

type Point = { x: number; y: number };

/** A pointer that moves less than this from where it went down is still a click. */
const DRAG_THRESHOLD = 4;

/** Cuts a label to n characters with an ellipsis. */
export function truncate(s: string, n: number): string {
  const chars = [...s.trim()];
  return chars.length > n ? `${chars.slice(0, n - 1).join("")}…` : chars.join("");
}

/** The canvas size assumed before it has been measured (and where nothing is laid out). */
const FALLBACK_SIZE = { width: 800, height: 600 };
/** One step of the zoom buttons. */
const ZOOM_STEP = 1.25;

/** What the toolbox can ask of the canvas. */
export interface MapCanvasHandle {
  zoomIn(): void;
  zoomOut(): void;
  /** Fits the whole graph in view, and keeps it fitted as the window resizes. */
  fit(): void;
}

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
  selection: MapSelection | null;
  onSelect(selection: MapSelection | null): void;
  /** Reports pan and zoom the author made (not the first fit). */
  onViewChange?(view: CanvasView): void;
  /** Reports where a node is dragged to, in map units, as the pointer moves. */
  onMoveNode?(key: string, x: number, y: number): void;
  /** The node a connection starts from, marked while the author picks the other end. */
  connectFrom?: string | null;
  /** How the map is drawn: node and text size, link thickness, labels, arrows, tags. */
  display: MapDisplay;
  /** Fits the graph in view again each time this changes (a new layout was made). */
  fitSignal?: number;
}

/**
 * Pan, zoom and node-drag canvas of a map. It draws the nodes and edges and reports gestures.
 * On open it fits the whole graph in view, and keeps it fitted as the window resizes until the
 * author pans or zooms.
 */
export const MapCanvas = forwardRef<MapCanvasHandle, MapCanvasProps>(function MapCanvas(
  {
    nodes,
    edges,
    positions,
    selection,
    onSelect,
    onViewChange,
    onMoveNode,
    connectFrom,
    display,
    fitSignal = 0,
  },
  handle,
) {
  const [view, setView] = useState<CanvasView>({ x: 0, y: 0, zoom: 1 });
  const svgRef = useRef<SVGSVGElement>(null);
  const sizeRef = useRef<{ width: number; height: number } | null>(null);
  /** The view follows the graph (fit on open and on resize) until the author moves it. */
  const autoFit = useRef(true);
  const latest = useRef({ nodes, positions, display });
  latest.current = { nodes, positions, display };
  const drag = useRef<{ x: number; y: number; sx: number; sy: number } | null>(null);
  /** A node being dragged: its key, where the pointer went down, and where the node was. */
  const nodeDrag = useRef<{ key: string; sx: number; sy: number; ox: number; oy: number } | null>(
    null,
  );
  /** Set when the current pointer gesture has moved past the threshold: it is not a click. */
  const dragged = useRef(false);
  /** Set by the author's own pan or zoom, so the view is reported only for those. */
  const moved = useRef(false);

  const scale = display.nodeSize;
  const visible = (n: MapGraphNode) => display.showTags || n.type !== "tag";
  const byKey = new Map(nodes.map((n) => [n.key, n]));
  const titleOf = (key: string) => byKey.get(key)?.title ?? key;

  /** Fits every shown node in the canvas as it is now measured (or a default size before). */
  const fit = () => {
    const { nodes: ns, positions: ps, display: d } = latest.current;
    const pts: Point[] = [];
    let hw = 0;
    let hh = 0;
    for (const n of ns) {
      const p = ps[n.key];
      if (!p || (!d.showTags && n.type === "tag")) continue;
      const b = nodeBox(n.type, d.nodeSize);
      pts.push(p);
      hw = Math.max(hw, b.hw);
      // A link's label sits below its circle.
      hh = Math.max(hh, n.type === "url" ? b.hh + d.textSize * 1.4 : b.hh);
    }
    setView(fitView(boundsOf(pts, hw, hh), sizeRef.current ?? FALLBACK_SIZE));
  };

  // The canvas is measured before the first paint, so the graph opens fitted, centred and whole;
  // a resize keeps it that way until the author moves the view.
  useLayoutEffect(() => {
    const el = svgRef.current;
    if (!el) return;
    const measure = () => {
      const r = el.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) sizeRef.current = { width: r.width, height: r.height };
    };
    measure();
    fit();
    if (typeof ResizeObserver === "undefined") return;
    const watch = new ResizeObserver(() => {
      measure();
      if (autoFit.current) fit();
    });
    watch.observe(el);
    return () => watch.disconnect();
    // Measures once; later fits read the latest nodes, positions and display from a ref.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // A new layout (the forces settled, or Re-arrange) fits the graph again.
  const lastSignal = useRef(fitSignal);
  useEffect(() => {
    if (lastSignal.current === fitSignal) return;
    lastSignal.current = fitSignal;
    autoFit.current = true;
    fit();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fitSignal]);

  const zoomBy = (factor: number) => {
    const s = sizeRef.current ?? FALLBACK_SIZE;
    autoFit.current = false;
    moved.current = true;
    setView((v) => zoomAt(v, { x: s.width / 2, y: s.height / 2 }, factor));
  };
  useImperativeHandle(handle, () => ({
    zoomIn: () => zoomBy(ZOOM_STEP),
    zoomOut: () => zoomBy(1 / ZOOM_STEP),
    fit: () => {
      autoFit.current = true;
      fit();
    },
    // zoomBy and fit only read refs and set state.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }));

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
      autoFit.current = false;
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
      if (dragged.current) {
        autoFit.current = false;
        onMoveNode?.(
          nd.key,
          nd.ox + (e.clientX - nd.sx) / view.zoom,
          nd.oy + (e.clientY - nd.sy) / view.zoom,
        );
      }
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
      autoFit.current = false;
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
  const focus = focusOf(selection, edges);
  const showLabels = display.showLabels && view.zoom >= display.hideLabelsBelow;

  return (
    <svg
      ref={svgRef}
      className="pr-map-canvas"
      role="group"
      aria-label={W.canvasLabel}
      style={{ "--link-w": display.linkWidth } as CSSProperties}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={endDrag}
      onPointerCancel={endDrag}
    >
      <defs>
        {EDGE_KINDS.map((kind) => (
          <marker
            key={kind}
            id={`${idBase}-${kind}`}
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="5"
            markerHeight="5"
            orient="auto-start-reverse"
          >
            <path d="M0 0 L10 5 L0 10 Z" className={`pr-map-arrowhead pr-map-arrow-${kind}`} />
          </marker>
        ))}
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
          if (!a || !b || !fa || !fb || !visible(fa) || !visible(fb)) return null;
          const sa = nodeBox(fa.type, scale);
          const sb = nodeBox(fb.type, scale);
          const p1 = boundary(a, b, sa.hw, sa.hh);
          const p2 = boundary(b, a, sb.hw, sb.hh);
          const id = edgeId(e);
          const selected = selection?.kind === "edge" && selection.id === id;
          const name = `${W.kindNames[e.kind]}: ${titleOf(e.from)} to ${titleOf(e.to)}`;
          const cls = [
            "pr-map-edge",
            `pr-map-edge-${e.kind}`,
            e.manual ? "pr-map-edge-manual" : "",
            e.vanished ? "pr-map-edge-vanished" : "",
            selected ? "pr-map-selected" : "",
            focus && !focus.edges.has(id) ? "pr-map-dim" : "",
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
                markerEnd={display.showArrows ? `url(#${idBase}-${e.kind})` : undefined}
              />
            </g>
          );
        })}
        {nodes.map((n) => {
          const p = positions[n.key];
          if (!p || !visible(n)) return null;
          const selected = selection?.kind === "node" && selection.key === n.key;
          const dashed = n.missing;
          const box = nodeBox(n.type, scale);
          const { hh } = box;
          // As many characters as fit the box at this text size.
          const chars = Math.max(6, Math.floor((box.w - 16) / (display.textSize * 0.56)));
          const textStyle = { fontSize: display.textSize } as CSSProperties;
          const cls = [
            "pr-map-node",
            `pr-map-node-${n.type}`,
            n.missing ? "pr-map-missing" : "",
            selected ? "pr-map-selected" : "",
            focus && !focus.nodes.has(n.key) ? "pr-map-dim" : "",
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
              <NodeShape
                type={n.type}
                w={box.w}
                h={box.h}
                stroke={validColor(n.color)}
                dashed={dashed}
              />
              {showLabels &&
                (n.type === "url" ? (
                  <text
                    y={hh + display.textSize * 1.2}
                    style={textStyle}
                    className="pr-map-label"
                    textAnchor="middle"
                  >
                    {truncate(n.title, chars)}
                  </text>
                ) : (
                  <text dy="0.35em" style={textStyle} className="pr-map-label" textAnchor="middle">
                    {truncate(n.title, chars)}
                  </text>
                ))}
              {n.missing && showLabels && (
                <text
                  y={-hh - 6}
                  style={{ fontSize: Math.max(9, display.textSize * 0.75) } as CSSProperties}
                  className="pr-map-missing-label"
                  textAnchor="middle"
                >
                  {W.missingNode}
                </text>
              )}
            </g>
          );
        })}
      </g>
    </svg>
  );
});
